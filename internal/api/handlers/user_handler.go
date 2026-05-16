package handlers

import (
	"encoding/json"
	"net/http"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/service"
	"semillapp-backend/pkg/utils"
)

// UserHandler maneja las peticiones HTTP relacionadas con usuarios
type UserHandler struct {
	service service.UserService
}

// NewUserHandler crea una nueva instancia de UserHandler
func NewUserHandler(s service.UserService) *UserHandler {
	return &UserHandler{
		service: s,
	}
}

// Create maneja la creación de un nuevo usuario
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var user domain.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	if err := h.service.CreateUser(r.Context(), &user); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, user)
}

// Get maneja la obtención de un usuario
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	// TODO: Extraer ID de la URL (r.PathValue("id") en Go 1.22+)
	id := r.PathValue("id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "ID requerido")
		return
	}

	user, err := h.service.GetUser(r.Context(), id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "Usuario no encontrado")
		return
	}

	utils.RespondJSON(w, http.StatusOK, user)
}
