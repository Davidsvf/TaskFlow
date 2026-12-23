package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"taskflow/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTaskNotFound = errors.New("tarefa não encontrada")
	ErrTaskInvalid  = errors.New("tarefa inválida")
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (t *TaskRepository) Create(ctx context.Context, task *model.Task) (*model.Task, error) {
	if task == nil || task.ProjectID == uuid.Nil || strings.TrimSpace(task.Title) == "" {
		return nil, ErrTaskInvalid
	}

	query := `INSERT INTO tasks (project_id, assigned_to, title, description, status, priority, due_date) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at`

	created := &model.Task{}
	err := t.db.QueryRow(
		ctx,
		query,
		task.ProjectID,
		task.AssignedTo,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
	).Scan(
		&created.ID,
		&created.ProjectID,
		&created.AssignedTo,
		&created.Title,
		&created.Description,
		&created.Status,
		&created.Priority,
		&created.DueDate,
		&created.CreatedAt,
		&created.UpdatedAt,
		&created.DeletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tarefa: %w", err)
	}

	return created, nil
}

func (t *TaskRepository) GetByID(ctx context.Context, taskID uuid.UUID) (*model.Task, error) {
	if taskID == uuid.Nil {
		return nil, ErrTaskInvalid
	}

	query := `SELECT id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at FROM tasks WHERE id = $1 AND deleted_at IS NULL`

	task := &model.Task{}
	err := t.db.QueryRow(ctx, query, taskID).Scan(
		&task.ID,
		&task.ProjectID,
		&task.AssignedTo,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&task.DueDate,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("erro ao consultar tarefa: %w", err)
	}

	return task, nil
}

func (t *TaskRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*model.Task, error) {
	if projectID == uuid.Nil {
		return nil, ErrTaskInvalid
	}

	query := `SELECT id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at FROM tasks WHERE project_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`

	rows, err := t.db.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar lista de tarefas do projeto: %w", err)
	}
	defer rows.Close()

	tasks := make([]*model.Task, 0)
	for rows.Next() {
		task := &model.Task{}
		err := rows.Scan(
			&task.ID,
			&task.ProjectID,
			&task.AssignedTo,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler tarefa na listagem: %w", err)
		}
		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas: %w", err)
	}

	return tasks, nil
}

func (t *TaskRepository) ListByAssignee(ctx context.Context, userID uuid.UUID) ([]*model.Task, error) {
	if userID == uuid.Nil {
		return nil, ErrTaskInvalid
	}

	query := `SELECT id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at FROM tasks WHERE assigned_to = $1 AND deleted_at IS NULL ORDER BY created_at DESC`

	rows, err := t.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar lista de tarefas do utilizador: %w", err)
	}
	defer rows.Close()

	tasks := make([]*model.Task, 0)
	for rows.Next() {
		task := &model.Task{}
		err := rows.Scan(
			&task.ID,
			&task.ProjectID,
			&task.AssignedTo,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler tarefa na listagem: %w", err)
		}
		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas: %w", err)
	}

	return tasks, nil
}

func (t *TaskRepository) ListByProjectAndAssignee(ctx context.Context, projectID, userID uuid.UUID) ([]*model.Task, error) {
	if projectID == uuid.Nil || userID == uuid.Nil {
		return nil, ErrTaskInvalid
	}

	query := `SELECT id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at FROM tasks WHERE project_id = $1 AND assigned_to = $2 AND deleted_at IS NULL ORDER BY created_at DESC`

	rows, err := t.db.Query(ctx, query, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar lista de tarefas do membro no projeto: %w", err)
	}
	defer rows.Close()

	tasks := make([]*model.Task, 0)
	for rows.Next() {
		task := &model.Task{}
		err := rows.Scan(
			&task.ID,
			&task.ProjectID,
			&task.AssignedTo,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler tarefa na listagem: %w", err)
		}
		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas: %w", err)
	}

	return tasks, nil
}

func (t *TaskRepository) ListByProjectAndStatus(ctx context.Context, projectID uuid.UUID, status model.TaskStatus) ([]*model.Task, error) {
	if projectID == uuid.Nil || status == "" {
		return nil, ErrTaskInvalid
	}

	query := `SELECT id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at FROM tasks WHERE project_id = $1 AND status = $2 AND deleted_at IS NULL ORDER BY created_at DESC`

	rows, err := t.db.Query(ctx, query, projectID, status)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar lista de tarefas por estado: %w", err)
	}
	defer rows.Close()

	tasks := make([]*model.Task, 0)
	for rows.Next() {
		task := &model.Task{}
		err := rows.Scan(
			&task.ID,
			&task.ProjectID,
			&task.AssignedTo,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler tarefa na listagem: %w", err)
		}
		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas: %w", err)
	}

	return tasks, nil
}

func (t *TaskRepository) ListByProjectAndPriority(ctx context.Context, projectID uuid.UUID, priority model.TaskPriority) ([]*model.Task, error) {
	if projectID == uuid.Nil || priority == "" {
		return nil, ErrTaskInvalid
	}

	query := `SELECT id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at FROM tasks WHERE project_id = $1 AND priority = $2 AND deleted_at IS NULL ORDER BY created_at DESC`

	rows, err := t.db.Query(ctx, query, projectID, priority)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar lista de tarefas por prioridade: %w", err)
	}
	defer rows.Close()

	tasks := make([]*model.Task, 0)
	for rows.Next() {
		task := &model.Task{}
		err := rows.Scan(
			&task.ID,
			&task.ProjectID,
			&task.AssignedTo,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler tarefa na listagem: %w", err)
		}
		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas: %w", err)
	}

	return tasks, nil
}

func (t *TaskRepository) Update(ctx context.Context, task *model.Task) (*model.Task, error) {
	if task == nil || task.ID == uuid.Nil || task.ProjectID == uuid.Nil || strings.TrimSpace(task.Title) == "" {
		return nil, ErrTaskInvalid
	}

	query := `UPDATE tasks SET assigned_to = $2, title = $3, description = $4, status = $5, priority = $6, due_date = $7, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL RETURNING id, project_id, assigned_to, title, description, status, priority, due_date, created_at, updated_at, deleted_at`

	updated := &model.Task{}
	err := t.db.QueryRow(
		ctx,
		query,
		task.ID,
		task.AssignedTo,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
	).Scan(
		&updated.ID,
		&updated.ProjectID,
		&updated.AssignedTo,
		&updated.Title,
		&updated.Description,
		&updated.Status,
		&updated.Priority,
		&updated.DueDate,
		&updated.CreatedAt,
		&updated.UpdatedAt,
		&updated.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("erro ao atualizar tarefa: %w", err)
	}

	return updated, nil
}

func (t *TaskRepository) Delete(ctx context.Context, taskID uuid.UUID) error {
	if taskID == uuid.Nil {
		return ErrTaskInvalid
	}

	query := `UPDATE tasks SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`

	tag, err := t.db.Exec(ctx, query, taskID)
	if err != nil {
		return fmt.Errorf("erro ao remover tarefa: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}

	return nil
}
