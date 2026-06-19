package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"semillapp-backend/internal/api/handlers"
	"semillapp-backend/internal/domain"
)

// mockAuthService es un mock para domain.AuthService
type mockAuthService struct {
	token string
	err   error
}

func (m *mockAuthService) Login(ctx context.Context, userName, password string) (string, error) {
	return m.token, m.err
}

func TestAuthLogin_Success(t *testing.T) {
	mockService := &mockAuthService{
		token: "valid-jwt-token",
		err:   nil,
	}
	handler := handlers.NewAuthHandler(mockService)

	reqBody := domain.LoginRequest{
		UserName: "testuser",
		Password: "password123",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp domain.AuthResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Token != "valid-jwt-token" {
		t.Errorf("expected token 'valid-jwt-token', got '%s'", resp.Token)
	}
}

func TestAuthLogin_MissingFields(t *testing.T) {
	handler := handlers.NewAuthHandler(&mockAuthService{})

	reqBody := map[string]string{
		"user_name": "testuser",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestAuthLogin_InvalidCredentials(t *testing.T) {
	mockService := &mockAuthService{
		token: "",
		err:   domain.ErrInvalidCredentials,
	}
	handler := handlers.NewAuthHandler(mockService)

	reqBody := domain.LoginRequest{
		UserName: "testuser",
		Password: "wrongpassword",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}
