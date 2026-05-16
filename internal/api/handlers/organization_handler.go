package handlers

import (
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
// @Success 200 {object} domain.Organization
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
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
