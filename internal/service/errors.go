package service

import (
	"errors"
	"taskflow/internal/model"
)

var (
	ErrInvalidCredentials  = errors.New("credenciais inválidas")
	ErrInvalidRefreshToken = errors.New("Token inválido ou expirado")
	ErrUserInactive        = errors.New("utilizador inativo")
	ErrEmailAlreadyInUse   = errors.New("email já registado")
	ErrInvalidInput        = errors.New("dados inválidos")
	ErrForbidden           = errors.New("sem premissão para esta operação")
	ErrProjectArchived     = errors.New("projeto arquivado")
	ErrAssigneeNotMember   = errors.New("utilizador atribuido não é membro do projeto")
)

func validUserRole(role model.UserRole) bool {
	switch role {
	case model.RoleAdmin, model.RoleManager, model.RoleMember:
		return true
	default:
		return false
	}
}

func validProjectRole(role model.ProjectRole) bool {
	switch role {
	case model.ProjectRoleManager, model.ProjectRoleMember:
		return true
	default:
		return false
	}
}
