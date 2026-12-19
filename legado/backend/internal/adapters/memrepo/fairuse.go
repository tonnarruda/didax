package memrepo

import (
	"context"
	"time"
)

// FairUseThreshold devolve o limite do alerta; 0 se nunca configurado.
func (r *Repo) FairUseThreshold(_ context.Context) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.fairUseMicroUSD, nil
}

// SetFairUseThreshold grava o limite do alerta.
func (r *Repo) SetFairUseThreshold(_ context.Context, microUSD int64, _ time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fairUseMicroUSD = microUSD
	return nil
}
