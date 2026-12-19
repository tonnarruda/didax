package memrepo

import (
	"context"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AppendSchoolAudit inclui uma alteração no histórico da escola.
func (r *Repo) AppendSchoolAudit(_ context.Context, e audit.Entry) error {
	r.schoolAuditMu.Lock()
	defer r.schoolAuditMu.Unlock()
	e.ClassIDs = append([]string(nil), e.ClassIDs...)
	e.Changes = append([]audit.Change(nil), e.Changes...)
	r.schoolAudit = append(r.schoolAudit, e)
	return nil
}

// ListSchoolAudit devolve o histórico da escola, mais recente primeiro.
func (r *Repo) ListSchoolAudit(_ context.Context, tenantID string, f ports.SchoolAuditFilter) ([]audit.Entry, error) {
	r.schoolAuditMu.Lock()
	defer r.schoolAuditMu.Unlock()
	out := []audit.Entry{}
	for i := len(r.schoolAudit) - 1; i >= 0; i-- {
		e := r.schoolAudit[i]
		if e.TenantID != tenantID || e.At.Before(f.Since) {
			continue
		}
		if len(f.Actions) > 0 && !slices.Contains(f.Actions, e.Action) {
			continue
		}
		if f.ClassIDs != nil && len(e.ClassIDs) > 0 && !slices.ContainsFunc(e.ClassIDs, func(c string) bool { return slices.Contains(f.ClassIDs, c) }) {
			continue
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out, nil
}
