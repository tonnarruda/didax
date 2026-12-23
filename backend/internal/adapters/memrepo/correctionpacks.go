package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.CorrectionPackStore = (*Repo)(nil)
var _ ports.AnthropicTopups = (*Repo)(nil)

func packUseKey(tenantID, key string) string { return tenantID + "|" + key }

// InsertCorrectionPack grava um pacote.
func (r *Repo) InsertCorrectionPack(_ context.Context, p correctionpack.Pack) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.packs[p.ID]; ok {
		return lessonplan.Conflict("pacote já existe")
	}
	r.packs[p.ID] = p
	return nil
}

// ListCorrectionPacks devolve os pacotes da escola.
func (r *Repo) ListCorrectionPacks(_ context.Context, tenantID string) ([]correctionpack.Pack, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []correctionpack.Pack{}
	for _, p := range r.packs {
		if p.TenantID == tenantID {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// ConsumeCorrectionPack soma 1 ao uso se o pacote vale e tem saldo.
func (r *Repo) ConsumeCorrectionPack(_ context.Context, tenantID, packID string, now time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.packs[packID]
	if !ok || p.TenantID != tenantID || !p.Usable(now) {
		return false, nil
	}
	p.Used++
	r.packs[packID] = p
	return true, nil
}

// ReturnCorrectionPack devolve 1 ao pacote.
func (r *Repo) ReturnCorrectionPack(_ context.Context, tenantID, packID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.packs[packID]
	if !ok || p.TenantID != tenantID {
		return lessonplan.NotFound("pacote não encontrado")
	}
	if p.Used > 0 {
		p.Used--
	}
	r.packs[packID] = p
	return nil
}

// InsertCorrectionUse grava o consumo.
func (r *Repo) InsertCorrectionUse(_ context.Context, u correctionpack.Use) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := packUseKey(u.TenantID, u.Key)
	if _, ok := r.packUses[k]; ok {
		return ports.ErrCorrectionUseExists
	}
	r.packUses[k] = u
	return nil
}

// FindCorrectionUse lê o consumo da chave.
func (r *Repo) FindCorrectionUse(_ context.Context, tenantID, key string) (*correctionpack.Use, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.packUses[packUseKey(tenantID, key)]
	if !ok {
		return nil, lessonplan.NotFound("consumo não encontrado")
	}
	return &u, nil
}

// MarkCorrectionUseRefunded marca a devolução, uma vez.
func (r *Repo) MarkCorrectionUseRefunded(_ context.Context, tenantID, key string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := packUseKey(tenantID, key)
	u, ok := r.packUses[k]
	if !ok || u.Refunded {
		return false, nil
	}
	u.Refunded = true
	r.packUses[k] = u
	return true, nil
}

// CountCorrectionUses conta os consumos não devolvidos no intervalo.
func (r *Repo) CountCorrectionUses(_ context.Context, tenantID string, from, to time.Time) (map[string]int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := map[string]int{}
	for _, u := range r.packUses {
		if u.Refunded || (tenantID != "" && u.TenantID != tenantID) || u.At.Before(from) || !u.At.Before(to) {
			continue
		}
		out[u.TenantID]++
	}
	return out, nil
}

// InsertAnthropicTopup grava um aporte.
func (r *Repo) InsertAnthropicTopup(_ context.Context, t ports.AnthropicTopup) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.topups = append(r.topups, t)
	return nil
}

// ListAnthropicTopups devolve os aportes, o mais antigo primeiro.
func (r *Repo) ListAnthropicTopups(_ context.Context) ([]ports.AnthropicTopup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := append([]ports.AnthropicTopup(nil), r.topups...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// CutContractPacks faz os pacotes do contrato vencerem em at.
func (r *Repo) CutContractPacks(_ context.Context, tenantID, contractID string, at time.Time) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for id, p := range r.packs {
		if p.TenantID == tenantID && p.ContractID == contractID && p.ExpiresAt.After(at) {
			p.ExpiresAt = at
			r.packs[id] = p
			n++
		}
	}
	return n, nil
}
