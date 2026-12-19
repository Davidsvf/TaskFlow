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
	ErrUserNotFound = errors.New("utilizador não encontrado")
	ErrInvalidUser  = errors.New("utilizador inválido")
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) Create(ctx context.Context, user *model.User) (*model.User, error) {
	if user == nil {
		return nil, ErrInvalidUser
	}

	query := `INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id, name, email, password_hash, role, created_at, updated_at, is_active, deactivated_at`

	userCreated := &model.User{}
	err := u.db.QueryRow(ctx, query, user.Name, user.Email, user.PasswordHash, user.Role).Scan(&userCreated.ID,
		&userCreated.Name,
		&userCreated.Email,
		&userCreated.PasswordHash,
		&userCreated.Role,
		&userCreated.CreatedAt,
		&userCreated.UpdatedAt,
		&userCreated.IsActive,
		&userCreated.DeactivatedAt)

	if err != nil {
		return nil, fmt.Errorf("erro ao criar utilizador: %w", err)
	}

	return userCreated, nil
}

func (u *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if id == uuid.Nil {
		return nil, ErrUserNotFound
	}

	query := `SELECT id, name, email, password_hash, role, created_at, updated_at, is_active, deactivated_at FROM users WHERE id=$1`

	user := &model.User{}
	err := u.db.QueryRow(ctx, query, id).Scan(&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.IsActive,
		&user.DeactivatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("erro ao consultar utilizador por id: %w", err)
	}

	return user, nil
}

func (u *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, name, email, password_hash, role, created_at, updated_at, is_active, deactivated_at FROM users WHERE email=$1`

	user := &model.User{}
	err := u.db.QueryRow(ctx, query, email).Scan(&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.IsActive,
		&user.DeactivatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("erro ao consultar utilizador por email: %w", err)
	}

	return user, nil
}

func (u *UserRepository) ListAllActive(ctx context.Context) ([]*model.User, error) {
	query := `SELECT id, name, email, password_hash, role, created_at, updated_at, is_active, deactivated_at
		FROM users
		WHERE is_active = true
		ORDER BY created_at DESC`

	rows, err := u.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar utilizadores: %w", err)
	}
	defer rows.Close()

	users := make([]*model.User, 0)
	for rows.Next() {
		user := &model.User{}
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.PasswordHash,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.IsActive,
			&user.DeactivatedAt,
		); err != nil {
			return nil, fmt.Errorf("erro ao ler utilizador na listagem: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar utilizadores: %w", err)
	}

	return users, nil
}

func (u *UserRepository) Update(ctx context.Context, user *model.User) (*model.User, error) {
	if user == nil || user.ID == uuid.Nil {
		return nil, ErrInvalidUser
	}

	query := `UPDATE users SET name = $2, email = $3, role = $4, updated_at = NOW() WHERE id = $1 RETURNING id, name, email, password_hash, role, created_at, updated_at, is_active, deactivated_at`

	updated := &model.User{}
	err := u.db.QueryRow(ctx, query, user.ID, user.Name, user.Email, user.Role).Scan(&updated.ID,
		&updated.Name,
		&updated.Email,
		&updated.PasswordHash,
		&updated.Role,
		&updated.CreatedAt,
		&updated.UpdatedAt,
		&updated.IsActive,
		&updated.DeactivatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("erro ao atualizar utilizador: %w", err)
	}

	return updated, nil
}

func (u *UserRepository) Deactivate(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if id == uuid.Nil {
		return nil, ErrUserNotFound
	}

	query := `UPDATE users SET is_active = false, deactivated_at = NOW(), updated_at = NOW() WHERE id = $1 RETURNING id, name, email, password_hash, role, created_at, updated_at, is_active, deactivated_at`

	user := &model.User{}
	err := u.db.QueryRow(ctx, query, id).Scan(&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.IsActive,
		&user.DeactivatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("erro ao desativar utilizador: %w", err)
	}

	return user, nil
}
