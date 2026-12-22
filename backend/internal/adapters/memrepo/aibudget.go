package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.AIBudgetStore = (*Repo)(nil)

// FindAIBudget devolve a franquia da escola; ok false se nunca configurada.
func (r *Repo) FindAIBudget(_ context.Context, tenantID string) (ports.AIBudget, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.aiBudgets[tenantID]
	if !ok {
		return ports.AIBudget{TenantID: tenantID}, false, nil
	}
	return b, true, nil
}

// PutAIBudget grava a franquia da escola.
func (r *Repo) PutAIBudget(_ context.Context, b ports.AIBudget) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.aiBudgets == nil {
		r.aiBudgets = map[string]ports.AIBudget{}
	}
	r.aiBudgets[b.TenantID] = b
	return nil
}

// ListAIBudgets lista as franquias de todas as escolas.
func (r *Repo) ListAIBudgets(_ context.Context) ([]ports.AIBudget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]ports.AIBudget, 0, len(r.aiBudgets))
	for _, b := range r.aiBudgets {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TenantID < out[j].TenantID })
	return out, nil
}

// AIBudgetMonth devolve o consumo do mês; zerado se não houve.
func (r *Repo) AIBudgetMonth(_ context.Context, tenantID, month string) (ports.AIBudgetMonth, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if m, ok := r.aiBudgetMonths[tenantID+"|"+month]; ok {
		return m, nil
	}
	return ports.AIBudgetMonth{TenantID: tenantID, Month: month}, nil
}

// AddAIBudgetSpend soma custo ao mês.
func (r *Repo) AddAIBudgetSpend(_ context.Context, tenantID, month string, microUSD int64) error {
	r.incAIBudgetMonth(tenantID, month, func(m *ports.AIBudgetMonth) { m.SpentMicroUSD += microUSD })
	return nil
}

// AddAIBudgetExtra soma valor extra liberado no mês.
func (r *Repo) AddAIBudgetExtra(_ context.Context, tenantID, month string, cents int64) error {
	r.incAIBudgetMonth(tenantID, month, func(m *ports.AIBudgetMonth) { m.ExtraCents += cents })
	return nil
}

func (r *Repo) incAIBudgetMonth(tenantID, month string, f func(*ports.AIBudgetMonth)) {
	if tenantID == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.aiBudgetMonths == nil {
		r.aiBudgetMonths = map[string]ports.AIBudgetMonth{}
	}
	k := tenantID + "|" + month
	m, ok := r.aiBudgetMonths[k]
	if !ok {
		m = ports.AIBudgetMonth{TenantID: tenantID, Month: month}
	}
	f(&m)
	r.aiBudgetMonths[k] = m
}
