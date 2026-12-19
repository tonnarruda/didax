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

// ClientErrorStore guarda a contagem das respostas 4xx (F0-07). É opcional:
// o gravador e a tela só usam se o repositório implementar.
type ClientErrorStore interface {
	// AddClientErrors soma os baldes aos já gravados.
	AddClientErrors(ctx context.Context, buckets []ops.ClientErrorBucket) error
	// ClientErrorGroups soma os baldes desde since por rota, status e código,
	// do mais frequente; total é a soma de todos, não só dos devolvidos.
	ClientErrorGroups(ctx context.Context, since time.Time, limit int) (groups []ops.ClientErrorGroup, total int, err error)
}
