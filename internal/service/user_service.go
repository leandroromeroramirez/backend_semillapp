package service

import (
	"context"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

// UserService define la interfaz de lógica de negocio para usuarios
type UserService interface {
	GetUser(ctx context.Context, id string) (*domain.User, error)
	CreateUser(ctx context.Context, user *domain.User) error
	ListByOrganization(ctx context.Context, orgID string) ([]domain.UserSummary, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService crea una nueva instancia de UserService
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) CreateUser(ctx context.Context, user *domain.User) error {
	// Aquí aplicaríamos lógica de negocio (ej. hashear contraseña, validar email)
	return s.repo.Create(ctx, user)
}

func (s *userService) ListByOrganization(ctx context.Context, orgID string) ([]domain.UserSummary, error) {
	if orgID == "" {
		return nil, domain.ErrUnauthorized
	}
	return s.repo.ListByOrganization(ctx, orgID)
}
