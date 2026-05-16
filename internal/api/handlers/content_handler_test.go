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

func TestContentHandler_CreateProgram(t *testing.T) {
	repo := repository.NewContentRepository(nil) // nil activa Mock Mode
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	reqBody := domain.CreateProgramRequest{
		Title:       "Test Program",
		OrderIndex:  1,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/programs", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Inject context
	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.CreateProgram(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Program
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if p.Title != "Test Program" {
		t.Errorf("Expected title 'Test Program', got '%s'", p.Title)
	}
}

func TestContentHandler_ListPrograms(t *testing.T) {
	repo := repository.NewContentRepository(nil)
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/programs", nil)

	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.ListPrograms(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}
