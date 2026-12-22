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
	ErrProjectMemberInvalid  = errors.New("membro do projeto inválido")
	ErrProjectMemberNotFound = errors.New("membro do projeto não encontrado")
)

type ProjectMemberRepository struct {
	db *pgxpool.Pool
}

func NewProjectMemberRepository(db *pgxpool.Pool) *ProjectMemberRepository {
	return &ProjectMemberRepository{db: db}
}

func (pm *ProjectMemberRepository) Add(ctx context.Context, projectMember *model.ProjectMember) (*model.ProjectMember, error) {
	if projectMember == nil || projectMember.ProjectID == uuid.Nil || projectMember.UserID == uuid.Nil {
		return nil, ErrProjectMemberInvalid
	}

	query := `INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, $3)  RETURNING project_id, user_id, role, joined_at`

	created := &model.ProjectMember{}
	err := pm.db.QueryRow(ctx, query, projectMember.ProjectID, projectMember.UserID, projectMember.Role).Scan(&created.ProjectID, &created.UserID, &created.Role, &created.JoinedAt)

	if err != nil {
		return nil, fmt.Errorf("erro ao adicionar membro ao projeto: %w", err)
	}

	return created, nil
}

func (pm *ProjectMemberRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*model.ProjectMember, error) {
	if projectID == uuid.Nil {
		return nil, ErrProjectMemberNotFound
	}

	query := `SELECT * FROM project_members WHERE project_id = $1 ORDER BY joined_at ASC`
	rows, err := pm.db.Query(ctx, query, projectID)

	if err != nil {
		return nil, fmt.Errorf("erro ao listar membros do projeto: %w", err)
	}

	defer rows.Close()

	projectMembers := make([]*model.ProjectMember, 0)
	for rows.Next() {
		projectMember := &model.ProjectMember{}

		err := rows.Scan(&projectMember.ProjectID, &projectMember.UserID, &projectMember.Role, &projectMember.JoinedAt)

		if err != nil {
			return nil, fmt.Errorf("erro ao ler membro na listagem: %w", err)
		}

		projectMembers = append(projectMembers, projectMember)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar membros: %w", err)
	}

	return projectMembers, nil
}

func (pm *ProjectMemberRepository) ListByMember(ctx context.Context, userID uuid.UUID) ([]*model.ProjectMember, error) {
	if userID == uuid.Nil {
		return nil, ErrProjectMemberNotFound
	}

	query := `SELECT * FROM project_members WHERE user_id = $1 ORDER BY joined_at ASC`
	rows, err := pm.db.Query(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("erro ao listar projetos do utilizador: %w", err)
	}

	defer rows.Close()

	projectMembers := make([]*model.ProjectMember, 0)
	for rows.Next() {
		projectMember := &model.ProjectMember{}

		err := rows.Scan(&projectMember.ProjectID, &projectMember.UserID, &projectMember.Role, &projectMember.JoinedAt)

		if err != nil {
			return nil, fmt.Errorf("erro ao ler projeto na listagem: %w", err)
		}

		projectMembers = append(projectMembers, projectMember)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("erro ao iterar projetos: %w", err)
	}

	return projectMembers, nil
}

func (pm *ProjectMemberRepository) GetByKey(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (*model.ProjectMember, error) {
	if projectID == uuid.Nil || userID == uuid.Nil {
		return nil, ErrProjectMemberInvalid
	}

	query := `SELECT * FROM project_members WHERE project_id = $1 AND user_id = $2`

	projectMember := &model.ProjectMember{}
	err := pm.db.QueryRow(ctx, query, projectID, userID).Scan(&projectMember.ProjectID, &projectMember.UserID, &projectMember.Role, &projectMember.JoinedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectMemberNotFound
		}
		return nil, fmt.Errorf("erro ao consultar projectmember: %w", err)
	}

	return projectMember, nil
}

func (pm *ProjectMemberRepository) UpdateRole(ctx context.Context, projectMember *model.ProjectMember) (*model.ProjectMember, error) {
	if projectMember == nil || projectMember.ProjectID == uuid.Nil || projectMember.UserID == uuid.Nil {
		return nil, ErrProjectMemberInvalid
	}

	query := `UPDATE project_members SET role = $1 WHERE project_id = $2 AND user_id = $3 RETURNING project_id, user_id, role, joined_at`

	updated := &model.ProjectMember{}
	err := pm.db.QueryRow(ctx, query, projectMember.Role, projectMember.ProjectID, projectMember.UserID).Scan(&updated.ProjectID, &updated.UserID, &updated.Role, &updated.JoinedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectMemberNotFound
		}
		return nil, fmt.Errorf("erro ao atualizar role: %w", err)
	}

	return updated, nil
}

func (pm *ProjectMemberRepository) Remove(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	if projectID == uuid.Nil || userID == uuid.Nil {
		return ErrProjectMemberInvalid
	}

	query := `DELETE FROM project_members WHERE project_id = $1 AND user_id = $2`

	_, err := pm.db.Exec(ctx, query, projectID, userID)
	if err != nil {
		return fmt.Errorf("erro ao remover membro: %w", err)
	}

	return nil
}
