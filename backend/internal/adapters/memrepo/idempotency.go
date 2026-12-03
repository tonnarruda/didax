package memrepo

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

type idemEntry struct {
	rec       ports.IdempotentRecord
	expiresAt time.Time
}

// BeginIdempotent marca a chave como pendente, se ainda não existe.
func (r *Repo) BeginIdempotent(_ context.Context, key string, now, expiresAt time.Time) (*ports.IdempotentRecord, bool, error) {
	r.idemMu.Lock()
	defer r.idemMu.Unlock()
	if r.idem == nil {
		r.idem = map[string]*idemEntry{}
	}
	if e, ok := r.idem[key]; ok && now.Before(e.expiresAt) {
		rec := e.rec
		rec.Body = append([]byte(nil), e.rec.Body...)
		return &rec, false, nil
	}
	r.idem[key] = &idemEntry{rec: ports.IdempotentRecord{Key: key, State: ports.IdempotentPending, StartedAt: now}, expiresAt: expiresAt}
	return nil, true, nil
}

// TakeOverIdempotent assume a chave pendente parada desde startedAt.
func (r *Repo) TakeOverIdempotent(_ context.Context, key string, startedAt, now time.Time) (bool, error) {
	r.idemMu.Lock()
	defer r.idemMu.Unlock()
	e, ok := r.idem[key]
	if !ok || e.rec.State != ports.IdempotentPending || !e.rec.StartedAt.Equal(startedAt) {
		return false, nil
	}
	e.rec.StartedAt = now
	return true, nil
}

// CompleteIdempotent guarda a resposta de sucesso.
func (r *Repo) CompleteIdempotent(_ context.Context, key string, status int, contentType string, body []byte) error {
	r.idemMu.Lock()
	defer r.idemMu.Unlock()
	if e, ok := r.idem[key]; ok {
		e.rec.State, e.rec.Status, e.rec.ContentType = ports.IdempotentDone, status, contentType
		e.rec.Body = append([]byte(nil), body...)
	}
	return nil
}

// AbortIdempotent apaga a chave pendente.
func (r *Repo) AbortIdempotent(_ context.Context, key string) error {
	r.idemMu.Lock()
	defer r.idemMu.Unlock()
	if e, ok := r.idem[key]; ok && e.rec.State == ports.IdempotentPending {
		delete(r.idem, key)
	}
	return nil
}
