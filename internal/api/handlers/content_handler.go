package handlers

import (
	"encoding/json"
	"errors"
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
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param program body domain.CreateProgramRequest true "Datos del Programa"
// @Success 201 {object} domain.Program
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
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
// @Param X-Organization-ID header string true "ID de la Organización"
// @Success 200 {array} domain.Program
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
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

// ListProgramsByUserRole lista los programas de los grupos donde un usuario es líder o apoyo.
// @Summary Listar Programas por Rol
// @Description Retorna todos los programas de los grupos donde el usuario especificado es líder o apoyo
// @Tags content
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param user_id path string true "ID del Usuario"
// @Success 200 {array} domain.Program
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/users/{user_id}/programs [get]
func (h *ContentHandler) ListProgramsByUserRole(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	userID := r.PathValue("user_id")
	if userID == "" {
		utils.RespondError(w, http.StatusBadRequest, "Missing user_id parameter")
		return
	}

	programs, err := h.service.ListProgramsByUserRole(r.Context(), orgID, userID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch programs by user role")
		return
	}

	utils.RespondJSON(w, http.StatusOK, programs)
}

// CreateStudy maneja la creación de un estudio dentro de un programa.
// @Summary Crear Estudio
// @Description Crea un nuevo estudio vinculado a un programa existente
// @Tags content
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param study body domain.CreateStudyRequest true "Datos del Estudio"
// @Success 201 {object} domain.Study
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/studies [post]
func (h *ContentHandler) CreateStudy(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	var req domain.CreateStudyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	study, err := h.service.CreateStudy(r.Context(), &req)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, study)
}

// CreatePericope maneja la creación de una perícopa dentro de un estudio.
// @Summary Crear Perícopa
// @Description Crea una nueva perícopa vinculada a un estudio existente
// @Tags content
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param pericope body domain.CreatePericopeRequest true "Datos de la Perícopa"
// @Success 201 {object} domain.Pericope
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/pericopes [post]
func (h *ContentHandler) CreatePericope(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	var req domain.CreatePericopeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	pericope, err := h.service.CreatePericope(r.Context(), &req)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, pericope)
}

// CreateVerse maneja la creación masiva de versículos dentro de una perícopa.
// @Summary Crear Versículos en Lote
// @Description Crea múltiples versículos vinculados a perícopas existentes
// @Tags content
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param verses body []domain.CreateVerseRequest true "Datos de los Versículos"
// @Success 200 "OK"
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/verses [post]
func (h *ContentHandler) CreateVerse(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	var reqs []domain.CreateVerseRequest
	if err := json.NewDecoder(r.Body).Decode(&reqs); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	err := h.service.CreateVerse(r.Context(), reqs)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
}

// ListStudies lista todos los estudios de un programa.
// @Summary Listar Estudios por Programa
// @Description Retorna todos los estudios del programa especificado vinculados a la organización del usuario
// @Tags content
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param program_id path string true "ID del Programa"
// @Success 200 {array} domain.Study
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/programs/{program_id}/studies [get]
func (h *ContentHandler) ListStudies(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	programID := r.PathValue("program_id")
	if programID == "" {
		utils.RespondError(w, http.StatusBadRequest, "Missing program_id parameter")
		return
	}

	studies, err := h.service.ListStudiesByProgram(r.Context(), orgID, programID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to fetch studies")
		return
	}

	utils.RespondJSON(w, http.StatusOK, studies)
}

// GetPericopeDetail obtiene el detalle completo de una perícopa incluyendo sus versículos.
// @Summary Obtener Detalle de Perícopa
// @Description Retorna la información de la perícopa especificada y la lista de todos sus versículos asociados
// @Tags content
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param study_id path string true "ID del Estudio"
// @Param pericope_id path string true "ID de la Perícopa"
// @Success 200 {object} domain.PericopeDetail
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/studies/{study_id}/pericopes/{pericope_id} [get]
func (h *ContentHandler) GetPericopeDetail(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(domain.OrganizationIDKey).(string)
	if !ok || orgID == "" {
		utils.RespondError(w, http.StatusUnauthorized, "Organization not found in context")
		return
	}

	studyID := r.PathValue("study_id")
	if studyID == "" {
		utils.RespondError(w, http.StatusBadRequest, "Missing study_id parameter")
		return
	}

	pericopeID := r.PathValue("pericope_id")
	if pericopeID == "" {
		utils.RespondError(w, http.StatusBadRequest, "Missing pericope_id parameter")
		return
	}

	detail, err := h.service.GetPericopeDetail(r.Context(), orgID, studyID, pericopeID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			utils.RespondError(w, http.StatusNotFound, "Pericope not found")
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, detail)
}
