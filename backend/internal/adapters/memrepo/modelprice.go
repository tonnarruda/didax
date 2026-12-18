package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
)

// AppendModelPrices inclui preços.
func (r *Repo) AppendModelPrices(_ context.Context, ps []modelprice.Price) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.modelPrices = append(r.modelPrices, ps...)
	return nil
}

// ListModelPrices devolve todos os preços.
func (r *Repo) ListModelPrices(_ context.Context) ([]modelprice.Price, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]modelprice.Price(nil), r.modelPrices...), nil
}
