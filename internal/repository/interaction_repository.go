package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"semillapp-backend/internal/domain"
)

type InteractionRepository interface {
	MarkAttendance(ctx context.Context, sessionID string, req *domain.CreateAttendanceRequest) (*domain.Attendance, error)
	CreateEvaluation(ctx context.Context, sessionID string, req *domain.CreateEvaluationRequest) (*domain.Evaluation, error)
}

type interactionRepository struct {
	db *sql.DB
}

func NewInteractionRepository(db *sql.DB) InteractionRepository {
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

	att := &domain.Attendance{
		SessionID: sessionID,
		UserID:    req.UserID,
		Status:    req.Status,
	}

	newID := uuid.New().String()
	query := `
		INSERT INTO attendances (id, session_id, user_id, status)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE status = VALUES(status)
	`
	_, err := r.db.ExecContext(ctx, query, newID, sessionID, req.UserID, req.Status)
	if err != nil {
		return nil, err
	}

	// Recuperar el registro final (ID real y creado en base de datos)
	selectQuery := `SELECT id, created_at FROM attendances WHERE session_id = ? AND user_id = ?`
	err = r.db.QueryRowContext(ctx, selectQuery, sessionID, req.UserID).Scan(&att.ID, &att.CreatedAt)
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

	eval := &domain.Evaluation{
		SessionID: sessionID,
		UserID:    req.UserID,
		Notes:     req.Notes,
		Rating:    req.Rating,
	}

	newID := uuid.New().String()
	query := `
		INSERT INTO evaluations (id, session_id, user_id, notes, rating)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE notes = VALUES(notes), rating = VALUES(rating)
	`
	_, err := r.db.ExecContext(ctx, query, newID, sessionID, req.UserID, req.Notes, req.Rating)
	if err != nil {
		return nil, err
	}

	// Recuperar el registro final
	selectQuery := `SELECT id, created_at FROM evaluations WHERE session_id = ? AND user_id = ?`
	err = r.db.QueryRowContext(ctx, selectQuery, sessionID, req.UserID).Scan(&eval.ID, &eval.CreatedAt)
	if err != nil {
		return nil, err
	}

	return eval, nil
}
