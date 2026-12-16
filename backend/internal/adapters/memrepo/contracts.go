package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.ContractStore = (*Repo)(nil)

func (r *Repo) currentIdx(schoolID string) int {
	for i, c := range r.contracts {
		if c.SchoolID == schoolID && c.Status == contract.StatusCurrent {
			return i
		}
	}
	return -1
}

// CurrentContract devolve a versão vigente da escola.
func (r *Repo) CurrentContract(_ context.Context, schoolID string) (*contract.Contract, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i := r.currentIdx(schoolID)
	if i < 0 {
		return nil, lessonplan.NotFound("a escola não tem contrato")
	}
	c := r.contracts[i]
	return &c, nil
}

// CurrentContracts devolve as versões vigentes.
func (r *Repo) CurrentContracts(_ context.Context) ([]contract.Contract, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []contract.Contract{}
	for _, c := range r.contracts {
		if c.Status == contract.StatusCurrent {
			out = append(out, c)
		}
	}
	return out, nil
}

// ContractVersions devolve as versões da escola, da mais nova para a mais antiga.
func (r *Repo) ContractVersions(_ context.Context, schoolID string) ([]contract.Contract, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []contract.Contract{}
	for _, c := range r.contracts {
		if c.SchoolID == schoolID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out, nil
}

// InsertContract grava a primeira versão.
func (r *Repo) InsertContract(_ context.Context, c *contract.Contract) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.currentIdx(c.SchoolID) >= 0 {
		return lessonplan.Conflict("a escola já tem contrato vigente")
	}
	r.contracts = append(r.contracts, *c)
	return nil
}

// ReplaceContract troca a versão vigente.
func (r *Repo) ReplaceContract(_ context.Context, next *contract.Contract) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.currentIdx(next.SchoolID)
	if i < 0 {
		return lessonplan.NotFound("a escola não tem contrato")
	}
	if r.contracts[i].Version != next.Version-1 {
		return contract.VersionConflict()
	}
	r.contracts[i].Status = contract.StatusReplaced
	r.contracts = append(r.contracts, *next)
	return nil
}

// EnsureCharges grava as cobranças que faltam.
func (r *Repo) EnsureCharges(_ context.Context, charges []contract.Charge) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.charges == nil {
		r.charges = map[string]contract.Charge{}
	}
	for _, ch := range charges {
		if _, ok := r.charges[ch.ID]; !ok {
			r.charges[ch.ID] = ch
		}
	}
	return nil
}

// ListCharges devolve as cobranças por escola e período.
func (r *Repo) ListCharges(_ context.Context, schoolID string) ([]contract.Charge, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []contract.Charge{}
	for _, ch := range r.charges {
		if schoolID == "" || ch.SchoolID == schoolID {
			out = append(out, ch)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SchoolID != out[j].SchoolID {
			return out[i].SchoolID < out[j].SchoolID
		}
		return out[i].Period < out[j].Period
	})
	return out, nil
}

// SetChargePaid marca ou desmarca o pagamento.
func (r *Repo) SetChargePaid(_ context.Context, schoolID, chargeID, paidOn, note, by string) (*contract.Charge, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, ok := r.charges[chargeID]
	if !ok || ch.SchoolID != schoolID {
		return nil, lessonplan.NotFound("cobrança não encontrada")
	}
	ch.PaidOn, ch.PaidNote, ch.PaidBy = paidOn, note, by
	if paidOn == "" {
		ch.PaidNote, ch.PaidBy = "", ""
	}
	r.charges[chargeID] = ch
	return &ch, nil
}
