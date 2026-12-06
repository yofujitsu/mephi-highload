package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
)

func setupRouter() *mux.Router {
	svc := services.NewUserService()
	h := NewUserHandler(svc)
	r := mux.NewRouter()
	r.HandleFunc("/api/users", h.GetUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", h.GetUser).Methods(http.MethodGet)
	r.HandleFunc("/api/users", h.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id}", h.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id}", h.DeleteUser).Methods(http.MethodDelete)
	return r
}

func TestUserCRUDLifecycle(t *testing.T) {
	r := setupRouter()

	// 1. Create valid user
	body := []byte(`{"name":"Ivan","email":"ivan@example.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var created models.User
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created user: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero user ID")
	}

	// 2. Reject invalid email
	badReq := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader([]byte(`{"name":"Bad","email":"invalid"}`)))
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid email, got %d", badRec.Code)
	}

	// 2b. Accept UTF-8 BOM prefixed JSON payload
	bomPayload := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"name":"BomUser","email":"bom@example.com"}`)...)
	bomReq := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(bomPayload))
	bomRec := httptest.NewRecorder()
	r.ServeHTTP(bomRec, bomReq)
	if bomRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for UTF-8 BOM payload, got %d: %s", bomRec.Code, bomRec.Body.String())
	}

	// 3. Get all users
	listReq := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listRec.Code)
	}

	// 4. Get by ID
	getReq := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
	getRec := httptest.NewRecorder()
	r.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getRec.Code)
	}

	// 5. Update user
	updReq := httptest.NewRequest(http.MethodPut, "/api/users/1", bytes.NewReader([]byte(`{"name":"Ivan Updated","email":"ivan.new@example.com"}`)))
	updRec := httptest.NewRecorder()
	r.ServeHTTP(updRec, updReq)
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", updRec.Code)
	}

	// 6. Delete user
	delReq := httptest.NewRequest(http.MethodDelete, "/api/users/1", nil)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", delRec.Code)
	}

	// 7. Get deleted user -> 404
	missReq := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
	missRec := httptest.NewRecorder()
	r.ServeHTTP(missRec, missReq)
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", missRec.Code)
	}
}
