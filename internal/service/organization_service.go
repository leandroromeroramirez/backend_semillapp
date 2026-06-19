package service

import (
	"context"
	"strings"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

type OrganizationService interface {
	GetOrganization(ctx context.Context, id string) (*domain.Organization, error)
	CreateOrganization(ctx context.Context, userID string, req *domain.CreateOrganizationRequest) (*domain.Organization, error)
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

func (s *organizationService) CreateOrganization(ctx context.Context, userID string, req *domain.CreateOrganizationRequest) (*domain.Organization, error) {
	slug := strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))
	return s.repo.Create(ctx, userID, req, slug)
}
