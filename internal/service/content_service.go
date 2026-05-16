package service

import (
	"context"
	"errors"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

type ContentService interface {
	CreateProgram(ctx context.Context, orgID string, req *domain.CreateProgramRequest) (*domain.Program, error)
	ListPrograms(ctx context.Context, orgID string) ([]domain.Program, error)
}

type contentService struct {
	repo repository.ContentRepository
}

func NewContentService(repo repository.ContentRepository) ContentService {
	return &contentService{repo: repo}
}

func (s *contentService) CreateProgram(ctx context.Context, orgID string, req *domain.CreateProgramRequest) (*domain.Program, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	if req.Title == "" {
		return nil, errors.New("title is required")
	}

	return s.repo.CreateProgram(ctx, orgID, req)
}

func (s *contentService) ListPrograms(ctx context.Context, orgID string) ([]domain.Program, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	return s.repo.ListPrograms(ctx, orgID)
}
