package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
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
	db *pgxpool.Pool
}

// NewUserRepository crea una nueva instancia de UserRepository
func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if r.db == nil {
		// Modo mock
		return nil, nil
	}

	var user domain.User
	query := `SELECT id, organization_id, user_name, full_name, avatar_url, created_at, updated_at FROM users WHERE id = $1`
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.OrganizationID,
		&user.UserName,
		&user.FullName,
		&user.AvatarURL,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByUserName(ctx context.Context, userName string) (*domain.User, error) {
	if r.db == nil {
		return nil, nil
	}

	var user domain.User
	query := `SELECT id, organization_id, user_name, password, full_name, avatar_url, created_at, updated_at FROM users WHERE user_name = $1`
	err := r.db.QueryRow(ctx, query, userName).Scan(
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
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	if r.db == nil {
		// Modo mock
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	userQuery := `
		INSERT INTO users (id, organization_id, user_name, password, full_name, avatar_url)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(ctx, userQuery,
		user.OrganizationID,
		user.UserName,
		user.Password,
		user.FullName,
		user.AvatarURL,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return err
	}

	memberQuery := `
		INSERT INTO organization_members (organization_id, user_id, role)
		VALUES ($1, $2, 'led')
	`
	_, err = tx.Exec(ctx, memberQuery, user.OrganizationID, user.ID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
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
		WHERE organization_id = $1
		ORDER BY full_name ASC
	`
	rows, err := r.db.Query(ctx, query, orgID)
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
