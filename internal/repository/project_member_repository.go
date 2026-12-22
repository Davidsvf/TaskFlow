package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProjectMemberInvalid  = errors.New("membro do projeto não encontrado")
	ErrProjectMemberNotFound = errors.New("membro não encontrado")
)

type ProjectMemberRepository struct {
	db *pgxpool.Pool
}

func NewProjectMemberRepository(db *pgxpool.Pool) *ProjectMemberRepository{
	return &ProjectMemberRepository{db: db}
}
)