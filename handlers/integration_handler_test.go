package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-microservice/services"
)

func TestIntegrationHandlerWithoutMinIO(t *testing.T) {
	users := services.NewUserService()
	h := NewIntegrationHandler(nil, users)

	// Health check succeeds with minio=disabled
	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthRec := httptest.NewRecorder()
	h.HealthCheck(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for health check, got %d", healthRec.Code)
	}
	var payload map[string]string
	if err := json.NewDecoder(healthRec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if payload["status"] != "ok" || payload["minio"] != "disabled" {
		t.Fatalf("unexpected health payload: %+v", payload)
	}

	// Export returns 503 when MinIO integration is nil
	expReq := httptest.NewRequest(http.MethodPost, "/api/integration/export", nil)
	expRec := httptest.NewRecorder()
	h.ExportUsers(expRec, expReq)
	if expRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when minio is nil, got %d", expRec.Code)
	}
}
