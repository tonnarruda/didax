package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// InsertGuardianLink grava um vínculo novo (F4-02).
func (r *Repo) InsertGuardianLink(_ context.Context, l *guardian.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.guardianLinks[l.ID]; ok {
		return lessonplan.Conflict("vínculo já existe")
	}
	cp := *l
	r.guardianLinks[l.ID] = &cp
	return nil
}

// UpdateGuardianLink regrava o vínculo.
func (r *Repo) UpdateGuardianLink(_ context.Context, l *guardian.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, ok := r.guardianLinks[l.ID]
	if !ok || old.TenantID != l.TenantID {
		return lessonplan.NotFound("vínculo não encontrado")
	}
	cp := *l
	r.guardianLinks[l.ID] = &cp
	return nil
}

// FindGuardianLink busca um vínculo da escola.
func (r *Repo) FindGuardianLink(_ context.Context, tenantID, id string) (*guardian.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	l, ok := r.guardianLinks[id]
	if !ok || l.TenantID != tenantID {
		return nil, lessonplan.NotFound("vínculo não encontrado")
	}
	cp := *l
	return &cp, nil
}

// ListGuardianLinks lista os vínculos da escola, do mais novo para o mais antigo.
func (r *Repo) ListGuardianLinks(_ context.Context, tenantID string, f ports.GuardianLinkFilter) ([]*guardian.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*guardian.Link{}
	for _, l := range r.guardianLinks {
		if l.TenantID != tenantID || (f.GuardianID != "" && l.GuardianID != f.GuardianID) || (f.StudentID != "" && l.StudentID != f.StudentID) {
			continue
		}
		cp := *l
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// GuardianSettings devolve o que a escola libera; nunca salvo é desligado.
func (r *Repo) GuardianSettings(_ context.Context, tenantID string) (*guardian.Settings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if s, ok := r.guardianSettings[tenantID]; ok {
		cp := *s
		return &cp, nil
	}
	return guardian.Default(tenantID), nil
}

// SaveGuardianSettings grava o que a escola libera.
func (r *Repo) SaveGuardianSettings(_ context.Context, s *guardian.Settings) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *s
	r.guardianSettings[s.TenantID] = &cp
	return nil
}
