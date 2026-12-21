package memrepo

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneOperator(o *operator.Operator) *operator.Operator {
	cp := *o
	if o.LastLoginAt != nil {
		t := *o.LastLoginAt
		cp.LastLoginAt = &t
	}
	return &cp
}

// InsertOperator grava um operador; e-mail único.
func (r *Repo) InsertOperator(_ context.Context, o *operator.Operator) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.operators {
		if x.ID == o.ID || operator.NormalizeEmail(x.Email) == operator.NormalizeEmail(o.Email) {
			return lessonplan.Conflict("operador já existe")
		}
	}
	r.operators[o.ID] = cloneOperator(o)
	return nil
}

// UpdateOperator substitui o operador.
func (r *Repo) UpdateOperator(_ context.Context, o *operator.Operator) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.operators[o.ID]; !ok {
		return lessonplan.NotFound("operador não encontrado")
	}
	r.operators[o.ID] = cloneOperator(o)
	return nil
}

// FindOperatorByEmail busca pelo e-mail normalizado.
func (r *Repo) FindOperatorByEmail(_ context.Context, email string) (*operator.Operator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e := operator.NormalizeEmail(email)
	for _, o := range r.operators {
		if e != "" && operator.NormalizeEmail(o.Email) == e {
			return cloneOperator(o), nil
		}
	}
	return nil, lessonplan.NotFound("operador não encontrado")
}

// FindOperatorByID busca pelo ID.
func (r *Repo) FindOperatorByID(_ context.Context, id string) (*operator.Operator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.operators[id]
	if !ok {
		return nil, lessonplan.NotFound("operador não encontrado")
	}
	return cloneOperator(o), nil
}

// ListOperators devolve todos os operadores, por nome.
func (r *Repo) ListOperators(_ context.Context) ([]*operator.Operator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*operator.Operator, 0, len(r.operators))
	for _, o := range r.operators {
		out = append(out, cloneOperator(o))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// AppendAudit inclui uma entrada no log.
func (r *Repo) AppendAudit(_ context.Context, e operator.AuditEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.audit = append(r.audit, e)
	return nil
}

// ListAudit devolve as entradas mais recentes primeiro.
func (r *Repo) ListAudit(_ context.Context, f ports.AuditFilter) ([]operator.AuditEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]operator.AuditEntry, 0)
	// De trás para frente: no empate de horário, a entrada mais nova vem antes.
	for i := len(r.audit) - 1; i >= 0; i-- {
		e := r.audit[i]
		if (f.SchoolID == "" || e.SchoolID == f.SchoolID) && (f.OperatorID == "" || e.OperatorID == f.OperatorID) && (f.Action == "" || e.Action == f.Action) &&
			(f.ActionPrefix == "" || strings.HasPrefix(e.Action, f.ActionPrefix)) && (f.Target == "" || e.Target == f.Target) &&
			(f.From.IsZero() || !e.At.Before(f.From)) && (f.To.IsZero() || !e.At.After(f.To)) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out, nil
}
