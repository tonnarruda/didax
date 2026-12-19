package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

func cloneAvatar(in *domainsettings.Avatar) *domainsettings.Avatar {
	cp := *in
	cp.Data = append([]byte(nil), in.Data...)
	return &cp
}

// GetAvatar busca a foto de perfil.
func (r *Repo) GetAvatar(_ context.Context, tenantID, userID string) (*domainsettings.Avatar, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	got, ok := r.avatars[tenantID+"/"+userID]
	if !ok {
		return nil, lessonplan.NotFound("foto não encontrada")
	}
	return cloneAvatar(got), nil
}

// UpsertAvatar cria ou troca a foto de perfil.
func (r *Repo) UpsertAvatar(_ context.Context, a *domainsettings.Avatar) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.avatars[a.TenantID+"/"+a.UserID] = cloneAvatar(a)
	return nil
}

// DeleteAvatar remove a foto de perfil, se houver.
func (r *Repo) DeleteAvatar(_ context.Context, tenantID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.avatars, tenantID+"/"+userID)
	return nil
}
