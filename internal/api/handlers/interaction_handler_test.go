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

func TestInteractionHandler_MarkAttendance(t *testing.T) {
	repo := repository.NewInteractionRepository(nil) // nil activa Mock Mode
	svc := service.NewInteractionService(repo)
	handler := NewInteractionHandler(svc)

	reqBody := domain.CreateAttendanceRequest{
		UserID: "mock-user-id",
		Status: "present",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// Utilizamos mux compatible routing pattern para test
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/sessions/mock-session-id/attendances", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Simulamos el PathValue usando http.ServeMux si es necesario, o inyectamos manualmente.
	// Como req.SetPathValue solo existe a partir de Go 1.22 pero no está accesible en httptest sin el mux,
	// configuraremos el mux de prueba.
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sessions/{id}/attendances", handler.MarkAttendance)

	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}
}

func TestInteractionHandler_CreateEvaluation(t *testing.T) {
	repo := repository.NewInteractionRepository(nil)
	svc := service.NewInteractionService(repo)
	handler := NewInteractionHandler(svc)

	rating := 5
	notes := "Great session"
	reqBody := domain.CreateEvaluationRequest{
		UserID: "mock-user-id",
		Rating: &rating,
		Notes:  &notes,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/sessions/mock-session-id/evaluations", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sessions/{id}/evaluations", handler.CreateEvaluation)

	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}
}
