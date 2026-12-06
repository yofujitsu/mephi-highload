package handlers

import (
	"context"
	"net/http"
	"time"

	"go-microservice/services"
	"go-microservice/utils"
)

// IntegrationHandler handles S3/MinIO export and health endpoints.
type IntegrationHandler struct {
	integration *services.IntegrationService
	users       *services.UserService
}

// NewIntegrationHandler creates a new IntegrationHandler.
func NewIntegrationHandler(integration *services.IntegrationService, users *services.UserService) *IntegrationHandler {
	return &IntegrationHandler{
		integration: integration,
		users:       users,
	}
}

// ExportUsers handles POST /api/integration/export to back up users to MinIO.
func (h *IntegrationHandler) ExportUsers(w http.ResponseWriter, r *http.Request) {
	if h.integration == nil {
		writeError(w, http.StatusServiceUnavailable, "minio integration is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	users := h.users.GetAll()
	objectName, err := h.integration.ExportUsers(ctx, users)
	if err != nil {
		go utils.LogError("export users to minio", err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	go utils.LogUserAction("EXPORT_MINIO", len(users))
	go utils.SendNotification("USERS_EXPORTED", len(users))
	writeJSON(w, http.StatusCreated, map[string]any{
		"object": objectName,
		"count":  len(users),
	})
}

// ListExports handles GET /api/integration/exports to list MinIO backups.
func (h *IntegrationHandler) ListExports(w http.ResponseWriter, r *http.Request) {
	if h.integration == nil {
		writeError(w, http.StatusServiceUnavailable, "minio integration is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	objects, err := h.integration.ListExports(ctx)
	if err != nil {
		go utils.LogError("list minio exports", err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"objects": objects,
	})
}

// HealthCheck handles GET /health.
func (h *IntegrationHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	minioStatus := "disabled"
	if h.integration != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := h.integration.HealthCheck(ctx); err != nil {
			minioStatus = "unavailable"
		} else {
			minioStatus = "ok"
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"minio":  minioStatus,
	})
}
