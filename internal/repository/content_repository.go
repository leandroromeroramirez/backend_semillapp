package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"semillapp-backend/internal/domain"
)

type ContentRepository interface {
	CreateProgram(ctx context.Context, orgID string, p *domain.CreateProgramRequest) (*domain.Program, error)
	ListPrograms(ctx context.Context, orgID string) ([]domain.Program, error)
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
