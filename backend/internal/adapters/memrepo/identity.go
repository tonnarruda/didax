package memrepo

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneUser(u *identity.User) *identity.User {
	if u == nil {
		return nil
	}
	cp := *u
	cp.ClassIDs = append([]string(nil), u.ClassIDs...)
	return &cp
}

// InsertUser grava um usuário no diretório.
func (r *Repo) InsertUser(_ context.Context, u *identity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	email := identity.NormalizeEmail(u.Email)
	if _, ok := r.users[email]; ok {
		return lessonplan.Conflict("usuário já existe")
	}
	if _, ok := r.usersByID[u.ID]; ok {
		return lessonplan.Conflict("usuário já existe")
	}
	cp := cloneUser(u)
	r.users[email] = cp
	r.usersByID[u.ID] = cp
	return nil
}

// UpdateUser substitui o registro do diretório.
func (r *Repo) UpdateUser(_ context.Context, u *identity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.usersByID[u.ID]; !ok {
		return lessonplan.NotFound("usuário não encontrado")
	}
	cp := cloneUser(u)
	r.users[identity.NormalizeEmail(u.Email)] = cp
	r.usersByID[u.ID] = cp
	return nil
}

// FindUserByEmail busca pelo e-mail normalizado.
func (r *Repo) FindUserByEmail(_ context.Context, email string) (*identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[identity.NormalizeEmail(email)]
	if !ok {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	return cloneUser(u), nil
}

// FindUserByID busca pelo ID.
func (r *Repo) FindUserByID(_ context.Context, id string) (*identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.usersByID[id]
	if !ok {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	return cloneUser(u), nil
}

// CountUsers conta o diretório.
func (r *Repo) CountUsers(_ context.Context) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return int64(len(r.usersByID)), nil
}

// InsertRefresh grava um refresh token (hash).
func (r *Repo) InsertRefresh(_ context.Context, s ports.RefreshSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refresh[s.TokenHash] = s
	r.refreshFamily[s.FamilyID] = append(r.refreshFamily[s.FamilyID], s.TokenHash)
	return nil
}

// FindRefresh busca o refresh pelo hash.
func (r *Repo) FindRefresh(_ context.Context, tokenHash string) (*ports.RefreshSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.refresh[tokenHash]
	if !ok {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	cp := s
	return &cp, nil
}

// RevokeRefresh marca um refresh como revogado.
func (r *Repo) RevokeRefresh(_ context.Context, tokenHash string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.refresh[tokenHash]
	if !ok {
		return nil
	}
	s.RevokedAt = &at
	s.Rotated = true
	r.refresh[tokenHash] = s
	return nil
}

// RevokeRefreshFamily revoga todos os refresh da família.
func (r *Repo) RevokeRefreshFamily(_ context.Context, familyID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, h := range r.refreshFamily[familyID] {
		s := r.refresh[h]
		s.RevokedAt = &at
		s.Rotated = false
		r.refresh[h] = s
	}
	return nil
}

// RevokeAccess coloca o jti na denylist.
func (r *Repo) RevokeAccess(_ context.Context, jti string, until time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accessDeny[jti] = until
	return nil
}

// AccessRevoked consulta a denylist.
func (r *Repo) AccessRevoked(_ context.Context, jti string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.accessDeny[jti]
	return ok, nil
}
