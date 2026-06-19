package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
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
	db *pgxpool.Pool
}

func NewContentRepository(db *pgxpool.Pool) ContentRepository {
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

	query := `
		INSERT INTO programs (organization_id, title, description, order_index)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	prog := &domain.Program{
		OrganizationID: orgID,
		Title:          p.Title,
		Description:    p.Description,
		OrderIndex:     p.OrderIndex,
	}

	err := r.db.QueryRow(ctx, query, orgID, p.Title, p.Description, p.OrderIndex).
		Scan(&prog.ID, &prog.CreatedAt, &prog.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return prog, nil
}

func (r *contentRepository) ListPrograms(ctx context.Context, orgID string) ([]domain.Program, error) {
	if r.db == nil {
		return []domain.Program{}, nil
	}

	query := `SELECT id, organization_id, title, description, order_index, created_at, updated_at FROM programs WHERE organization_id = $1 ORDER BY order_index ASC`
	rows, err := r.db.Query(ctx, query, orgID)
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
		WHERE p.organization_id = $1 
		  AND (g.led_user_id = $2 OR g.apoyo_user_id = $2)
		ORDER BY p.order_index ASC
	`
	rows, err := r.db.Query(ctx, query, orgID, userID)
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

	query := `
		INSERT INTO studies (program_id, title, description, order_index)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	study := &domain.Study{
		ProgramID:   s.ProgramID,
		Title:       s.Title,
		Description: s.Description,
		OrderIndex:  s.OrderIndex,
	}

	err := r.db.QueryRow(ctx, query, s.ProgramID, s.Title, s.Description, s.OrderIndex).
		Scan(&study.ID, &study.CreatedAt, &study.UpdatedAt)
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

	query := `
		INSERT INTO pericopes (study_id, title, context, order_index)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	pericope := &domain.Pericope{
		StudyID:    p.StudyID,
		Title:      p.Title,
		Context:    p.Context,
		OrderIndex: p.OrderIndex,
	}

	err := r.db.QueryRow(ctx, query, p.StudyID, p.Title, p.Context, p.OrderIndex).
		Scan(&pericope.ID, &pericope.CreatedAt, &pericope.UpdatedAt)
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

	query := `
		INSERT INTO verses (pericope_id, reference, text, order_index)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	verse := &domain.Verse{
		PericopeID: v.PericopeID,
		Reference:  v.Reference,
		Text:       v.Text,
		OrderIndex: v.OrderIndex,
	}

	err := r.db.QueryRow(ctx, query, v.PericopeID, v.Reference, v.Text, v.OrderIndex).
		Scan(&verse.ID, &verse.CreatedAt, &verse.UpdatedAt)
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
		WHERE s.program_id = $1 AND p.organization_id = $2
		ORDER BY s.order_index ASC
	`
	rows, err := r.db.Query(ctx, query, programID, orgID)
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
