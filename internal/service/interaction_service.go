package service

import (
	"context"
	"errors"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

type InteractionService interface {
	MarkAttendance(ctx context.Context, orgID, sessionID string, req *domain.CreateAttendanceRequest) (*domain.Attendance, error)
	CreateEvaluation(ctx context.Context, orgID, sessionID string, req *domain.CreateEvaluationRequest) (*domain.Evaluation, error)
}

type interactionService struct {
	repo repository.InteractionRepository
}

func NewInteractionService(repo repository.InteractionRepository) InteractionService {
	return &interactionService{repo: repo}
}

func (s *interactionService) MarkAttendance(ctx context.Context, orgID, sessionID string, req *domain.CreateAttendanceRequest) (*domain.Attendance, error) {
	if sessionID == "" || req.UserID == "" {
		return nil, errors.New("session_id and user_id are required")
	}

	validStatuses := map[string]bool{"present": true, "absent": true, "late": true}
	if !validStatuses[req.Status] {
		return nil, errors.New("invalid status: must be present, absent or late")
	}

	// En un escenario real: Validaríamos mediante otra llamada si orgID coincide con el group_id de la sessionID.
	return s.repo.MarkAttendance(ctx, sessionID, req)
}

func (s *interactionService) CreateEvaluation(ctx context.Context, orgID, sessionID string, req *domain.CreateEvaluationRequest) (*domain.Evaluation, error) {
	if sessionID == "" || req.UserID == "" {
		return nil, errors.New("session_id and user_id are required")
	}

	if req.Rating != nil && (*req.Rating < 1 || *req.Rating > 5) {
		return nil, errors.New("rating must be between 1 and 5")
	}

	return s.repo.CreateEvaluation(ctx, sessionID, req)
}
