package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"semillapp-backend/internal/domain"
)

type ContentRepository interface {
	CreateProgram(ctx context.Context, orgID string, p *domain.CreateProgramRequest) (*domain.Program, error)
	ListPrograms(ctx context.Context, orgID string) ([]domain.Program, error)
	ListProgramsByUserRole(ctx context.Context, orgID string, userID string) ([]domain.Program, error)
	CreateStudy(ctx context.Context, s *domain.CreateStudyRequest) (*domain.Study, error)
	ListStudiesByProgram(ctx context.Context, orgID string, programID string) ([]domain.Study, error)
	CreatePericope(ctx context.Context, p *domain.CreatePericopeRequest) (*domain.Pericope, error)
	CreateVerse(ctx context.Context, v *domain.CreateVerseRequest) (*domain.Verse, error)
}

type contentRepository struct {
	db *sql.DB
}

func NewContentRepository(db *sql.DB) ContentRepository {
	return &contentRepository{db: db}
}

func (r *contentRepository) CreateProgram(ctx context.Context, orgID string, p *domain.CreateProgramRequest) (*domain.Program, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Program{
			ID:             "mock-prog-id",
			OrganizationID: orgID,
			Title:          p.Title,
			Description:    p.Description,
			OrderIndex:     p.OrderIndex,
		}, nil
	}

	progID := uuid.New().String()
	now := time.Now()

	prog := &domain.Program{
		ID:             progID,
		OrganizationID: orgID,
		Title:          p.Title,
		Description:    p.Description,
		OrderIndex:     p.OrderIndex,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	query := `
		INSERT INTO programs (id, organization_id, title, description, order_index)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, prog.ID, prog.OrganizationID, prog.Title, prog.Description, prog.OrderIndex)
	if err != nil {
		return nil, err
	}

	return prog, nil
}

func (r *contentRepository) ListPrograms(ctx context.Context, orgID string) ([]domain.Program, error) {
	if r.db == nil {
		return []domain.Program{}, nil
	}

	query := `SELECT id, organization_id, title, description, order_index, created_at, updated_at FROM programs WHERE organization_id = ? ORDER BY order_index ASC`
	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var programs []domain.Program
	for rows.Next() {
		var p domain.Program
		if err := rows.Scan(&p.ID, &p.OrganizationID, &p.Title, &p.Description, &p.OrderIndex, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		programs = append(programs, p)
	}
	return programs, nil
}

func (r *contentRepository) ListProgramsByUserRole(ctx context.Context, orgID string, userID string) ([]domain.Program, error) {
	if r.db == nil {
		return []domain.Program{}, nil
	}

	query := `
		SELECT DISTINCT p.id, p.organization_id, p.title, p.description, p.order_index, p.created_at, p.updated_at
		FROM programs p
		JOIN groups g ON g.program_id = p.id
		WHERE p.organization_id = ? 
		  AND (g.led_user_id = ? OR g.apoyo_user_id = ?)
		ORDER BY p.order_index ASC
	`
	rows, err := r.db.QueryContext(ctx, query, orgID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var programs []domain.Program
	for rows.Next() {
		var p domain.Program
		if err := rows.Scan(&p.ID, &p.OrganizationID, &p.Title, &p.Description, &p.OrderIndex, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		programs = append(programs, p)
	}
	return programs, nil
}

func (r *contentRepository) CreateStudy(ctx context.Context, s *domain.CreateStudyRequest) (*domain.Study, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Study{
			ID:          "mock-study-id",
			ProgramID:   s.ProgramID,
			Title:       s.Title,
			Description: s.Description,
			OrderIndex:  s.OrderIndex,
		}, nil
	}

	studyID := uuid.New().String()
	now := time.Now()

	study := &domain.Study{
		ID:          studyID,
		ProgramID:   s.ProgramID,
		Title:       s.Title,
		Description: s.Description,
		OrderIndex:  s.OrderIndex,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	query := `
		INSERT INTO studies (id, program_id, title, description, order_index)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, study.ID, study.ProgramID, study.Title, study.Description, study.OrderIndex)
	if err != nil {
		return nil, err
	}

	return study, nil
}

func (r *contentRepository) CreatePericope(ctx context.Context, p *domain.CreatePericopeRequest) (*domain.Pericope, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Pericope{
			ID:         "mock-pericope-id",
			StudyID:    p.StudyID,
			Title:      p.Title,
			Context:    p.Context,
			OrderIndex: p.OrderIndex,
		}, nil
	}

	pericopeID := uuid.New().String()
	now := time.Now()

	pericope := &domain.Pericope{
		ID:         pericopeID,
		StudyID:    p.StudyID,
		Title:      p.Title,
		Context:    p.Context,
		OrderIndex: p.OrderIndex,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	query := `
		INSERT INTO pericopes (id, study_id, title, context, order_index)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, pericope.ID, pericope.StudyID, pericope.Title, pericope.Context, pericope.OrderIndex)
	if err != nil {
		return nil, err
	}

	return pericope, nil
}

func (r *contentRepository) CreateVerse(ctx context.Context, v *domain.CreateVerseRequest) (*domain.Verse, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Verse{
			ID:         "mock-verse-id",
			PericopeID: v.PericopeID,
			Reference:  v.Reference,
			Text:       v.Text,
			OrderIndex: v.OrderIndex,
		}, nil
	}

	verseID := uuid.New().String()
	now := time.Now()

	verse := &domain.Verse{
		ID:         verseID,
		PericopeID: v.PericopeID,
		Reference:  v.Reference,
		Text:       v.Text,
		OrderIndex: v.OrderIndex,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	query := `
		INSERT INTO verses (id, pericope_id, reference, text, order_index)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, verse.ID, verse.PericopeID, verse.Reference, verse.Text, verse.OrderIndex)
	if err != nil {
		return nil, err
	}

	return verse, nil
}

func (r *contentRepository) ListStudiesByProgram(ctx context.Context, orgID string, programID string) ([]domain.Study, error) {
	if r.db == nil {
		// Mock Mode
		return []domain.Study{
			{
				ID:          "mock-study-id",
				ProgramID:   programID,
				Title:       "Mock Study",
				Description: nil,
				OrderIndex:  1,
			},
		}, nil
	}

	query := `
		SELECT s.id, s.program_id, s.title, s.description, s.order_index, s.created_at, s.updated_at
		FROM studies s
		JOIN programs p ON s.program_id = p.id
		WHERE s.program_id = ? AND p.organization_id = ?
		ORDER BY s.order_index ASC
	`
	rows, err := r.db.QueryContext(ctx, query, programID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var studies []domain.Study
	for rows.Next() {
		var s domain.Study
		err := rows.Scan(&s.ID, &s.ProgramID, &s.Title, &s.Description, &s.OrderIndex, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		studies = append(studies, s)
	}

	return studies, nil
}
