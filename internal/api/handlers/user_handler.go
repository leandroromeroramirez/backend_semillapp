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
// @Summary Crear Usuario
// @Description Registra un nuevo usuario en la plataforma
// @Tags users
// @Accept json
// @Produce json
// @Param user body domain.CreateUserRequest true "Datos del Usuario"
// @Success 201 {object} domain.CreateUserResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/users [post]
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	user := domain.User{
		OrganizationID: req.OrganizationID,
		UserName:       req.UserName,
		Password:       req.Password,
		FullName:       req.FullName,
		AvatarURL:      req.AvatarURL,
	}

	if err := h.service.CreateUser(r.Context(), &user); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	res := domain.CreateUserResponse{
		ID:             user.ID,
		OrganizationID: user.OrganizationID,
		UserName:       user.UserName,
		FullName:       user.FullName,
	}

	utils.RespondJSON(w, http.StatusCreated, res)
}

// Get maneja la obtención de un usuario
// @Summary Obtener Usuario
// @Description Retorna los datos de un usuario por su ID
// @Tags users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} domain.User
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/users/{id} [get]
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

// ListByOrganization maneja el listado de usuarios de una organización
// @Summary Listar Usuarios por Organización
// @Description Retorna la lista de usuarios (ID y nombre completo) pertenecientes a la organización activa
// @Tags users
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Success 200 {array} domain.UserSummary
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/users [get]
func (h *UserHandler) ListByOrganization(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	users, err := h.service.ListByOrganization(r.Context(), orgID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if users == nil {
		users = []domain.UserSummary{}
	}

	utils.RespondJSON(w, http.StatusOK, users)
}
