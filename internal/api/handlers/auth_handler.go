package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"semillapp-backend/internal/domain"
)

// AuthHandler maneja las peticiones HTTP relacionadas con la autenticación.
type AuthHandler struct {
	authService domain.AuthService
}

// NewAuthHandler crea una nueva instancia de AuthHandler.
func NewAuthHandler(authService domain.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Login maneja la petición POST /api/v1/auth/login.
// @Summary Iniciar sesión
// @Description Autentica a un usuario y devuelve un token JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param req body domain.LoginRequest true "Credenciales de usuario"
// @Success 200 {object} domain.AuthResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": domain.ErrMissingFields.Error()})
		return
	}

	if req.UserName == "" || req.Password == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": domain.ErrMissingFields.Error()})
		return
	}

	token, err := h.authService.Login(r.Context(), req.UserName, req.Password)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		if errors.Is(err, domain.ErrInvalidCredentials) {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": domain.ErrInvalidCredentials.Error()})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "error interno del servidor"})
		return
	}

	resp := domain.AuthResponse{Token: token}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
