package handlers

import (
	"encoding/json"
	"net/http"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/service"
	"semillapp-backend/pkg/utils"
)

type InteractionHandler struct {
	service service.InteractionService
}

func NewInteractionHandler(s service.InteractionService) *InteractionHandler {
	return &InteractionHandler{service: s}
}

// MarkAttendance registra la asistencia a una sesión.
// @Summary Registrar Asistencia
// @Description Marca a un usuario como presente, ausente o tarde en una sesión
// @Tags interactions
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param id path string true "Session ID"
// @Param attendance body domain.CreateAttendanceRequest true "Datos de Asistencia"
// @Success 201 {object} domain.Attendance
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/sessions/{id}/attendances [post]
func (h *InteractionHandler) MarkAttendance(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	sessionID := r.PathValue("id")
	if sessionID == "" {
		utils.RespondError(w, http.StatusBadRequest, "session_id path parameter is required")
		return
	}

	var req domain.CreateAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	att, err := h.service.MarkAttendance(r.Context(), orgID, sessionID, &req)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, att)
}

// CreateEvaluation registra la evaluación o feedback de una sesión.
// @Summary Crear Evaluación
// @Description Añade notas y calificación a una sesión por parte de un usuario
// @Tags interactions
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param id path string true "Session ID"
// @Param evaluation body domain.CreateEvaluationRequest true "Datos de la Evaluación"
// @Success 201 {object} domain.Evaluation
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/sessions/{id}/evaluations [post]
func (h *InteractionHandler) CreateEvaluation(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	sessionID := r.PathValue("id")
	if sessionID == "" {
		utils.RespondError(w, http.StatusBadRequest, "session_id path parameter is required")
		return
	}

	var req domain.CreateEvaluationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	eval, err := h.service.CreateEvaluation(r.Context(), orgID, sessionID, &req)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, eval)
}
