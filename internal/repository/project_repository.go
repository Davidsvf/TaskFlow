package repository

import (
	"context"
	"errors"
	"fmt"
	"taskflow/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProjectNotFound = errors.New("projeto não encontrado")
	ErrProjectInvalid  = errors.New("projeto inválido")
)

type ProjectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (p *ProjectRepository) Create(ctx context.Context, project *model.Project) (*model.Project, error) {
	if project == nil || project.CreatedBy == uuid.Nil {
		return nil, ErrProjectInvalid
	}

	query := `INSERT INTO projects (created_by, name, description, status) VALUES ($1, $2, $3, $4) RETURNING id, name, description, created_by, status, created_at, updated_at, archived_at`

	created := &model.Project{}
	err := p.db.QueryRow(ctx, query, project.CreatedBy, project.Name, project.Description, project.Status).Scan(&created.ID, &created.Name, &created.Description, &created.CreatedBy, &created.Status, &created.CreatedAt, &created.UpdatedAt, &created.ArchivedAt)

	if err != nil {
		return nil, fmt.Errorf("erro ao criar projeto: %w", err)
	}

	return created, nil
}

func (p *ProjectRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Project, error) {

	if id == uuid.Nil {
		return nil, ErrProjectInvalid
	}

	query := `SELECT id, name, description, created_by, status, created_at, updated_at, archived_at FROM projects WHERE id = $1`

	project := &model.Project{}
	err := p.db.QueryRow(ctx, query, id).Scan(&project.ID, &project.Name, &project.Description, &project.CreatedBy, &project.Status, &project.CreatedAt, &project.UpdatedAt, &project.ArchivedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("erro ao consultar projeto por id: %w", err)
	}

	return project, nil
}

func (p *ProjectRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*model.Project, error) {
	if ownerID == uuid.Nil {
		return nil, ErrProjectInvalid
	}

	query := `SELECT id, name, description, created_by, status, created_at, updated_at, archived_at FROM projects WHERE created_by = $1 ORDER BY created_at DESC`
	rows, err := p.db.Query(ctx, query, ownerID)

	if err != nil {
		return nil, fmt.Errorf("erro ao listar projetos: %w", err)
	}
	defer rows.Close()

	projects := make([]*model.Project, 0)
	for rows.Next() {
		project := &model.Project{}

		err := rows.Scan(&project.ID, &project.Name, &project.Description, &project.CreatedBy, &project.Status, &project.CreatedAt, &project.UpdatedAt, &project.ArchivedAt)

		if err != nil {
			return nil, fmt.Errorf("erro ao ler projeto na listagem: %w", err)
		}

		projects = append(projects, project)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar projetos: %w", err)
	}

	return projects, nil
}

func (p *ProjectRepository) ListByStatus(ctx context.Context, status *model.ProjectStatus) ([]*model.Project, error) {
	if status == nil {
		return nil, ErrProjectInvalid
	}

	query := `SELECT id, name, description, created_by, status, created_at, updated_at, archived_at FROM projects WHERE status = $1 ORDER BY created_at DESC`
	rows, err := p.db.Query(ctx, query, status)

	if err != nil {
		return nil, fmt.Errorf("erro ao listar projetos: %w", err)
	}
	defer rows.Close()

	projects := make([]*model.Project, 0)
	for rows.Next() {
		project := &model.Project{}

		err := rows.Scan(&project.ID, &project.Name, &project.Description, &project.CreatedBy, &project.Status, &project.CreatedAt, &project.UpdatedAt, &project.ArchivedAt)

		if err != nil {
			return nil, fmt.Errorf("erro ao ler projeto na listagem: %w", err)
		}

		projects = append(projects, project)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar projetos: %w", err)
	}

	return projects, nil
}

func (p *ProjectRepository) Update(ctx context.Context, project *model.Project) (*model.Project, error) {
	if project == nil || project.ID == uuid.Nil {
		return nil, ErrProjectInvalid
	}

	query := `UPDATE projects SET name = $2, description = $3, updated_at = NOW() WHERE id = $1 RETURNING id, name, description, created_by, status, created_at, updated_at, archived_at`

	updated := &model.Project{}
	err := p.db.QueryRow(ctx, query, project.ID, project.Name, project.Description).Scan(&updated.ID, &updated.Name, &updated.Description, &updated.CreatedBy, &updated.Status, &updated.CreatedAt, &updated.UpdatedAt, &updated.ArchivedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("erro ao atualizar projeto: %w", err)
	}

	return updated, nil
}

func (p *ProjectRepository) Archive(ctx context.Context, projectID uuid.UUID) (*model.Project, error) {
	if projectID == uuid.Nil {
		return nil, ErrProjectInvalid
	}

	query := `UPDATE projects SET status = 'archived', updated_at = NOW(), archived_at = NOW() WHERE id = $1 RETURNING id, name, description, created_by, status, created_at, updated_at, archived_at`

	archived := &model.Project{}
	err := p.db.QueryRow(ctx, query, projectID).Scan(&archived.ID, &archived.Name, &archived.Description, &archived.CreatedBy, &archived.Status, &archived.CreatedAt, &archived.UpdatedAt, &archived.ArchivedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("erro ao arquivar projeto: %w", err)
	}

	return archived, nil
}

func (p *ProjectRepository) Activate(ctx context.Context, projectID uuid.UUID) (*model.Project, error) {
	if projectID == uuid.Nil {
		return nil, ErrProjectInvalid
	}

	query := `UPDATE projects SET status = 'active', updated_at = NOW(), archived_at = NULL WHERE id = $1 RETURNING id, name, description, created_by, status, created_at, updated_at, archived_at`

	activated := &model.Project{}
	err := p.db.QueryRow(ctx, query, projectID).Scan(&activated.ID, &activated.Name, &activated.Description, &activated.CreatedBy, &activated.Status, &activated.CreatedAt, &activated.UpdatedAt, &activated.ArchivedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("erro ao ativar projeto: %w", err)
	}

	return activated, nil
}
