package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneUser(u *identity.User) *identity.User {
	if u == nil {
		return nil
	}
	cp := *u
	cp.ClassIDs = append([]string(nil), u.ClassIDs...)
	if u.LastLoginAt != nil {
		t := *u.LastLoginAt
		cp.LastLoginAt = &t
	}
	return &cp
}

// InsertUser grava um usuário no diretório. E-mail e usuário são únicos quando presentes.
func (r *Repo) InsertUser(_ context.Context, u *identity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.usersByID[u.ID]; ok {
		return lessonplan.Conflict("usuário já existe")
	}
	if err := r.loginTakenLocked(u, ""); err != nil {
		return err
	}
	r.indexUserLocked(cloneUser(u))
	return nil
}

// UpdateUser substitui o registro do diretório, reindexando e-mail e usuário.
func (r *Repo) UpdateUser(_ context.Context, u *identity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	prev, ok := r.usersByID[u.ID]
	if !ok {
		return lessonplan.NotFound("usuário não encontrado")
	}
	if err := r.loginTakenLocked(u, u.ID); err != nil {
		return err
	}
	delete(r.users, identity.NormalizeEmail(prev.Email))
	delete(r.usersByUsername, identity.NormalizeUsername(prev.Username))
	r.indexUserLocked(cloneUser(u))
	return nil
}

func (r *Repo) loginTakenLocked(u *identity.User, selfID string) error {
	if e := identity.NormalizeEmail(u.Email); e != "" {
		if other, ok := r.users[e]; ok && other.ID != selfID {
			return lessonplan.Conflict("usuário já existe")
		}
	}
	if n := identity.NormalizeUsername(u.Username); n != "" {
		if other, ok := r.usersByUsername[n]; ok && other.ID != selfID {
			return lessonplan.Conflict("usuário já existe")
		}
	}
	return nil
}

func (r *Repo) indexUserLocked(cp *identity.User) {
	r.usersByID[cp.ID] = cp
	if e := identity.NormalizeEmail(cp.Email); e != "" {
		r.users[e] = cp
	}
	if n := identity.NormalizeUsername(cp.Username); n != "" {
		r.usersByUsername[n] = cp
	}
}

// FindUserByEmail busca pelo e-mail normalizado.
func (r *Repo) FindUserByEmail(_ context.Context, email string) (*identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e := identity.NormalizeEmail(email)
	u, ok := r.users[e]
	if e == "" || !ok {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	return cloneUser(u), nil
}

// FindUserByUsername busca pelo usuário normalizado.
func (r *Repo) FindUserByUsername(_ context.Context, username string) (*identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := identity.NormalizeUsername(username)
	u, ok := r.usersByUsername[n]
	if n == "" || !ok {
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

// ListUsersByTenant devolve os usuários da escola, ordenados por ID.
func (r *Repo) ListUsersByTenant(_ context.Context, tenantID string) ([]*identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*identity.User, 0)
	for _, u := range r.usersByID {
		if u.TenantID == tenantID {
			out = append(out, cloneUser(u))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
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

// RevokeUserRefresh revoga todos os refresh do usuário e tira a tolerância de
// rotação (Rotated) dos que já tinham sido rotacionados: depois de desativar a
// conta, nenhum token dela renova, nem dentro da janela de M9.
func (r *Repo) RevokeUserRefresh(_ context.Context, userID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for h, s := range r.refresh {
		if s.UserID != userID {
			continue
		}
		if s.RevokedAt == nil {
			s.RevokedAt = &at
		}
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

// RevokeUserAccess grava o corte de access do usuário.
func (r *Repo) RevokeUserAccess(_ context.Context, userID string, cutoff, _ time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.userCutoff == nil {
		r.userCutoff = map[string]time.Time{}
	}
	r.userCutoff[userID] = cutoff
	return nil
}

// AccessRevokedFor: jti na denylist ou token anterior ao corte do usuário.
func (r *Repo) AccessRevokedFor(_ context.Context, jti, userID string, issuedAt time.Time) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.accessDeny[jti]; ok {
		return true, nil
	}
	c, ok := r.userCutoff[userID]
	return ok && issuedAt.Before(c.Truncate(time.Second)), nil
}

// AccessRevoked consulta a denylist.
func (r *Repo) AccessRevoked(_ context.Context, jti string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.accessDeny[jti]
	return ok, nil
}

// ------------------------------------------------------------------ convites --

// InsertInvite grava um convite (só o hash).
func (r *Repo) InsertInvite(_ context.Context, inv identity.Invite) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.invites[inv.TokenHash]; ok {
		return lessonplan.Conflict("convite já existe")
	}
	r.invites[inv.TokenHash] = inv
	return nil
}

// FindInvite busca o convite pelo hash.
func (r *Repo) FindInvite(_ context.Context, tokenHash string) (*identity.Invite, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	inv, ok := r.invites[tokenHash]
	if !ok {
		return nil, lessonplan.NotFound("convite não encontrado")
	}
	return &inv, nil
}

// ConsumeInvite marca como usado se ainda for utilizável (atômico sob o lock).
func (r *Repo) ConsumeInvite(_ context.Context, tokenHash string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	inv, ok := r.invites[tokenHash]
	if !ok || !inv.Usable(at) {
		return lessonplan.NotFound("convite não encontrado")
	}
	inv.UsedAt = &at
	r.invites[tokenHash] = inv
	return nil
}

// RevokeUserInvites revoga os convites não usados do usuário.
func (r *Repo) RevokeUserInvites(_ context.Context, userID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for h, inv := range r.invites {
		if inv.UserID == userID && inv.UsedAt == nil && inv.RevokedAt == nil {
			inv.RevokedAt = &at
			r.invites[h] = inv
		}
	}
	return nil
}

// ------------------------------------------------------------------- escolas --

func cloneSchool(s *school.School) *school.School {
	cp := *s
	if s.Modules != nil { // nil e [] têm sentidos diferentes (MD-06)
		cp.Modules = append([]school.Module{}, s.Modules...)
	}
	cp.FluencyTeachers = append([]string(nil), s.FluencyTeachers...)
	return &cp
}

// BackfillSchoolModules grava mods nas escolas sem a lista (MD-04).
func (r *Repo) BackfillSchoolModules(_ context.Context, mods []school.Module) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0)
	for id, s := range r.schools {
		if s.Modules != nil {
			continue
		}
		s.Modules = append([]school.Module{}, mods...)
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}

func (r *Repo) cnpjTakenLocked(s *school.School) bool {
	if s.CNPJ == "" {
		return false
	}
	for _, x := range r.schools {
		if x.ID != s.ID && x.CNPJ == s.CNPJ {
			return true
		}
	}
	return false
}

// FindSchoolByCNPJ busca pelo CNPJ.
func (r *Repo) FindSchoolByCNPJ(_ context.Context, cnpj string) (*school.School, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, x := range r.schools {
		if cnpj != "" && x.CNPJ == cnpj {
			return cloneSchool(x), nil
		}
	}
	return nil, lessonplan.NotFound("escola não encontrada")
}

// InsertSchool grava uma escola nova.
func (r *Repo) InsertSchool(_ context.Context, s *school.School) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.schools[s.ID]; ok {
		return lessonplan.Conflict("escola já existe")
	}
	if r.cnpjTakenLocked(s) {
		return lessonplan.Conflict("já existe uma escola com este CNPJ")
	}
	r.schools[s.ID] = cloneSchool(s)
	return nil
}

// UpdateSchool substitui a escola.
func (r *Repo) UpdateSchool(_ context.Context, s *school.School) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.schools[s.ID]; !ok {
		return lessonplan.NotFound("escola não encontrada")
	}
	if r.cnpjTakenLocked(s) {
		return lessonplan.Conflict("já existe uma escola com este CNPJ")
	}
	r.schools[s.ID] = cloneSchool(s)
	return nil
}

// FindSchool busca a escola pelo ID.
func (r *Repo) FindSchool(_ context.Context, id string) (*school.School, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.schools[id]
	if !ok {
		return nil, lessonplan.NotFound("escola não encontrada")
	}
	return cloneSchool(s), nil
}

// ListSchools devolve as escolas ordenadas por ID.
func (r *Repo) ListSchools(_ context.Context) ([]*school.School, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*school.School, 0, len(r.schools))
	for _, s := range r.schools {
		out = append(out, cloneSchool(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ActivateWithPassword grava senha e status ativo sob o lock, recusando desativado.
func (r *Repo) ActivateWithPassword(_ context.Context, userID, passwordHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[userID]
	if !ok || u.Status.Effective() == identity.StatusDisabled {
		return lessonplan.NotFound("usuário não encontrado")
	}
	u.PasswordHash = passwordHash
	u.Status = identity.StatusActive
	return nil
}

// HasUsableInvite indica se o usuário tem convite utilizável em at.
func (r *Repo) HasUsableInvite(_ context.Context, userID string, at time.Time) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, inv := range r.invites {
		if inv.UserID == userID && inv.Usable(at) {
			return true, nil
		}
	}
	return false, nil
}

// TouchLastLogin grava o último acesso.
func (r *Repo) TouchLastLogin(_ context.Context, userID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[userID]
	if !ok {
		return lessonplan.NotFound("usuário não encontrado")
	}
	t := at
	u.LastLoginAt = &t
	return nil
}

// ListUsableInvitesExpiring lista convites utilizáveis que vencem em [from, to).
func (r *Repo) ListUsableInvitesExpiring(_ context.Context, from, to time.Time) ([]identity.Invite, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]identity.Invite, 0)
	for _, inv := range r.invites {
		if inv.Usable(from) && inv.ExpiresAt.Before(to) {
			out = append(out, inv)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExpiresAt.Before(out[j].ExpiresAt) })
	return out, nil
}

// ListUsersWithoutUsername lista quem ainda não tem usuário.
func (r *Repo) ListUsersWithoutUsername(_ context.Context) ([]*identity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*identity.User, 0)
	for _, u := range r.usersByID {
		if identity.NormalizeUsername(u.Username) == "" {
			out = append(out, cloneUser(u))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// SetUsernameIfMissing grava o usuário só se o cadastro ainda não tiver um.
func (r *Repo) SetUsernameIfMissing(_ context.Context, userID, username string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[userID]
	if !ok || identity.NormalizeUsername(u.Username) != "" {
		return nil
	}
	n := identity.NormalizeUsername(username)
	if _, taken := r.usersByUsername[n]; taken {
		return lessonplan.Conflict("usuário já existe")
	}
	u.Username = n
	r.usersByUsername[n] = u
	return nil
}
