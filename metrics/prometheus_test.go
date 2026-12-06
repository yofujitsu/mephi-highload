package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func TestMetricsMiddleware(t *testing.T) {
	r := mux.NewRouter()
	r.Use(MetricsMiddleware)
	r.HandleFunc("/api/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}).Methods(http.MethodPost)
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	req := httptest.NewRequest(http.MethodPost, "/api/test", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	mReq := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	mRec := httptest.NewRecorder()
	r.ServeHTTP(mRec, mReq)

	if mRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /metrics, got %d", mRec.Code)
	}

	body := mRec.Body.String()
	for _, want := range []string{
		`http_requests_total{endpoint="/api/test",method="POST",status="400"}`,
		`http_errors_total{endpoint="/api/test",method="POST",status="400"}`,
		`http_request_duration_seconds_count{endpoint="/api/test",method="POST"}`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected /metrics output to contain %q", want)
		}
	}
}
