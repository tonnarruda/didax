package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/ops"
)

// OpsStore guarda os eventos de erro da API para o backoffice (F0-07).
type OpsStore interface {
	InsertErrorEvents(ctx context.Context, events []ops.ErrorEvent) error
	// ErrorGroups agrupa os eventos desde since pela causa, do mais recente
	// para o mais antigo.
	ErrorGroups(ctx context.Context, since time.Time, limit int) ([]ops.ErrorGroup, error)
	// ErrorEvents lista os eventos de uma causa, do mais recente.
	ErrorEvents(ctx context.Context, fingerprint string, since time.Time, limit int) ([]ops.ErrorEvent, error)
}
