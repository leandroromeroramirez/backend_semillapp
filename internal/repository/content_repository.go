package repository

import (
	"context"
	"database/sql"
	"fmt"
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
	CreateVerse(ctx context.Context, verses []domain.CreateVerseRequest) error
	GetPericopeDetail(ctx context.Context, orgID string, studyID string, pericopeID string) (*domain.PericopeDetail, error)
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

func (r *contentRepository) CreateVerse(ctx context.Context, verses []domain.CreateVerseRequest) error {
	if r.db == nil {
		// Mock Mode
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Se revierte automáticamente si ocurre algún pánico o retorno antes de Commit

	// Validar que todas las pericopes referenciadas existan en la BD
	uniquePericopes := make(map[string]bool)
	for _, v := range verses {
		uniquePericopes[v.PericopeID] = true
	}

	for pericopeID := range uniquePericopes {
		var id string
		err := tx.QueryRowContext(ctx, "SELECT id FROM pericopes WHERE id = ?", pericopeID).Scan(&id)
		if err == sql.ErrNoRows {
			return fmt.Errorf("pericope not found: %s", pericopeID)
		} else if err != nil {
			return err
		}
	}

	query := `
		INSERT INTO verses (id, pericope_id, reference, text, order_index)
		VALUES (?, ?, ?, ?, ?)
	`

	for _, v := range verses {
		verseID := uuid.New().String()
		_, err := tx.ExecContext(ctx, query, verseID, v.PericopeID, v.Reference, v.Text, v.OrderIndex)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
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

func (r *contentRepository) GetPericopeDetail(ctx context.Context, orgID string, studyID string, pericopeID string) (*domain.PericopeDetail, error) {
	if r.db == nil {
		// Mock Mode
		now := time.Now()
		return &domain.PericopeDetail{
			ID:         pericopeID,
			StudyID:    studyID,
			Title:      "Mock Pericope Detail",
			Context:    nil,
			OrderIndex: 1,
			CreatedAt:  now,
			UpdatedAt:  now,
			Verses: []domain.Verse{
				{
					ID:         "mock-verse-1",
					PericopeID: pericopeID,
					Reference:  "Génesis 1:1",
					Text:       "En el principio creó Dios los cielos y la tierra.",
					OrderIndex: 1,
					CreatedAt:  now,
					UpdatedAt:  now,
				},
			},
		}, nil
	}

	// 1. Obtener la perícopa asegurando que pertenezca a la organización (multi-tenancy)
	pericopeQuery := `
		SELECT p.id, p.study_id, p.title, p.context, p.order_index, p.created_at, p.updated_at
		FROM pericopes p
		JOIN studies s ON p.study_id = s.id
		JOIN programs pr ON s.program_id = pr.id
		WHERE p.id = ? AND p.study_id = ? AND pr.organization_id = ?
	`

	var p domain.PericopeDetail
	err := r.db.QueryRowContext(ctx, pericopeQuery, pericopeID, studyID, orgID).Scan(
		&p.ID, &p.StudyID, &p.Title, &p.Context, &p.OrderIndex, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	} else if err != nil {
		return nil, err
	}

	// 2. Obtener los versículos asociados
	versesQuery := `
		SELECT id, pericope_id, reference, text, order_index, created_at, updated_at
		FROM verses
		WHERE pericope_id = ?
		ORDER BY order_index ASC
	`

	rows, err := r.db.QueryContext(ctx, versesQuery, pericopeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var verses []domain.Verse
	for rows.Next() {
		var v domain.Verse
		err := rows.Scan(&v.ID, &v.PericopeID, &v.Reference, &v.Text, &v.OrderIndex, &v.CreatedAt, &v.UpdatedAt)
		if err != nil {
			return nil, err
		}
		verses = append(verses, v)
	}

	p.Verses = verses
	return &p, nil
}
