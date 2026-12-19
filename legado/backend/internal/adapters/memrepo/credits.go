package memrepo

import (
	"context"
	"maps"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.CreditStore = (*Repo)(nil)
var _ ports.TeacherDirectory = (*Repo)(nil)
var _ ports.AnthropicTopups = (*Repo)(nil)
var _ ports.CreditWeightsStore = (*Repo)(nil)

func creditPeriodKey(tenantID, period string) string { return tenantID + "|" + period }

func clonePeriod(p *credits.PeriodState) credits.PeriodState { return *p }

// SyncCreditPeriod cria o período e grava a franquia atual da escola (CR-04).
func (r *Repo) SyncCreditPeriod(_ context.Context, tenantID, period string, allowance int, at time.Time) (credits.PeriodState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := creditPeriodKey(tenantID, period)
	p, ok := r.creditPeriods[k]
	if !ok {
		p = &credits.PeriodState{TenantID: tenantID, Period: period, CreatedAt: at}
		r.creditPeriods[k] = p
	}
	p.Allowance = allowance
	return clonePeriod(p), nil
}

// DebitAllowance debita a franquia se o saldo cobrir a ação inteira.
func (r *Repo) DebitAllowance(_ context.Context, tenantID, period string, amount int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.creditPeriods[creditPeriodKey(tenantID, period)]
	if !ok || p.Used+amount > p.Allowance {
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
func (r *Repo) DebitGrant(_ context.Context, tenantID, grantID string, amount int, now time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.creditGrants[grantID]
	if !ok || g.TenantID != tenantID || g.Remaining < amount || !now.Before(g.ExpiresAt) {
		return false, nil
	}
	g.Remaining -= amount
	r.creditGrants[grantID] = g
	return true, nil
}

// CreditGrant devolve créditos ao pacote.
func (r *Repo) CreditGrant(_ context.Context, tenantID, grantID string, amount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.creditGrants[grantID]
	if !ok || g.TenantID != tenantID {
		return lessonplan.NotFound("pacote não encontrado")
	}
	g.Remaining += amount
	r.creditGrants[grantID] = g
	return nil
}

// AdjustCreditGrant tira créditos do pacote, sem deixá-lo negativo.
func (r *Repo) AdjustCreditGrant(_ context.Context, tenantID, grantID string, amount int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.creditGrants[grantID]
	if !ok || g.TenantID != tenantID || g.Remaining < amount {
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
func (r *Repo) FindCreditEntry(_ context.Context, tenantID, id string) (*credits.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.creditEntries[id]
	if !ok || e.TenantID != tenantID {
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

// ListCreditPeriods devolve os períodos de todas as escolas num mês.
func (r *Repo) ListCreditPeriods(_ context.Context, period string) ([]credits.PeriodState, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]credits.PeriodState, 0)
	for _, p := range r.creditPeriods {
		if p.Period == period {
			out = append(out, clonePeriod(p))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TenantID < out[j].TenantID })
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

var _ ports.TeacherCapStore = (*Repo)(nil)

func cloneCaps(c credits.TeacherCaps) credits.TeacherCaps {
	out := c
	out.Overrides = make(map[string]credits.CapOverride, len(c.Overrides))
	for k, v := range c.Overrides {
		out.Overrides[k] = v
	}
	out.Allocations = maps.Clone(c.Allocations)
	if out.Allocations == nil {
		out.Allocations = map[string]int{}
	}
	out.Extras = make(map[string]credits.Extra, len(c.Extras))
	for k, v := range c.Extras {
		out.Extras[k] = v
	}
	out.Transfers = make(map[string]map[string]int, len(c.Transfers))
	for period, m := range c.Transfers {
		cp := make(map[string]int, len(m))
		for k, v := range m {
			cp[k] = v
		}
		out.Transfers[period] = cp
	}
	if c.MembersSet {
		out.Members = make(map[string]bool, len(c.Members))
		for k, v := range c.Members {
			out.Members[k] = v
		}
	}
	return out
}

// InitTeacherAllocations grava as liberações migradas, só se ainda não há.
func (r *Repo) InitTeacherAllocations(_ context.Context, tenantID string, alloc map[string]int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if c.AllocationsSet {
		return nil
	}
	c.AllocationsSet, c.Allocations = true, maps.Clone(alloc)
	if c.Allocations == nil {
		c.Allocations = map[string]int{}
	}
	r.teacherCaps[tenantID] = c
	return nil
}

// SetTeacherAllocations grava as liberações, se a revisão ainda for rev.
func (r *Repo) SetTeacherAllocations(_ context.Context, tenantID string, alloc map[string]int, rev int, by string, at time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if c.AllocRev != rev {
		return false, nil
	}
	maps.Copy(c.Allocations, alloc)
	c.AllocationsSet = true
	c.AllocRev++
	c.UpdatedBy, c.UpdatedAt = by, at
	r.teacherCaps[tenantID] = c
	return true, nil
}

// ClearTeacherAllocations apaga a liberação dos professores, se as
// liberações ainda estão na revisão rev.
func (r *Repo) ClearTeacherAllocations(_ context.Context, tenantID string, userIDs []string, rev int, by string, at time.Time) (bool, error) {
	if len(userIDs) == 0 {
		return true, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if c.AllocRev != rev {
		return false, nil
	}
	for _, id := range userIDs {
		delete(c.Allocations, id)
	}
	c.AllocRev++
	c.UpdatedBy, c.UpdatedAt = by, at
	r.teacherCaps[tenantID] = c
	return true, nil
}

// Regra antiga (cota automática): só para os testes semearem uma escola
// anterior à liberação explícita e conferirem a migração.

// InitTeacherMembers grava quem divide a franquia, só se a lista não existe.
func (r *Repo) InitTeacherMembers(_ context.Context, tenantID string, userIDs []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if c.MembersSet {
		return nil
	}
	c.MembersSet, c.Members = true, make(map[string]bool, len(userIDs))
	for _, id := range userIDs {
		c.Members[id] = true
	}
	r.teacherCaps[tenantID] = c
	return nil
}

// SetTeacherMember põe ou tira o professor da divisão da franquia.
func (r *Repo) SetTeacherMember(_ context.Context, tenantID, userID string, in bool, by string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if !c.MembersSet {
		c.MembersSet, c.Members = true, map[string]bool{}
	}
	if in {
		c.Members[userID] = true
	} else {
		delete(c.Members, userID)
	}
	c.UpdatedBy, c.UpdatedAt = by, at
	r.teacherCaps[tenantID] = c
	return nil
}

// TeacherCaps devolve os tetos por professor da escola (CR-18).
func (r *Repo) TeacherCaps(_ context.Context, tenantID string) (credits.TeacherCaps, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return cloneCaps(r.teacherCaps[tenantID]), nil
}

// SetTeacherExtra grava ou remove o crédito extra de um professor no mês.
func (r *Repo) SetTeacherExtra(_ context.Context, tenantID, userID string, extra *credits.Extra, by string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if extra == nil {
		delete(c.Extras, userID)
	} else {
		c.Extras[userID] = *extra
	}
	c.UpdatedBy, c.UpdatedAt = by, at
	r.teacherCaps[tenantID] = c
	return nil
}

// TransferTeacherCredits move créditos do mês entre dois professores, se o
// saldo de quem envia ainda for fromMoved.
func (r *Repo) TransferTeacherCredits(_ context.Context, tenantID string, t credits.Transfer, fromMoved int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if c.Moved(t.From, t.Period) != fromMoved {
		return false, nil
	}
	m := c.Transfers[t.Period]
	if m == nil {
		m = map[string]int{}
		c.Transfers[t.Period] = m
	}
	m[t.From] -= t.Credits
	m[t.To] += t.Credits
	c.UpdatedBy, c.UpdatedAt = t.By, t.At
	r.teacherCaps[tenantID] = c
	r.transferLog[tenantID] = append(r.transferLog[tenantID], t)
	return true, nil
}

// TeacherTransfers devolve as últimas limit transferências, a mais recente primeiro.
func (r *Repo) TeacherTransfers(_ context.Context, tenantID string, limit int) ([]credits.Transfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	log := r.transferLog[tenantID]
	out := make([]credits.Transfer, 0, min(len(log), limit))
	for i := len(log) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, log[i])
	}
	return out, nil
}

// SetTeacherCap grava ou remove a exceção de um professor.
func (r *Repo) SetTeacherCap(_ context.Context, tenantID, userID string, override *credits.CapOverride, by string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := cloneCaps(r.teacherCaps[tenantID])
	if override == nil {
		delete(c.Overrides, userID)
	} else {
		c.Overrides[userID] = *override
	}
	c.UpdatedBy, c.UpdatedAt = by, at
	r.teacherCaps[tenantID] = c
	return nil
}

func userPeriodKey(tenantID, period, userID string) string {
	return tenantID + "|" + period + "|" + userID
}

// DebitUserPeriod soma ao uso do professor se a ação couber no teto.
func (r *Repo) DebitUserPeriod(_ context.Context, tenantID, period, userID string, amount int, cap *int) (bool, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := userPeriodKey(tenantID, period, userID)
	if cap != nil && r.userPeriods[k]+amount > *cap {
		return false, r.userPeriods[k], nil
	}
	r.userPeriods[k] += amount
	return true, r.userPeriods[k], nil
}

// CreditUserPeriod desconta do uso do professor.
func (r *Repo) CreditUserPeriod(_ context.Context, tenantID, period, userID string, amount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.userPeriods[userPeriodKey(tenantID, period, userID)] -= amount
	return nil
}

// UserPeriodUsed devolve o uso do professor no mês.
func (r *Repo) UserPeriodUsed(_ context.Context, tenantID, period, userID string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.userPeriods[userPeriodKey(tenantID, period, userID)], nil
}

func cloneWeights(t credits.WeightTable) credits.WeightTable {
	m := make(map[usage.Feature]int, len(t.Weights))
	for f, w := range t.Weights {
		m[f] = w
	}
	t.Weights = m
	return t
}

// LatestCreditWeights devolve a versão mais recente da tabela de pesos.
func (r *Repo) LatestCreditWeights(_ context.Context) (*credits.WeightTable, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.creditWeights) == 0 {
		return nil, nil
	}
	t := cloneWeights(r.creditWeights[len(r.creditWeights)-1])
	return &t, nil
}

// ListCreditWeights devolve as últimas limit versões, a mais recente primeiro.
func (r *Repo) ListCreditWeights(_ context.Context, limit int) ([]credits.WeightTable, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]credits.WeightTable, 0)
	for i := len(r.creditWeights) - 1; i >= 0 && (limit <= 0 || len(out) < limit); i-- {
		out = append(out, cloneWeights(r.creditWeights[i]))
	}
	return out, nil
}

// InsertCreditWeights grava uma versão nova da tabela de pesos.
func (r *Repo) InsertCreditWeights(_ context.Context, t credits.WeightTable) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.creditWeights {
		if v.Version == t.Version {
			return ports.ErrCreditWeightsExists
		}
	}
	r.creditWeights = append(r.creditWeights, cloneWeights(t))
	return nil
}

// AddBlockUses soma delta aos usos por bloco do professor no mês.
func (r *Repo) AddBlockUses(_ context.Context, tenantID, period, userID string, feature usage.Feature, delta int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := userPeriodKey(tenantID, period, userID) + "|" + string(feature)
	r.blockUses[k] += delta
	return r.blockUses[k], nil
}
