package ports

import (
	"context"
	"time"
)

// Estados de uma requisição idempotente.
const (
	IdempotentPending = "pending" // a primeira requisição ainda está rodando
	IdempotentDone    = "done"    // terminou com sucesso; a resposta está guardada
)

// IdempotentRecord é o que o servidor guarda de uma requisição de IA com
// Idempotency-Key: o estado e, depois do sucesso, a resposta para repetir.
type IdempotentRecord struct {
	Key         string
	State       string
	StartedAt   time.Time
	Status      int
	ContentType string
	Body        []byte
}

// IdempotencyStore guarda as requisições de IA por chave, para que a mesma
// tentativa (clique duplo, conexão que caiu e o professor reenviou) não gere
// nem cobre duas vezes. As chaves expiram sozinhas em expiresAt.
type IdempotencyStore interface {
	// BeginIdempotent marca a chave como pendente. started é false quando a
	// chave já existe; rec traz então o estado dela.
	BeginIdempotent(ctx context.Context, key string, now, expiresAt time.Time) (rec *IdempotentRecord, started bool, err error)
	// TakeOverIdempotent assume uma chave pendente que parou em startedAt
	// (servidor caiu no meio). ok é false se outra requisição assumiu antes.
	TakeOverIdempotent(ctx context.Context, key string, startedAt, now time.Time) (ok bool, err error)
	// CompleteIdempotent guarda a resposta de sucesso da chave.
	CompleteIdempotent(ctx context.Context, key string, status int, contentType string, body []byte) error
	// AbortIdempotent apaga a chave pendente: a requisição falhou e a próxima
	// tentativa roda de novo.
	AbortIdempotent(ctx context.Context, key string) error
}
