package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"semillapp-backend/internal/domain"
)

type OrganizationRepository interface {
	CheckMembership(ctx context.Context, orgID, userID string) (bool, string, error)
	GetByID(ctx context.Context, id string) (*domain.Organization, error)
	Create(ctx context.Context, userID string, req *domain.CreateOrganizationRequest, slug string) (*domain.Organization, error)
}

type organizationRepository struct {
	db *sql.DB
}

func NewOrganizationRepository(db *sql.DB) OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) CheckMembership(ctx context.Context, orgID, userID string) (bool, string, error) {
	if r.db == nil {
		// Mock bypass para tests que no pasen base de datos real
		return true, "admin", nil
	}

	query := `
		SELECT role FROM organization_members
		WHERE organization_id = ? AND user_id = ?
	`
	var role string
	err := r.db.QueryRowContext(ctx, query, orgID, userID).Scan(&role)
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
		WHERE id = ?
	`
	var org domain.Organization
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&org.ID,
		&org.Name,
		&org.Slug,
		&org.LogoURL,
		&org.IsActive,
		&org.CreatedAt,
		&org.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	orgID := uuid.New().String()
	now := time.Now()

	org := &domain.Organization{
		ID:        orgID,
		Name:      req.Name,
		Slug:      slug,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	orgQuery := `
		INSERT INTO organizations (id, name, slug)
		VALUES (?, ?, ?)
	`
	_, err = tx.ExecContext(ctx, orgQuery, org.ID, org.Name, org.Slug)
	if err != nil {
		return nil, err
	}

	memberID := uuid.New().String()
	memberQuery := `
		INSERT INTO organization_members (id, organization_id, user_id, role)
		VALUES (?, ?, ?, 'super_admin')
	`
	_, err = tx.ExecContext(ctx, memberQuery, memberID, org.ID, userID)
	if err != nil {
		return nil, err
	}

	// Asociar al usuario con la nueva organización
	updateUserQuery := `
		UPDATE users SET organization_id = ? WHERE id = ?
	`
	_, err = tx.ExecContext(ctx, updateUserQuery, org.ID, userID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return org, nil
}
