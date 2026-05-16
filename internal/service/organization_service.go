package service

import (
	"context"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

type OrganizationService interface {
	GetOrganization(ctx context.Context, id string) (*domain.Organization, error)
}

type organizationService struct {
	repo repository.OrganizationRepository
}

func NewOrganizationService(repo repository.OrganizationRepository) OrganizationService {
	return &organizationService{repo: repo}
}

func (s *organizationService) GetOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	return s.repo.GetByID(ctx, id)
}
