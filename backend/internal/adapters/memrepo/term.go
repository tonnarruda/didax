package memrepo

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

func termKey(tenantID string, year int) string { return fmt.Sprintf("%s/%d", tenantID, year) }

func cloneTerm(t *term.Term) *term.Term {
	cp := *t
	cp.Periods = append([]term.Period(nil), t.Periods...)
	return &cp
}

// GetTerm busca o ano letivo.
func (r *Repo) GetTerm(_ context.Context, tenantID string, year int) (*term.Term, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	got, ok := r.terms[termKey(tenantID, year)]
	if !ok {
		return nil, lessonplan.NotFound("ano letivo não configurado")
	}
	out := cloneTerm(got)
	out.Custom = true
	return out, nil
}

// UpsertTerm cria ou substitui o ano letivo.
func (r *Repo) UpsertTerm(_ context.Context, t *term.Term) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.terms[termKey(t.TenantID, t.Year)] = cloneTerm(t)
	return nil
}
