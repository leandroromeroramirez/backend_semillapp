package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
	"semillapp-backend/internal/service"
)

func TestUserHandler_ListByOrganization_Success(t *testing.T) {
	repo := repository.NewUserRepository(nil) // Mock Mode
	svc := service.NewUserService(repo)
	handler := NewUserHandler(svc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/users", nil)

	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.ListByOrganization(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var users []domain.UserSummary
	if err := json.NewDecoder(rr.Body).Decode(&users); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}

	if users[0].FullName != "Leandro Romero" {
		t.Errorf("Expected first user FullName to be 'Leandro Romero', got '%s'", users[0].FullName)
	}
}

func TestUserHandler_ListByOrganization_Unauthorized(t *testing.T) {
	repo := repository.NewUserRepository(nil)
	svc := service.NewUserService(repo)
	handler := NewUserHandler(svc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/users", nil)
	// Do not set OrganizationIDKey in context

	rr := httptest.NewRecorder()
	handler.ListByOrganization(rr, req)

	if status := rr.Code; status != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
	}
}
