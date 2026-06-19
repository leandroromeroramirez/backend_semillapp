package handlers

import (
	"encoding/json"
	"net/http"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/service"
	"semillapp-backend/pkg/utils"
)

type OrganizationHandler struct {
	service service.OrganizationService
}

func NewOrganizationHandler(s service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{service: s}
}

// GetOrganization godoc
// @Summary Obtener información de la organización
// @Description Retorna los datos de la organización actual en contexto
// @Tags organizations
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Success 200 {object} domain.Organization
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Security BearerAuth
// @Router /api/v1/organizations [get]
func (h *OrganizationHandler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusBadRequest, "Organization ID not in context")
		return
	}

	org, err := h.service.GetOrganization(r.Context(), orgID)
	if err != nil {
		if err == domain.ErrNotFound {
			utils.RespondError(w, http.StatusNotFound, "Organización no encontrada")
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, "Error interno del servidor")
		return
	}

	utils.RespondJSON(w, http.StatusOK, org)
}

// CreateOrganization godoc
// @Summary Crear Organización
// @Description Crea una nueva organización y asigna al usuario actual como super_admin
// @Tags organizations
// @Accept json
// @Produce json
// @Param request body domain.CreateOrganizationRequest true "Datos de la Organización"
// @Success 201 {object} domain.Organization
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/organizations [post]
func (h *OrganizationHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(domain.UserIDKey).(string)
	if !ok || userID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "User ID not in context")
		return
	}

	var req domain.CreateOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validación simple
	if req.Name == "" {
		utils.RespondError(w, http.StatusBadRequest, "El nombre de la organización es obligatorio")
		return
	}

	org, err := h.service.CreateOrganization(r.Context(), userID, &req)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error interno al crear organización")
		return
	}

	utils.RespondJSON(w, http.StatusCreated, org)
}
