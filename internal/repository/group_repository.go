package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"semillapp-backend/internal/domain"
)

type GroupRepository interface {
	CreateGroup(ctx context.Context, orgID string, req *domain.CreateGroupRequest) (*domain.Group, error)
	ListGroups(ctx context.Context, orgID string, ledUserID string) ([]domain.Group, error)
}

type groupRepository struct {
	db *sql.DB
}

func NewGroupRepository(db *sql.DB) GroupRepository {
	return &groupRepository{db: db}
}

func (r *groupRepository) CreateGroup(ctx context.Context, orgID string, p *domain.CreateGroupRequest) (*domain.Group, error) {
	if r.db == nil {
		// Mock Mode
		return &domain.Group{
			ID:             "mock-group-id",
			OrganizationID: orgID,
			Name:           p.Name,
			LEDUserID:      p.LEDUserID,
			ApoyoUserID:    p.ApoyoUserID,
		}, nil
	}

	groupID := uuid.New().String()
	now := time.Now()

	grp := &domain.Group{
		ID:                groupID,
		OrganizationID:    orgID,
		Name:              p.Name,
		LEDUserID:         p.LEDUserID,
		ApoyoUserID:       p.ApoyoUserID,
		ProgramID:         p.ProgramID,
		StudyID:           p.StudyID,
		CurrentPericopeID: nil,
		MeetingAddress:    p.MeetingAddress,
		MeetingDayOfWeek:  p.MeetingDayOfWeek,
		IsActive:          true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	query := `
		INSERT INTO groups (id, organization_id, name, led_user_id, apoyo_user_id, program_id, study_id, meeting_address, meeting_day_of_week)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		grp.ID,
		grp.OrganizationID,
		grp.Name,
		grp.LEDUserID,
		grp.ApoyoUserID,
		grp.ProgramID,
		grp.StudyID,
		grp.MeetingAddress,
		grp.MeetingDayOfWeek,
	)
	if err != nil {
		return nil, err
	}

	return grp, nil
}

func (r *groupRepository) ListGroups(ctx context.Context, orgID string, ledUserID string) ([]domain.Group, error) {
	if r.db == nil {
		// Mock Mode
		mockGroups := []domain.Group{
			{
				ID:             "mock-group-1",
				OrganizationID: orgID,
				Name:           "Grupo A",
				LEDUserID:      "led-1",
				IsActive:       true,
			},
			{
				ID:             "mock-group-2",
				OrganizationID: orgID,
				Name:           "Grupo B",
				LEDUserID:      "led-2",
				IsActive:       true,
			},
		}
		if ledUserID != "" {
			var filtered []domain.Group
			for _, g := range mockGroups {
				if g.LEDUserID == ledUserID {
					filtered = append(filtered, g)
				}
			}
			return filtered, nil
		}
		return mockGroups, nil
	}

	var query string
	var args []interface{}

	if ledUserID != "" {
		query = `SELECT id, organization_id, name, led_user_id, apoyo_user_id, is_active, created_at, updated_at FROM groups WHERE organization_id = ? AND led_user_id = ? AND is_active = true ORDER BY created_at DESC`
		args = []interface{}{orgID, ledUserID}
	} else {
		query = `SELECT id, organization_id, name, led_user_id, apoyo_user_id, is_active, created_at, updated_at FROM groups WHERE organization_id = ? AND is_active = true ORDER BY created_at DESC`
		args = []interface{}{orgID}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []domain.Group
	for rows.Next() {
		var g domain.Group
		if err := rows.Scan(&g.ID, &g.OrganizationID, &g.Name, &g.LEDUserID, &g.ApoyoUserID, &g.IsActive, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, nil
}
