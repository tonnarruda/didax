package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// HandoffRepository persiste a semente plano → prova/material por tenant+usuário+módulo.
type HandoffRepository interface {
	UpsertHandoff(ctx context.Context, tenantID, ownerID, module string, handoff lessonplan.Handoff) error
	FindHandoff(ctx context.Context, tenantID, ownerID, module string) (*lessonplan.Handoff, error)
}
