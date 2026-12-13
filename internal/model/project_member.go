package model

import (
	"time"

	"github.com/google/uuid"
)

type ProjectMember struct {
	ProjectID uuid.UUID
	UserID    uuid.UUID
	JoinedAt  time.Time
}
