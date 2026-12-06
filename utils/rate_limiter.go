package utils

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"

	"golang.org/x/time/rate"
)

// RateLimiterConfig holds token-bucket parameters for the HTTP rate limiter.
type RateLimiterConfig struct {
	RPS   float64
	Burst int
}

// LoadRateLimiterConfig reads RATE_LIMIT_RPS and RATE_LIMIT_BURST from the environment.
// Defaults to 1000 req/s with a burst of 5000 tokens.
func LoadRateLimiterConfig() RateLimiterConfig {
	rps := 1000.0
	if raw := os.Getenv("RATE_LIMIT_RPS"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 {
			rps = parsed
		}
	}

	burst := 5000
	if raw := os.Getenv("RATE_LIMIT_BURST"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			burst = parsed
		}
	}

	return RateLimiterConfig{
		RPS:   rps,
		Burst: burst,
	}
}

type shardedLimiter struct {
	shards []*rate.Limiter
	idx    atomic.Uint64
}

func newShardedLimiter(cfg RateLimiterConfig) *shardedLimiter {
	numShards := 1
	if cfg.Burst >= 64 && cfg.RPS >= 64 {
		numShards = 16
	}

	shards := make([]*rate.Limiter, numShards)
	perShardRPS := cfg.RPS / float64(numShards)
	baseBurst := cfg.Burst / numShards
	remainder := cfg.Burst % numShards

	for i := 0; i < numShards; i++ {
		b := baseBurst
		if i < remainder {
			b++
		}
		if b < 1 {
			b = 1
		}
		shards[i] = rate.NewLimiter(rate.Limit(perShardRPS), b)
	}

	return &shardedLimiter{shards: shards}
}

func (l *shardedLimiter) Allow() bool {
	if len(l.shards) == 1 {
		return l.shards[0].Allow()
	}
	n := l.idx.Add(1)
	return l.shards[n%uint64(len(l.shards))].Allow()
}

// RateLimitMiddleware enforces a token-bucket rate limit across incoming requests.
func RateLimitMiddleware(cfg RateLimiterConfig) func(http.Handler) http.Handler {
	limiter := newShardedLimiter(cfg)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/metrics" || r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}

			if !limiter.Allow() {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "rate limit exceeded",
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
