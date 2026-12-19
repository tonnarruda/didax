package memrepo

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func handoffKey(tenantID, ownerID, module string) string {
	return tenantID + "/" + ownerID + "/" + module
}

// UpsertHandoff grava a semente do usuário para o módulo de destino.
func (r *Repo) UpsertHandoff(_ context.Context, tenantID, ownerID, module string, handoff lessonplan.Handoff) error {
	tenantID, ownerID, module = strings.TrimSpace(tenantID), strings.TrimSpace(ownerID), strings.TrimSpace(module)
	if tenantID == "" || ownerID == "" || module == "" {
		return lessonplan.Invalid("handoff inválido", lessonplan.FieldError{Field: "handoff", Reason: "required"})
	}
	handoff.Module = module
	cloned := handoff.Clone()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handoffs[handoffKey(tenantID, ownerID, module)] = &cloned
	return nil
}

// FindHandoff busca a semente persistida do usuário.
func (r *Repo) FindHandoff(_ context.Context, tenantID, ownerID, module string) (*lessonplan.Handoff, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.handoffs[handoffKey(tenantID, ownerID, module)]
	if !ok {
		return nil, lessonplan.NotFound("handoff não encontrado")
	}
	cloned := h.Clone()
	return &cloned, nil
}
