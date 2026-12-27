package service

import (
	"context"
	"errors"

	"taskflow/internal/model"
	"taskflow/internal/repository"

	"github.com/google/uuid"
)

type ProjectMemberService struct {
	memberRepository  *repository.ProjectMemberRepository
	projectRepository *repository.ProjectRepository
	userRepository    *repository.UserRepository
}

func NewProjectMemberService(
	memberRepository *repository.ProjectMemberRepository,
	projectRepository *repository.ProjectRepository,
	userRepository *repository.UserRepository,
) *ProjectMemberService {
	return &ProjectMemberService{
		memberRepository:  memberRepository,
		projectRepository: projectRepository,
		userRepository:    userRepository,
	}
}

func (s *ProjectMemberService) Add(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	userID uuid.UUID,
	role model.ProjectRole,
) (*model.ProjectMember, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil || !validProjectRole(role) {
		return nil, ErrInvalidInput
	}
	if err := s.requireManagerOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	if _, err := s.projectRepository.GetByID(ctx, projectID); err != nil {
		return nil, err
	}
	user, err := s.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	return s.memberRepository.Add(ctx, &model.ProjectMember{
		ProjectID: projectID,
		UserID:    userID,
		Role:      role,
	})
}

func (s *ProjectMemberService) ListByProject(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
) ([]*model.ProjectMember, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil {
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
	return s.memberRepository.ListByProject(ctx, projectID)
}

func (s *ProjectMemberService) ListByMember(ctx context.Context, userID uuid.UUID) ([]*model.ProjectMember, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	return s.memberRepository.ListByMember(ctx, userID)
}

func (s *ProjectMemberService) UpdateRole(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	userID uuid.UUID,
	role model.ProjectRole,
) (*model.ProjectMember, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil || !validProjectRole(role) {
		return nil, ErrInvalidInput
	}
	if err := s.requireManagerOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.memberRepository.UpdateRole(ctx, &model.ProjectMember{
		ProjectID: projectID,
		UserID:    userID,
		Role:      role,
	})
}

func (s *ProjectMemberService) Remove(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	if actorID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return ErrInvalidInput
	}
	if err := s.requireManagerOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return err
	}
	return s.memberRepository.Remove(ctx, projectID, userID)
}

func (s *ProjectMemberService) requireManagerOrAdmin(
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
