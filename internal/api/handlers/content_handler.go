package handlers

import (
	"encoding/json"
	"net/http"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/service"
	"semillapp-backend/pkg/utils"
)

type ContentHandler struct {
	service service.ContentService
}

func NewContentHandler(s service.ContentService) *ContentHandler {
	return &ContentHandler{service: s}
}

// CreateProgram maneja la creación de un programa educativo.
// @Summary Crear Programa
// @Description Crea un nuevo programa vinculado a la organización del usuario
// @Tags content
// @Accept json
// @Produce json
// @Param program body domain.CreateProgramRequest true "Datos del Programa"
// @Success 201 {object} domain.Program
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/programs [post]
func (h *ContentHandler) CreateProgram(w http.ResponseWriter, r *http.Request) {
	// Extraer orgID del contexto
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	var req domain.CreateProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	prog, err := h.service.CreateProgram(r.Context(), orgID, &req)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, prog)
}

// ListPrograms lista todos los programas de la organización.
// @Summary Listar Programas
// @Description Retorna todos los programas de la organización inyectada en el contexto
// @Tags content
// @Produce json
// @Success 200 {array} domain.Program
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/programs [get]
func (h *ContentHandler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	programs, err := h.service.ListPrograms(r.Context(), orgID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch programs")
		return
	}

	utils.RespondJSON(w, http.StatusOK, programs)
}
