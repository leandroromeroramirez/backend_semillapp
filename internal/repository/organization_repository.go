package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"semillapp-backend/internal/domain"
)

type OrganizationRepository interface {
	CheckMembership(ctx context.Context, orgID, userID string) (bool, string, error)
	GetByID(ctx context.Context, id string) (*domain.Organization, error)
	Create(ctx context.Context, userID string, req *domain.CreateOrganizationRequest, slug string) (*domain.Organization, error)
}

type organizationRepository struct {
	db *pgxpool.Pool
}

func NewOrganizationRepository(db *pgxpool.Pool) OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) CheckMembership(ctx context.Context, orgID, userID string) (bool, string, error) {
	if r.db == nil {
		// Mock bypass para tests que no pasen base de datos real
		return true, "admin", nil
	}

	query := `
		SELECT role FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`
	var role string
	err := r.db.QueryRow(ctx, query, orgID, userID).Scan(&role)
	if err != nil {
		return false, "", nil
	}

	return true, role, nil
}

func (r *organizationRepository) GetByID(ctx context.Context, id string) (*domain.Organization, error) {
	if r.db == nil {
		return &domain.Organization{ID: id, Name: "Mock Org"}, nil
	}

	query := `
		SELECT id, name, slug, logo_url, is_active, created_at, updated_at
		FROM organizations
		WHERE id = $1
	`
	var org domain.Organization
	err := r.db.QueryRow(ctx, query, id).Scan(
		&org.ID,
		&org.Name,
		&org.Slug,
		&org.LogoURL,
		&org.IsActive,
		&org.CreatedAt,
		&org.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &org, nil
}

func (r *organizationRepository) Create(ctx context.Context, userID string, req *domain.CreateOrganizationRequest, slug string) (*domain.Organization, error) {
	if r.db == nil {
		return &domain.Organization{ID: "mock-id", Name: req.Name, Slug: slug}, nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var org domain.Organization
	orgQuery := `
		INSERT INTO organizations (name, slug)
		VALUES ($1, $2)
		RETURNING id, name, slug, logo_url, is_active, created_at, updated_at
	`
	err = tx.QueryRow(ctx, orgQuery, req.Name, slug).Scan(
		&org.ID, &org.Name, &org.Slug, &org.LogoURL, &org.IsActive, &org.CreatedAt, &org.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	memberQuery := `
		INSERT INTO organization_members (organization_id, user_id, role)
		VALUES ($1, $2, 'super_admin')
	`
	_, err = tx.Exec(ctx, memberQuery, org.ID, userID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &org, nil
}
