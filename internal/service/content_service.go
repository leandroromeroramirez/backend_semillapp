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
	ListProgramsByUserRole(ctx context.Context, orgID string, userID string) ([]domain.Program, error)
	CreateStudy(ctx context.Context, req *domain.CreateStudyRequest) (*domain.Study, error)
	ListStudiesByProgram(ctx context.Context, orgID string, programID string) ([]domain.Study, error)
	CreatePericope(ctx context.Context, req *domain.CreatePericopeRequest) (*domain.Pericope, error)
	CreateVerse(ctx context.Context, reqs []domain.CreateVerseRequest) error
	GetPericopeDetail(ctx context.Context, orgID string, studyID string, pericopeID string) (*domain.PericopeDetail, error)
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

func (s *contentService) ListProgramsByUserRole(ctx context.Context, orgID string, userID string) ([]domain.Program, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	return s.repo.ListProgramsByUserRole(ctx, orgID, userID)
}

func (s *contentService) CreateStudy(ctx context.Context, req *domain.CreateStudyRequest) (*domain.Study, error) {
	if req.ProgramID == "" {
		return nil, errors.New("program_id is required")
	}
	if req.Title == "" {
		return nil, errors.New("title is required")
	}
	return s.repo.CreateStudy(ctx, req)
}

func (s *contentService) CreatePericope(ctx context.Context, req *domain.CreatePericopeRequest) (*domain.Pericope, error) {
	if req.StudyID == "" {
		return nil, errors.New("study_id is required")
	}
	if req.Title == "" {
		return nil, errors.New("title is required")
	}
	return s.repo.CreatePericope(ctx, req)
}

func (s *contentService) CreateVerse(ctx context.Context, reqs []domain.CreateVerseRequest) error {
	if len(reqs) == 0 {
		return errors.New("verses list cannot be empty")
	}

	for _, req := range reqs {
		if req.PericopeID == "" {
			return errors.New("pericope_id is required for all verses")
		}
		if req.Reference == "" {
			return errors.New("reference is required for all verses")
		}
		if req.Text == "" {
			return errors.New("text is required for all verses")
		}
	}

	return s.repo.CreateVerse(ctx, reqs)
}

func (s *contentService) ListStudiesByProgram(ctx context.Context, orgID string, programID string) ([]domain.Study, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	if programID == "" {
		return nil, errors.New("program_id is required")
	}
	return s.repo.ListStudiesByProgram(ctx, orgID, programID)
}

func (s *contentService) GetPericopeDetail(ctx context.Context, orgID string, studyID string, pericopeID string) (*domain.PericopeDetail, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	if studyID == "" {
		return nil, errors.New("study_id is required")
	}
	if pericopeID == "" {
		return nil, errors.New("pericope_id is required")
	}
	return s.repo.GetPericopeDetail(ctx, orgID, studyID, pericopeID)
}
