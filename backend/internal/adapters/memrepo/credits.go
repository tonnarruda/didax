package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.CreditStore = (*Repo)(nil)
var _ ports.TeacherDirectory = (*Repo)(nil)
var _ ports.AnthropicTopups = (*Repo)(nil)

func creditPeriodKey(tenantID, period string) string { return tenantID + "|" + period }

func clonePeriod(p *credits.PeriodState) credits.PeriodState {
	cp := *p
	cp.Teachers = append([]string(nil), p.Teachers...)
	return cp
}

// SyncCreditPeriod cria o período e une os professores do mês (SPEC-018 CR-04).
func (r *Repo) SyncCreditPeriod(_ context.Context, tenantID, period string, perTeacher int, teacherIDs []string, at time.Time) (credits.PeriodState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := creditPeriodKey(tenantID, period)
	p, ok := r.creditPeriods[k]
	if !ok {
		p = &credits.PeriodState{TenantID: tenantID, Period: period, PerTeacher: perTeacher, CreatedAt: at}
		r.creditPeriods[k] = p
	}
	seen := make(map[string]bool, len(p.Teachers))
	for _, id := range p.Teachers {
		seen[id] = true
	}
	for _, id := range teacherIDs {
		if !seen[id] {
			seen[id] = true
			p.Teachers = append(p.Teachers, id)
		}
	}
	sort.Strings(p.Teachers)
	p.Allowance = p.PerTeacher * len(p.Teachers)
	return clonePeriod(p), nil
}

// DebitAllowance debita a franquia se ainda houver algum saldo (D6).
func (r *Repo) DebitAllowance(_ context.Context, tenantID, period string, amount int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.creditPeriods[creditPeriodKey(tenantID, period)]
	if !ok || p.Used >= p.Allowance {
		return false, nil
	}
	p.Used += amount
	return true, nil
}

// CreditAllowance devolve créditos à franquia.
func (r *Repo) CreditAllowance(_ context.Context, tenantID, period string, amount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.creditPeriods[creditPeriodKey(tenantID, period)]
	if !ok {
		return lessonplan.NotFound("período de créditos não encontrado")
	}
	p.Used -= amount
	return nil
}

// InsertCreditGrant grava um pacote.
func (r *Repo) InsertCreditGrant(_ context.Context, g credits.Grant) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.creditGrants[g.ID]; ok {
		return lessonplan.Conflict("pacote já existe")
	}
	r.creditGrants[g.ID] = g
	return nil
}

// ListCreditGrants devolve os pacotes da escola por vencimento.
func (r *Repo) ListCreditGrants(_ context.Context, tenantID string) ([]credits.Grant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]credits.Grant, 0)
	for _, g := range r.creditGrants {
		if g.TenantID == tenantID {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].ExpiresAt.Equal(out[j].ExpiresAt) {
			return out[i].ExpiresAt.Before(out[j].ExpiresAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// DebitGrant debita o pacote se ele cobre a ação inteira e ainda vale.
func (r *Repo) DebitGrant(_ context.Context, grantID string, amount int, now time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.creditGrants[grantID]
	if !ok || g.Remaining < amount || !now.Before(g.ExpiresAt) {
		return false, nil
	}
	g.Remaining -= amount
	r.creditGrants[grantID] = g
	return true, nil
}

// CreditGrant devolve créditos ao pacote.
func (r *Repo) CreditGrant(_ context.Context, grantID string, amount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.creditGrants[grantID]
	if !ok {
		return lessonplan.NotFound("pacote não encontrado")
	}
	g.Remaining += amount
	r.creditGrants[grantID] = g
	return nil
}

// AdjustCreditGrant tira créditos do pacote, sem deixá-lo negativo.
func (r *Repo) AdjustCreditGrant(_ context.Context, grantID string, amount int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.creditGrants[grantID]
	if !ok || g.Remaining < amount {
		return false, nil
	}
	g.Remaining -= amount
	r.creditGrants[grantID] = g
	return true, nil
}

// InsertCreditEntry grava uma linha do extrato, recusando ID repetido.
func (r *Repo) InsertCreditEntry(_ context.Context, e credits.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.creditEntries[e.ID]; ok {
		return ports.ErrCreditEntryExists
	}
	r.creditEntries[e.ID] = e
	r.creditOrder = append(r.creditOrder, e.ID)
	return nil
}

// FindCreditEntry busca uma linha do extrato.
func (r *Repo) FindCreditEntry(_ context.Context, id string) (*credits.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.creditEntries[id]
	if !ok {
		return nil, lessonplan.NotFound("linha do extrato não encontrada")
	}
	return &e, nil
}

// ListCreditEntries devolve o extrato da escola, mais recente primeiro.
func (r *Repo) ListCreditEntries(_ context.Context, tenantID string, limit int) ([]credits.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]credits.Entry, 0)
	for i := len(r.creditOrder) - 1; i >= 0; i-- {
		e := r.creditEntries[r.creditOrder[i]]
		if e.TenantID != tenantID {
			continue
		}
		out = append(out, e)
		if limit > 0 && len(out) == limit {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

// ListCreditEntriesInPeriod devolve as linhas da escola num período, na ordem de gravação.
func (r *Repo) ListCreditEntriesInPeriod(_ context.Context, tenantID, period string) ([]credits.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]credits.Entry, 0)
	for _, id := range r.creditOrder {
		if e := r.creditEntries[id]; e.TenantID == tenantID && e.Period == period {
			out = append(out, e)
		}
	}
	return out, nil
}

// ListCreditEntriesSince devolve as linhas de todas as escolas a partir do período.
func (r *Repo) ListCreditEntriesSince(_ context.Context, fromPeriod string) ([]credits.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]credits.Entry, 0)
	for _, id := range r.creditOrder {
		if e := r.creditEntries[id]; e.Period >= fromPeriod {
			out = append(out, e)
		}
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

// ActiveTeacherIDs lista os professores ativos da escola (CR-04).
func (r *Repo) ActiveTeacherIDs(_ context.Context, tenantID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0)
	for _, u := range r.usersByID {
		if u.TenantID == tenantID && u.Role == lessonplan.RoleProfessor && u.Status.Effective() == identity.StatusActive {
			out = append(out, u.ID)
		}
	}
	sort.Strings(out)
	return out, nil
}
