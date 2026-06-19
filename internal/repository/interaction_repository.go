package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"semillapp-backend/internal/domain"
)

type InteractionRepository interface {
	MarkAttendance(ctx context.Context, sessionID string, req *domain.CreateAttendanceRequest) (*domain.Attendance, error)
	CreateEvaluation(ctx context.Context, sessionID string, req *domain.CreateEvaluationRequest) (*domain.Evaluation, error)
}

type interactionRepository struct {
	db *pgxpool.Pool
}

func NewInteractionRepository(db *pgxpool.Pool) InteractionRepository {
	return &interactionRepository{db: db}
}

func (r *interactionRepository) MarkAttendance(ctx context.Context, sessionID string, req *domain.CreateAttendanceRequest) (*domain.Attendance, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Attendance{
			ID:        "mock-attendance-id",
			SessionID: sessionID,
			UserID:    req.UserID,
			Status:    req.Status,
		}, nil
	}

	query := `
		INSERT INTO attendances (session_id, user_id, status)
		VALUES ($1, $2, $3)
		ON CONFLICT (session_id, user_id) 
		DO UPDATE SET status = EXCLUDED.status
		RETURNING id, created_at
	`

	att := &domain.Attendance{
		SessionID: sessionID,
		UserID:    req.UserID,
		Status:    req.Status,
	}

	err := r.db.QueryRow(ctx, query, sessionID, req.UserID, req.Status).Scan(&att.ID, &att.CreatedAt)
	if err != nil {
		return nil, err
	}

	return att, nil
}

func (r *interactionRepository) CreateEvaluation(ctx context.Context, sessionID string, req *domain.CreateEvaluationRequest) (*domain.Evaluation, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Evaluation{
			ID:        "mock-evaluation-id",
			SessionID: sessionID,
			UserID:    req.UserID,
			Notes:     req.Notes,
			Rating:    req.Rating,
		}, nil
	}

	query := `
		INSERT INTO evaluations (session_id, user_id, notes, rating)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (session_id, user_id) 
		DO UPDATE SET notes = EXCLUDED.notes, rating = EXCLUDED.rating
		RETURNING id, created_at
	`

	eval := &domain.Evaluation{
		SessionID: sessionID,
		UserID:    req.UserID,
		Notes:     req.Notes,
		Rating:    req.Rating,
	}

	err := r.db.QueryRow(ctx, query, sessionID, req.UserID, req.Notes, req.Rating).Scan(&eval.ID, &eval.CreatedAt)
	if err != nil {
		return nil, err
	}

	return eval, nil
}
