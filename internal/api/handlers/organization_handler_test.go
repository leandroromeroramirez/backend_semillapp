package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"semillapp-backend/internal/api/handlers"
	"semillapp-backend/internal/api/middleware"
	"semillapp-backend/internal/repository"
	"semillapp-backend/internal/service"
)

func TestOrganizationHandler_GetOrganization_Unauthorized(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/v1/organizations", nil)
	rr := httptest.NewRecorder()

	// Probar middleware Auth
	handler := middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
	}
}

func TestOrganizationHandler_GetOrganization_Authorized(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/v1/organizations", nil)
	req.Header.Set("Authorization", "Bearer mock-uuid")
	req.Header.Set("X-Organization-ID", "org-123")

	rr := httptest.NewRecorder()

	repo := repository.NewOrganizationRepository(nil) // Mock DB
	svc := service.NewOrganizationService(repo)
	handlerFunc := handlers.NewOrganizationHandler(svc)

	// Chain: Auth -> Tenant -> Handler
	handler := middleware.AuthMiddleware(
		middleware.TenantMiddleware(repo)(
			http.HandlerFunc(handlerFunc.GetOrganization),
		),
	)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestOrganizationHandler_CreateOrganization_Success(t *testing.T) {
	body := `{"name":"Iglesia Semilla"}`
	req, _ := http.NewRequest("POST", "/api/v1/organizations", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mock-uuid")

	rr := httptest.NewRecorder()

	repo := repository.NewOrganizationRepository(nil) // Mock DB
	svc := service.NewOrganizationService(repo)
	handlerFunc := handlers.NewOrganizationHandler(svc)

	handler := middleware.AuthMiddleware(http.HandlerFunc(handlerFunc.CreateOrganization))
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}
}

func TestOrganizationHandler_CreateOrganization_BadRequest(t *testing.T) {
	body := `{"name":""}`
	req, _ := http.NewRequest("POST", "/api/v1/organizations", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mock-uuid")

	rr := httptest.NewRecorder()

	repo := repository.NewOrganizationRepository(nil) // Mock DB
	svc := service.NewOrganizationService(repo)
	handlerFunc := handlers.NewOrganizationHandler(svc)

	handler := middleware.AuthMiddleware(http.HandlerFunc(handlerFunc.CreateOrganization))
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}
}
