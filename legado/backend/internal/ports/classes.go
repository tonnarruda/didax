package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

// ClassRepository persiste turmas e alunos.
type ClassRepository interface {
	InsertClass(ctx context.Context, c *classroom.Class) error
	UpdateClass(ctx context.Context, c *classroom.Class) error
	FindClassByID(ctx context.Context, tenantID, id string) (*classroom.Class, error)
	ListClasses(ctx context.Context, tenantID, ownerID string) ([]*classroom.Class, error)
	DeleteClass(ctx context.Context, tenantID, id string) error
}
