package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
	"semillapp-backend/internal/service"
)

func TestGroupHandler_CreateGroup(t *testing.T) {
	repo := repository.NewGroupRepository(nil) // nil activa Mock Mode
	svc := service.NewGroupService(repo)
	handler := NewGroupHandler(svc)

	reqBody := domain.CreateGroupRequest{
		Name:      "Test Group",
		LEDUserID: "mock-led-user",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/groups", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.CreateGroup(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var g domain.Group
	if err := json.NewDecoder(rr.Body).Decode(&g); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if g.Name != "Test Group" {
		t.Errorf("Expected name 'Test Group', got '%s'", g.Name)
	}
}

func TestGroupHandler_ListGroups(t *testing.T) {
	repo := repository.NewGroupRepository(nil)
	svc := service.NewGroupService(repo)
	handler := NewGroupHandler(svc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/groups", nil)

	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.ListGroups(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}
