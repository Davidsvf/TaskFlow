package model

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleManager UserRole = "manager"
	RoleMember  UserRole = "member"
)

type User struct {
	ID            uuid.UUID
	Name          string
	Email         string
	PasswordHash  string
	Role          UserRole
	CreatedAt     time.Time
	UpdatedAt     time.Time
	IsActive      bool
	DeactivatedAt *time.Time
}
