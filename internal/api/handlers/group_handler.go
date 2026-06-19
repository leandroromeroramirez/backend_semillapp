package handlers

import (
	"encoding/json"
	"net/http"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/service"
	"semillapp-backend/pkg/utils"
)

type GroupHandler struct {
	service service.GroupService
}

func NewGroupHandler(s service.GroupService) *GroupHandler {
	return &GroupHandler{service: s}
}

// CreateGroup maneja la creación de un grupo.
// @Summary Crear Grupo
// @Description Crea un nuevo grupo de enseñanza
// @Tags groups
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param group body domain.CreateGroupRequest true "Datos del Grupo"
// @Success 201 {object} domain.Group
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/groups [post]
func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	var req domain.CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	grp, err := h.service.CreateGroup(r.Context(), orgID, &req)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, grp)
}

// ListGroups lista todos los grupos activos de la organización.
// @Summary Listar Grupos
// @Description Retorna todos los grupos de la organización inyectada en el contexto
// @Tags groups
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Success 200 {array} domain.Group
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/groups [get]
func (h *GroupHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	groups, err := h.service.ListGroups(r.Context(), orgID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch groups")
		return
	}

	utils.RespondJSON(w, http.StatusOK, groups)
}
