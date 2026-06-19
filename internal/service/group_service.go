package service

import (
	"context"
	"errors"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
)

type GroupService interface {
	CreateGroup(ctx context.Context, orgID string, req *domain.CreateGroupRequest) (*domain.Group, error)
	ListGroups(ctx context.Context, orgID string, ledUserID string) ([]domain.Group, error)
}

type groupService struct {
	repo repository.GroupRepository
}

func NewGroupService(repo repository.GroupRepository) GroupService {
	return &groupService{repo: repo}
}

func (s *groupService) CreateGroup(ctx context.Context, orgID string, req *domain.CreateGroupRequest) (*domain.Group, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	if req.Name == "" {
		return nil, errors.New("group name is required")
	}
	if req.LEDUserID == "" {
		return nil, errors.New("led_user_id is required")
	}

	// En un escenario real: Validar aquí si el LEDUserID y el ApoyoUserID existen y son miembros activos
	// de la organización (organization_members). Para esta iteración confiamos en que el constraint
	// de DB foreign key hará su trabajo.

	return s.repo.CreateGroup(ctx, orgID, req)
}

func (s *groupService) ListGroups(ctx context.Context, orgID string, ledUserID string) ([]domain.Group, error) {
	if orgID == "" {
		return nil, errors.New("organization_id is required")
	}
	return s.repo.ListGroups(ctx, orgID, ledUserID)
}
