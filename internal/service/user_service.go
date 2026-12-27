package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"taskflow/internal/model"
	"taskflow/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) Register(ctx context.Context, name, email, password string) (*model.User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || email == "" || len(password) < 8 {
		return nil, ErrInvalidInput
	}

	_, err := s.userRepository.GetByEmail(ctx, email)
	if err == nil {
		return nil, ErrEmailAlreadyInUse
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar hash da password: %w", err)
	}

	created, err := s.userRepository.Create(ctx, &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         model.RoleMember,
	})
	if err != nil {
		return nil, err
	}

	created.PasswordHash = ""
	return created, nil
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidInput
	}
	user, err := s.userRepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

func (s *UserService) ListAllActive(ctx context.Context, actorRole model.UserRole) ([]*model.User, error) {
	if actorRole != model.RoleAdmin && actorRole != model.RoleManager {
		return nil, ErrForbidden
	}
	users, err := s.userRepository.ListAllActive(ctx)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		u.PasswordHash = ""
	}
	return users, nil
}

func (s *UserService) Update(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	user *model.User,
) (*model.User, error) {
	if user == nil || user.ID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if actorID != user.ID && actorRole != model.RoleAdmin {
		return nil, ErrForbidden
	}

	current, err := s.userRepository.GetByID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(user.Name)
	email := strings.ToLower(strings.TrimSpace(user.Email))
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}

	role := current.Role
	if actorRole == model.RoleAdmin && validUserRole(user.Role) {
		role = user.Role
	}

	updated, err := s.userRepository.Update(ctx, &model.User{
		ID:    user.ID,
		Name:  name,
		Email: email,
		Role:  role,
	})
	if err != nil {
		return nil, err
	}
	updated.PasswordHash = ""
	return updated, nil
}

func (s *UserService) Deactivate(ctx context.Context, actorRole model.UserRole, id uuid.UUID) (*model.User, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if actorRole != model.RoleAdmin {
		return nil, ErrForbidden
	}
	user, err := s.userRepository.Deactivate(ctx, id)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}
