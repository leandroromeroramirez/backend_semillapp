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
		Title:      "Test Program",
		OrderIndex: 1,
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

func TestContentHandler_CreateStudy(t *testing.T) {
	repo := repository.NewContentRepository(nil) // nil activa Mock Mode
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	reqBody := domain.CreateStudyRequest{
		ProgramID:  "mock-program-id",
		Title:      "Test Study",
		OrderIndex: 1,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/studies", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Inject context
	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.CreateStudy(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var s domain.Study
	if err := json.NewDecoder(rr.Body).Decode(&s); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if s.Title != "Test Study" {
		t.Errorf("Expected title 'Test Study', got '%s'", s.Title)
	}
	if s.ProgramID != "mock-program-id" {
		t.Errorf("Expected program ID 'mock-program-id', got '%s'", s.ProgramID)
	}
}

func TestContentHandler_CreatePericope(t *testing.T) {
	repo := repository.NewContentRepository(nil) // nil activa Mock Mode
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	contextVal := domain.PericopeContext{
		{Title: "Religioso", Details: "Detalles del contexto religioso"},
	}
	reqBody := domain.CreatePericopeRequest{
		StudyID:    "mock-study-id",
		Title:      "Test Pericope",
		Context:    contextVal,
		OrderIndex: 1,
	}

	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/pericopes", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Inject context
	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.CreatePericope(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var p domain.Pericope
	if err := json.NewDecoder(rr.Body).Decode(&p); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if p.Title != "Test Pericope" {
		t.Errorf("Expected title 'Test Pericope', got '%s'", p.Title)
	}
	if p.StudyID != "mock-study-id" {
		t.Errorf("Expected study ID 'mock-study-id', got '%s'", p.StudyID)
	}
}

func TestContentHandler_CreateVerse(t *testing.T) {
	repo := repository.NewContentRepository(nil) // nil activa Mock Mode
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	t.Run("Success Bulk Create", func(t *testing.T) {
		reqBody := []domain.CreateVerseRequest{
			{
				PericopeID: "mock-pericope-id",
				Reference:  "Juan 3:16",
				Text:       "Porque de tal manera amó Dios al mundo...",
				OrderIndex: 1,
			},
			{
				PericopeID: "mock-pericope-id",
				Reference:  "Juan 3:17",
				Text:       "Porque no envió Dios a su Hijo al mundo para condenar al mundo...",
				OrderIndex: 2,
			},
		}
		bodyBytes, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/verses", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")

		// Inject context
		ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.CreateVerse(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("Empty List Failure", func(t *testing.T) {
		reqBody := []domain.CreateVerseRequest{}
		bodyBytes, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/verses", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")

		// Inject context
		ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.CreateVerse(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("Unauthorized Failure", func(t *testing.T) {
		reqBody := []domain.CreateVerseRequest{
			{
				PericopeID: "mock-pericope-id",
				Reference:  "Juan 3:16",
				Text:       "Porque de tal manera amó Dios al mundo...",
				OrderIndex: 1,
			},
		}
		bodyBytes, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/verses", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")

		// No organizational context injected
		rr := httptest.NewRecorder()
		handler.CreateVerse(rr, req)

		if status := rr.Code; status != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
		}
	})
}

func TestContentHandler_ListStudies(t *testing.T) {
	repo := repository.NewContentRepository(nil) // nil activa Mock Mode
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/programs/mock-program-id/studies", nil)

	// Inyectar contexto
	ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
	req = req.WithContext(ctx)

	// Simular parámetro de ruta program_id en Go 1.22+
	req.SetPathValue("program_id", "mock-program-id")

	rr := httptest.NewRecorder()
	handler.ListStudies(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var studies []domain.Study
	if err := json.NewDecoder(rr.Body).Decode(&studies); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(studies) == 0 {
		t.Errorf("Expected at least 1 study in mock mode, got 0")
	}

	if studies[0].ProgramID != "mock-program-id" {
		t.Errorf("Expected study ProgramID 'mock-program-id', got '%s'", studies[0].ProgramID)
	}
}

func TestContentHandler_GetPericopeDetail(t *testing.T) {
	repo := repository.NewContentRepository(nil) // nil activa Mock Mode
	svc := service.NewContentService(repo)
	handler := NewContentHandler(svc)

	t.Run("Success Get Detail", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/studies/mock-study-id/pericopes/mock-pericope-id", nil)

		// Inyectar contexto
		ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
		req = req.WithContext(ctx)

		// Simular parámetros de ruta
		req.SetPathValue("study_id", "mock-study-id")
		req.SetPathValue("pericope_id", "mock-pericope-id")

		rr := httptest.NewRecorder()
		handler.GetPericopeDetail(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var detail domain.PericopeDetail
		if err := json.NewDecoder(rr.Body).Decode(&detail); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if detail.ID != "mock-pericope-id" {
			t.Errorf("Expected pericope ID 'mock-pericope-id', got '%s'", detail.ID)
		}

		if len(detail.Verses) == 0 {
			t.Errorf("Expected at least 1 verse in mock mode, got 0")
		}

		if detail.Verses[0].ID != "mock-verse-1" {
			t.Errorf("Expected verse ID 'mock-verse-1', got '%s'", detail.Verses[0].ID)
		}
	})

	t.Run("Missing study_id", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/studies//pericopes/mock-pericope-id", nil)

		ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
		req = req.WithContext(ctx)

		// No inyectamos study_id
		req.SetPathValue("pericope_id", "mock-pericope-id")

		rr := httptest.NewRecorder()
		handler.GetPericopeDetail(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("Missing pericope_id", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/studies/mock-study-id/pericopes/", nil)

		ctx := context.WithValue(req.Context(), domain.OrganizationIDKey, "mock-org-id")
		req = req.WithContext(ctx)

		req.SetPathValue("study_id", "mock-study-id")
		// No inyectamos pericope_id

		rr := httptest.NewRecorder()
		handler.GetPericopeDetail(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("Unauthorized Failure", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/studies/mock-study-id/pericopes/mock-pericope-id", nil)

		req.SetPathValue("study_id", "mock-study-id")
		req.SetPathValue("pericope_id", "mock-pericope-id")

		// No inyectamos contexto de organización
		rr := httptest.NewRecorder()
		handler.GetPericopeDetail(rr, req)

		if status := rr.Code; status != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
		}
	})
}
