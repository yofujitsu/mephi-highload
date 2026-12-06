package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
)

// UserHandler handles HTTP CRUD requests for users.
type UserHandler struct {
	service *services.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// GetUsers handles GET /api/users.
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.service.GetAll()
	writeJSON(w, http.StatusOK, users)
}

// GetUser handles GET /api/users/{id}.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	user, found := h.service.GetByID(id)
	if !found {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// CreateUser handles POST /api/users.
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := decodeUser(w, r, &user); err != nil {
		return
	}

	// Assign ID before asynchronous logging so audit logs never record ID=0.
	savedUser := h.service.Create(user)
	go utils.LogUserAction("CREATE", savedUser.ID)
	go utils.SendNotification("USER_CREATED", savedUser.ID)

	writeJSON(w, http.StatusCreated, savedUser)
}

// UpdateUser handles PUT /api/users/{id}.
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var user models.User
	if err := decodeUser(w, r, &user); err != nil {
		return
	}

	updatedUser, found := h.service.Update(id, user)
	if !found {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	go utils.LogUserAction("UPDATE", updatedUser.ID)
	go utils.SendNotification("USER_UPDATED", updatedUser.ID)

	writeJSON(w, http.StatusOK, updatedUser)
}

// DeleteUser handles DELETE /api/users/{id}.
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	if !h.service.Delete(id) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	go utils.LogUserAction("DELETE", id)
	go utils.SendNotification("USER_DELETED", id)

	w.WriteHeader(http.StatusNoContent)
}

func decodeUser(w http.ResponseWriter, r *http.Request, user *models.User) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // limit payload to 1 MiB
	defer r.Body.Close()

	raw, err := io.ReadAll(r.Body)
	if err != nil {
		go utils.LogError("read user payload", err)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return err
	}
	// Strip optional UTF-8 BOM (e.g., from Windows PowerShell pipelines or editors)
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	if err := json.Unmarshal(raw, user); err != nil {
		go utils.LogError("decode user JSON", err)
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return err
	}
	if err := user.Validate(); err != nil {
		go utils.LogError("validate user", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return err
	}
	return nil
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		go utils.LogError("encode JSON response", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
