package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"semillapp-backend/internal/domain"
)

// UserRepository define la interfaz para interactuar con los datos de usuarios
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByUserName(ctx context.Context, userName string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
	ListByOrganization(ctx context.Context, orgID string) ([]domain.UserSummary, error)
}

// userRepository implementa UserRepository
type userRepository struct {
	db *sql.DB
}

// NewUserRepository crea una nueva instancia de UserRepository
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if r.db == nil {
		// Modo mock
		return nil, nil
	}

	var user domain.User
	query := `SELECT id, organization_id, user_name, full_name, avatar_url, created_at, updated_at FROM users WHERE id = ?`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.OrganizationID,
		&user.UserName,
		&user.FullName,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByUserName(ctx context.Context, userName string) (*domain.User, error) {
	if r.db == nil {
		return nil, nil
	}

	var user domain.User
	query := `SELECT id, organization_id, user_name, password, full_name, avatar_url, created_at, updated_at FROM users WHERE user_name = ?`
	err := r.db.QueryRowContext(ctx, query, userName).Scan(
		&user.ID,
		&user.OrganizationID,
		&user.UserName,
		&user.Password,
		&user.FullName,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	if r.db == nil {
		// Modo mock
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	userID := uuid.New().String()
	now := time.Now()

	user.ID = userID
	user.CreatedAt = now
	user.UpdatedAt = now

	// Determinar si hay organización
	var orgIDToInsert interface{}
	hasOrg := false
	if user.OrganizationID != nil && *user.OrganizationID != "" {
		orgIDToInsert = *user.OrganizationID
		hasOrg = true
	} else {
		orgIDToInsert = nil
	}

	userQuery := `
		INSERT INTO users (id, organization_id, user_name, password, full_name, avatar_url)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err = tx.ExecContext(ctx, userQuery,
		user.ID,
		orgIDToInsert,
		user.UserName,
		user.Password,
		user.FullName,
		user.AvatarURL,
	)
	if err != nil {
		return err
	}

	if hasOrg {
		memberID := uuid.New().String()
		memberQuery := `
			INSERT INTO organization_members (id, organization_id, user_id, role)
			VALUES (?, ?, ?, 'led')
		`
		_, err = tx.ExecContext(ctx, memberQuery, memberID, *user.OrganizationID, user.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()

}

func (r *userRepository) ListByOrganization(ctx context.Context, orgID string) ([]domain.UserSummary, error) {
	if r.db == nil {
		// Mock Mode
		return []domain.UserSummary{
			{ID: "mock-user-1", FullName: "Leandro Romero"},
			{ID: "mock-user-2", FullName: "Test User"},
		}, nil
	}

	query := `
		SELECT id, full_name
		FROM users
		WHERE organization_id = ?
		ORDER BY full_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.UserSummary
	for rows.Next() {
		var u domain.UserSummary
		if err := rows.Scan(&u.ID, &u.FullName); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}
