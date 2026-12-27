package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"taskflow/internal/model"
	"taskflow/internal/repository"

	"github.com/google/uuid"
)

type TaskService struct {
	taskRepository    *repository.TaskRepository
	memberRepository  *repository.ProjectMemberRepository
	projectRepository *repository.ProjectRepository
}

func NewTaskService(
	taskRepository *repository.TaskRepository,
	memberRepository *repository.ProjectMemberRepository,
	projectRepository *repository.ProjectRepository,
) *TaskService {
	return &TaskService{
		taskRepository:    taskRepository,
		memberRepository:  memberRepository,
		projectRepository: projectRepository,
	}
}

func (s *TaskService) Create(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	task *model.Task,
) (*model.Task, error) {
	if actorID == uuid.Nil || task == nil || task.ProjectID == uuid.Nil || strings.TrimSpace(task.Title) == "" {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, task.ProjectID); err != nil {
		return nil, err
	}

	project, err := s.projectRepository.GetByID(ctx, task.ProjectID)
	if err != nil {
		return nil, err
	}
	if project.Status == model.StatusArchived {
		return nil, ErrProjectArchived
	}

	if err := s.validateAssignee(ctx, task.ProjectID, task.AssignedTo); err != nil {
		return nil, err
	}

	status := task.Status
	if status == "" {
		status = model.StatusToDo
	}
	priority := task.Priority
	if priority == "" {
		priority = model.PriorityMedium
	}

	return s.taskRepository.Create(ctx, &model.Task{
		ProjectID:   task.ProjectID,
		AssignedTo:  task.AssignedTo,
		Title:       strings.TrimSpace(task.Title),
		Description: task.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     task.DueDate,
	})
}

func (s *TaskService) GetByID(ctx context.Context, actorID uuid.UUID, actorRole model.UserRole, taskID uuid.UUID) (*model.Task, error) {
	if actorID == uuid.Nil || taskID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	task, err := s.taskRepository.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, task.ProjectID); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) ListByProject(ctx context.Context, actorID uuid.UUID, actorRole model.UserRole, projectID uuid.UUID) ([]*model.Task, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.taskRepository.ListByProject(ctx, projectID)
}

func (s *TaskService) ListByAssignee(ctx context.Context, userID uuid.UUID) ([]*model.Task, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	return s.taskRepository.ListByAssignee(ctx, userID)
}

func (s *TaskService) ListByProjectAndAssignee(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	userID uuid.UUID,
) ([]*model.Task, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.taskRepository.ListByProjectAndAssignee(ctx, projectID, userID)
}

func (s *TaskService) ListByProjectAndStatus(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	status model.TaskStatus,
) ([]*model.Task, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil || status == "" {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.taskRepository.ListByProjectAndStatus(ctx, projectID, status)
}

func (s *TaskService) ListByProjectAndPriority(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
	priority model.TaskPriority,
) ([]*model.Task, error) {
	if actorID == uuid.Nil || projectID == uuid.Nil || priority == "" {
		return nil, ErrInvalidInput
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, projectID); err != nil {
		return nil, err
	}
	return s.taskRepository.ListByProjectAndPriority(ctx, projectID, priority)
}

func (s *TaskService) Update(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	taskID uuid.UUID,
	assignedTo *uuid.UUID,
	title string,
	description *string,
	status model.TaskStatus,
	priority model.TaskPriority,
	dueDate *time.Time,
) (*model.Task, error) {
	title = strings.TrimSpace(title)
	if actorID == uuid.Nil || taskID == uuid.Nil || title == "" {
		return nil, ErrInvalidInput
	}

	current, err := s.taskRepository.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, current.ProjectID); err != nil {
		return nil, err
	}
	if err := s.validateAssignee(ctx, current.ProjectID, assignedTo); err != nil {
		return nil, err
	}

	if status == "" {
		status = current.Status
	}
	if priority == "" {
		priority = current.Priority
	}

	return s.taskRepository.Update(ctx, &model.Task{
		ID:          current.ID,
		ProjectID:   current.ProjectID,
		AssignedTo:  assignedTo,
		Title:       title,
		Description: description,
		Status:      status,
		Priority:    priority,
		DueDate:     dueDate,
	})
}

func (s *TaskService) Delete(ctx context.Context, actorID uuid.UUID, actorRole model.UserRole, taskID uuid.UUID) error {
	if actorID == uuid.Nil || taskID == uuid.Nil {
		return ErrInvalidInput
	}
	current, err := s.taskRepository.GetByID(ctx, taskID)
	if err != nil {
		return err
	}
	if err := s.requireProjectMemberOrAdmin(ctx, actorID, actorRole, current.ProjectID); err != nil {
		return err
	}
	return s.taskRepository.Delete(ctx, taskID)
}

func (s *TaskService) requireProjectMemberOrAdmin(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole model.UserRole,
	projectID uuid.UUID,
) error {
	if actorRole == model.RoleAdmin {
		return nil
	}
	if _, err := s.memberRepository.GetByKey(ctx, projectID, actorID); err != nil {
		if errors.Is(err, repository.ErrProjectMemberNotFound) {
			return ErrForbidden
		}
		return err
	}
	return nil
}

func (s *TaskService) validateAssignee(ctx context.Context, projectID uuid.UUID, assignedTo *uuid.UUID) error {
	if assignedTo == nil {
		return nil
	}
	if *assignedTo == uuid.Nil {
		return ErrInvalidInput
	}
	if _, err := s.memberRepository.GetByKey(ctx, projectID, *assignedTo); err != nil {
		if errors.Is(err, repository.ErrProjectMemberNotFound) {
			return ErrAssigneeNotMember
		}
		return err
	}
	return nil
}
