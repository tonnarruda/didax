package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/fx"
)

// AppendFXRate inclui uma cotação.
func (r *Repo) AppendFXRate(_ context.Context, x fx.Rate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fxRates = append(r.fxRates, x)
	return nil
}

// ListFXRates devolve as cotações (a ordem de vigência fica com fx.NewSchedule).
func (r *Repo) ListFXRates(_ context.Context) ([]fx.Rate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]fx.Rate(nil), r.fxRates...), nil
}
