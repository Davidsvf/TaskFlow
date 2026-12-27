package service

import (
	"context"
	"errors"
	"strings"

	"taskflow/internal/model"
	"taskflow/internal/repository"

	"github.com/google/uuid"
)

type ProjectService struct {
	projectRepository *repository.ProjectRepository
	memberRepository  *repository.ProjectMemberRepository
}

func NewProjectService(
	projectRepository *repository.ProjectRepository,
	memberRepository *repository.ProjectMemberRepository,
) *ProjectService {
	return &ProjectService{
		projectRepository: projectRepository,
		memberRepository:  memberRepository,
	}
}

func (s *ProjectService) Create(
	ctx context.Context,
	actorID uuid.UUID,
	name string,
	description *string,
) (*model.Project, error) {
	name = strings.TrimSpace(name)
	if actorID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}

	created, err := s.projectRepository.Create(ctx, &model.Project{
		CreatedBy:   actorID,
		Name:        name,
		Description: description,
		Status:      model.StatusActive,
	})
	if err != nil {
		return nil, err
	}

	_, err = s.memberRepository.Add(ctx, &model.ProjectMember{
		ProjectID: created.ID,
		UserID:    actorID,
		Role:      model.ProjectRoleManager,
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *ProjectService) GetByID(ctx context.Context, actorID uuid.UUID, actorRole model.UserRole, projectID uuid.UUID) (*model.Project, error) {
	if projectID == uuid.Nil || actorID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if actorRole != model.RoleAdmin {
		if _, err := s.memberRepository.GetByKey(ctx, projectID, actorID); err != nil {
			if errors.Is(err, repository.ErrProjectMemberNotFound) {
				return nil, ErrForbidden
			}
			return nil, err
		}
	}
	return s.projectRepository.GetByID(ctx, projectID)
}

func (s *ProjectService) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*model.Project, error) {
	if ownerID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	return s.projectRepository.ListByOwner(ctx, ownerID)
}

func (s *ProjectService) ListByStatus(ctx context.Context, status model.ProjectStatus) ([]*model.Project, error) {
	if status != model.StatusActive && status != model.StatusArchived {
		return nil, ErrInvalidInput
	}
	return s.projectRepository.ListByStatus(ctx, &status)
}

func (s *ProjectService) Update(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	name string,
	description *string,
) (*model.Project, error) {
	name = strings.TrimSpace(name)
	if projectID == uuid.Nil || actorID == uuid.Nil || name == "" {
		return nil, ErrInvalidInput
	}

	if err := s.requireProjectManagerOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}

	current, err := s.projectRepository.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if current.Status == model.StatusArchived {
		return nil, ErrProjectArchived
	}

	return s.projectRepository.Update(ctx, &model.Project{
		ID:          projectID,
		Name:        name,
		Description: description,
	})
}

func (s *ProjectService) Archive(ctx context.Context, actorID uuid.UUID, actorRole model.UserRole, projectID uuid.UUID) (*model.Project, error) {
	if projectID == uuid.Nil || actorID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectManagerOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.projectRepository.Archive(ctx, projectID)
}

func (s *ProjectService) Activate(ctx context.Context, actorID uuid.UUID, actorRole model.UserRole, projectID uuid.UUID) (*model.Project, error) {
	if projectID == uuid.Nil || actorID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectManagerOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.projectRepository.Activate(ctx, projectID)
}

func (s *ProjectService) requireProjectManagerOrAdmin(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
) error {
	if actorRole == model.RoleAdmin {
		return nil
	}
	member, err := s.memberRepository.GetByKey(ctx, projectID, actorID)
	if err != nil {
		if errors.Is(err, repository.ErrProjectMemberNotFound) {
			return ErrForbidden
		}
		return err
	}
	if member.Role != model.ProjectRoleManager {
		return ErrForbidden
	}
	return nil
}
