package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// RecoveryMiddleware catches unexpected panics in downstream HTTP handlers,
// logs them asynchronously, and returns a 500 Internal Server Error JSON response.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				go LogError("http panic recovered", fmt.Errorf("%v", rec))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "internal server error",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
