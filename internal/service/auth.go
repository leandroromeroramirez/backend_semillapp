package service

import (
	"context"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

type AuthService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) domain.AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Login(ctx context.Context, userName, password string) (string, error) {
	user, err := s.userRepo.GetByUserName(ctx, userName)
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}
	if user == nil {
		return "", domain.ErrInvalidCredentials
	}

	// Comparación en texto plano (temporal)
	if user.Password != password {
		return "", domain.ErrInvalidCredentials
	}

	return user.ID, nil
}
