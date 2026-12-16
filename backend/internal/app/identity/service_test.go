package identity_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestLoginIssuesShortLivedEdDSAToken(t *testing.T) {
	svc, pub, clock := newService(t)
	mustCreate(t, svc, userAna())

	sess, err := svc.Login(context.Background(), identity.Credentials{
		Email: "  Ana@Escola.Didax ", Password: "Didax!demo",
	})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if sess.AccessToken == "" || sess.RefreshToken == "" {
		t.Fatal("tokens vazios")
	}
	if sess.ExpiresIn != int64((15 * time.Minute).Seconds()) {
		t.Errorf("ExpiresIn = %d, quer 900", sess.ExpiresIn)
	}
	if sess.User.Role != lessonplan.RoleProfessor || sess.User.ID != "usr_ana" {
		t.Errorf("user = %+v", sess.User)
	}
	if sess.User.PasswordHash != "" {
		t.Fatal("hash da senha vazou na sessão")
	}

	claims, err := edjwt.Verify(pub, sess.AccessToken, edjwt.Expected{
		Issuer: "didax", Audience: "didax-api", Now: clock.Now(),
	})
	if err != nil {
		t.Fatalf("token emitido recusado: %v", err)
	}
	if claims.Exp != clock.Now().Add(15*time.Minute).Unix() {
		t.Errorf("exp = %d", claims.Exp)
	}
	if claims.Iss != "didax" || claims.Aud != "didax-api" || claims.JTI == "" || claims.Iat == 0 {
		t.Errorf("claims de sessão incompletas: %+v", claims)
	}
	if claims.Role != "professor" || claims.Tenant != "sch_a" || claims.Sub != "usr_ana" {
		t.Errorf("identidade no token = %+v", claims)
	}
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())

	cases := []identity.Credentials{
		{Email: "ana@escola.didax", Password: "errada"},
		{Email: "ninguém@escola.didax", Password: "Didax!demo"},
		{Email: "", Password: "Didax!demo"},
		{Email: "ana@escola.didax", Password: ""},
	}
	for _, cred := range cases {
		_, err := svc.Login(context.Background(), cred)
		if err == nil {
			t.Errorf("Login(%q) deveria falhar", cred.Email)
		}
		if err != nil && !identity.IsUnauthorized(err) && lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("erro inesperado para %q: %v", cred.Email, err)
		}
	}
}

func TestLoginRoleComesFromDirectoryNotRequest(t *testing.T) {
	svc, pub, clock := newService(t)
	mustCreate(t, svc, userCoord())

	sess, err := svc.Login(context.Background(), identity.Credentials{
		Email: "celia@escola.didax", Password: "Didax!demo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.User.Role != lessonplan.RoleCoordinator {
		t.Fatalf("role = %q, quer coordenador (diretório)", sess.User.Role)
	}
	claims, err := edjwt.Verify(pub, sess.AccessToken, edjwt.Expected{
		Issuer: "didax", Audience: "didax-api", Now: clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims.Role != "coordenador" {
		t.Errorf("role no token = %q", claims.Role)
	}
}

func TestRefreshRotatesAndRejectsReuse(t *testing.T) {
	svc, pub, clock := newService(t)
	mustCreate(t, svc, userAna())
	first, err := svc.Login(context.Background(), identity.Credentials{
		Email: "ana@escola.didax", Password: "Didax!demo",
	})
	if err != nil {
		t.Fatal(err)
	}

	second, err := svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if second.RefreshToken == first.RefreshToken {
		t.Fatal("refresh não rotacionou")
	}
	if second.AccessToken == first.AccessToken {
		t.Fatal("access deveria ser novo")
	}
	if _, err := edjwt.Verify(pub, second.AccessToken, edjwt.Expected{
		Issuer: "didax", Audience: "didax-api", Now: clock.Now(),
	}); err != nil {
		t.Fatalf("novo access inválido: %v", err)
	}

	// Fora da tolerância, reapresentar o token rotacionado é roubo.
	clock.T = clock.T.Add(identity.RefreshReuseGrace + time.Second)
	_, err = svc.Refresh(context.Background(), first.RefreshToken)
	if err == nil || !identity.IsUnauthorized(err) {
		t.Fatalf("reuse do refresh antigo deveria falhar, err=%v", err)
	}
	// E derruba a família: o token novo também deixa de valer.
	if _, err := svc.Refresh(context.Background(), second.RefreshToken); err == nil {
		t.Fatal("depois de reuso detectado, a família inteira deveria cair")
	}

	third, err := svc.Refresh(context.Background(), first.RefreshToken)
	if err == nil {
		t.Fatalf("reuse da família deveria continuar recusado, got %+v", third)
	}
}

func TestLogoutRevokesRefreshAndAccess(t *testing.T) {
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())
	sess, err := svc.Login(context.Background(), identity.Credentials{
		Email: "ana@escola.didax", Password: "Didax!demo",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.Logout(context.Background(), sess.RefreshToken, sess.AccessJTI); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := svc.Refresh(context.Background(), sess.RefreshToken); err == nil {
		t.Fatal("refresh após logout deveria falhar")
	}
	revoked, err := svc.IsRevoked(context.Background(), sess.AccessJTI)
	if err != nil {
		t.Fatal(err)
	}
	if !revoked {
		t.Fatal("jti do access deveria estar na denylist")
	}
}

func TestRefreshUsesCurrentDirectoryRole(t *testing.T) {
	svc, pub, clock := newService(t)
	u := userAna()
	mustCreate(t, svc, u)
	sess, err := svc.Login(context.Background(), identity.Credentials{
		Email: "ana@escola.didax", Password: "Didax!demo",
	})
	if err != nil {
		t.Fatal(err)
	}

	u.Role = lessonplan.RoleCoordinator
	if err := svc.UpsertUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}

	next, err := svc.Refresh(context.Background(), sess.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if next.User.Role != lessonplan.RoleCoordinator {
		t.Errorf("role após refresh = %q", next.User.Role)
	}
	claims, err := edjwt.Verify(pub, next.AccessToken, edjwt.Expected{
		Issuer: "didax", Audience: "didax-api", Now: clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims.Role != "coordenador" {
		t.Errorf("token role = %q", claims.Role)
	}
}

func TestSeedDemoUsers(t *testing.T) {
	svc, _, _ := newService(t)
	n, err := svc.SeedDemoUsers(context.Background(), "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("seed = %d, quer 5", n)
	}
	n2, err := svc.SeedDemoUsers(context.Background(), "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if n2 != 0 {
		t.Errorf("segunda seed = %d, quer 0 (idempotente)", n2)
	}

	sess, err := svc.Login(context.Background(), identity.Credentials{
		Email: "celia@escola.didax", Password: "Didax!demo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.User.Role != lessonplan.RoleCoordinator {
		t.Errorf("célia role = %q", sess.User.Role)
	}
}

func newService(t *testing.T) (*identity.Service, []byte, *sys.FixedClock) {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)}
	svc := identity.New(identity.Deps{
		Users:      newMemUsers(),
		Sessions:   newMemSessions(),
		Signer:     identity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{}),
		Hasher:     identity.NewHasher(identity.MinCost),
		Clock:      clock,
		IDs:        &sys.SeqIDGen{},
		RefreshTTL: 7 * 24 * time.Hour,
	})
	return svc, pub, clock
}

func mustCreate(t *testing.T, svc *identity.Service, u domainid.User) {
	t.Helper()
	u.PasswordHash = ""
	if err := svc.CreateUser(context.Background(), u, "Didax!demo"); err != nil {
		t.Fatal(err)
	}
}

func userAna() domainid.User {
	return domainid.User{
		ID: "usr_ana", Email: "ana@escola.didax", Name: "Prof. Ana Silva",
		Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_9a"},
	}
}

func userCoord() domainid.User {
	return domainid.User{
		ID: "usr_coord", Email: "celia@escola.didax", Name: "Coord. Célia",
		Role: lessonplan.RoleCoordinator, TenantID: "sch_a",
	}
}

// --- fakes de porta, só para o serviço -------------------------------------

type memUsers struct {
	byEmail map[string]domainid.User
	byID    map[string]domainid.User
}

func newMemUsers() *memUsers {
	return &memUsers{byEmail: map[string]domainid.User{}, byID: map[string]domainid.User{}}
}

func (m *memUsers) InsertUser(_ context.Context, u *domainid.User) error {
	email := domainid.NormalizeEmail(u.Email)
	if _, ok := m.byEmail[email]; ok {
		return lessonplan.Conflict("usuário já existe")
	}
	cp := *u
	m.byEmail[email] = cp
	m.byID[u.ID] = cp
	return nil
}

func (m *memUsers) UpdateUser(_ context.Context, u *domainid.User) error {
	email := domainid.NormalizeEmail(u.Email)
	if _, ok := m.byID[u.ID]; !ok {
		return lessonplan.NotFound("usuário não encontrado")
	}
	cp := *u
	m.byEmail[email] = cp
	m.byID[u.ID] = cp
	return nil
}

func (m *memUsers) FindUserByEmail(_ context.Context, email string) (*domainid.User, error) {
	u, ok := m.byEmail[domainid.NormalizeEmail(email)]
	if !ok {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	cp := u
	return &cp, nil
}

func (m *memUsers) FindUserByID(_ context.Context, id string) (*domainid.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	cp := u
	return &cp, nil
}

func (m *memUsers) FindUserByUsername(_ context.Context, username string) (*domainid.User, error) {
	for _, u := range m.byID {
		if u.Username != "" && u.Username == domainid.NormalizeUsername(username) {
			cp := u
			return &cp, nil
		}
	}
	return nil, lessonplan.NotFound("usuário não encontrado")
}

func (m *memUsers) ListUsersByTenant(_ context.Context, tenantID string) ([]*domainid.User, error) {
	var out []*domainid.User
	for _, u := range m.byID {
		if u.TenantID == tenantID {
			cp := u
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (m *memUsers) TouchLastLogin(_ context.Context, id string, at time.Time) error {
	u, ok := m.byID[id]
	if !ok {
		return lessonplan.NotFound("usuário não encontrado")
	}
	u.LastLoginAt = &at
	m.byID[id] = u
	return nil
}

func (m *memUsers) ActivateWithPassword(_ context.Context, id, hash string) error {
	u, ok := m.byID[id]
	if !ok || u.Status == domainid.StatusDisabled {
		return lessonplan.NotFound("usuário não encontrado")
	}
	u.PasswordHash, u.Status = hash, domainid.StatusActive
	m.byID[id] = u
	m.byEmail[domainid.NormalizeEmail(u.Email)] = u
	return nil
}

func (m *memUsers) CountUsers(_ context.Context) (int64, error) {
	return int64(len(m.byID)), nil
}

type memSessions struct {
	refresh  map[string]ports.RefreshSession
	family   map[string][]string
	denylist map[string]time.Time
}

func newMemSessions() *memSessions {
	return &memSessions{
		refresh:  map[string]ports.RefreshSession{},
		family:   map[string][]string{},
		denylist: map[string]time.Time{},
	}
}

func (m *memSessions) InsertRefresh(_ context.Context, s ports.RefreshSession) error {
	m.refresh[s.TokenHash] = s
	m.family[s.FamilyID] = append(m.family[s.FamilyID], s.TokenHash)
	return nil
}

func (m *memSessions) FindRefresh(_ context.Context, tokenHash string) (*ports.RefreshSession, error) {
	s, ok := m.refresh[tokenHash]
	if !ok {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	cp := s
	return &cp, nil
}

func (m *memSessions) RevokeRefresh(_ context.Context, tokenHash string, at time.Time) error {
	s, ok := m.refresh[tokenHash]
	if !ok {
		return nil
	}
	s.RevokedAt = &at
	s.Rotated = true
	m.refresh[tokenHash] = s
	return nil
}

func (m *memSessions) RevokeRefreshFamily(_ context.Context, familyID string, at time.Time) error {
	for _, h := range m.family[familyID] {
		s := m.refresh[h]
		s.RevokedAt = &at
		s.Rotated = false
		m.refresh[h] = s
	}
	return nil
}

func (m *memSessions) RevokeUserRefresh(_ context.Context, userID string, at time.Time) error {
	for h, s := range m.refresh {
		if s.UserID != userID {
			continue
		}
		if s.RevokedAt == nil {
			s.RevokedAt = &at
		}
		s.Rotated = false
		m.refresh[h] = s
	}
	return nil
}

func (m *memSessions) RevokeUserAccess(_ context.Context, userID string, cutoff, _ time.Time) error {
	m.denylist["usr:"+userID] = cutoff
	return nil
}

func (m *memSessions) AccessRevokedFor(_ context.Context, jti, userID string, issuedAt time.Time) (bool, error) {
	if _, ok := m.denylist[jti]; ok {
		return true, nil
	}
	c, ok := m.denylist["usr:"+userID]
	return ok && issuedAt.Before(c.Truncate(time.Second)), nil
}

func (m *memSessions) RevokeAccess(_ context.Context, jti string, until time.Time) error {
	m.denylist[jti] = until
	return nil
}

func (m *memSessions) AccessRevoked(_ context.Context, jti string) (bool, error) {
	_, ok := m.denylist[jti]
	return ok, nil
}

func TestUnauthorizedErrorMessageDoesNotLeak(t *testing.T) {
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())
	_, err := svc.Login(context.Background(), identity.Credentials{
		Email: "ana@escola.didax", Password: "errada",
	})
	if err == nil {
		t.Fatal("esperava erro")
	}
	if strings.Contains(strings.ToLower(err.Error()), "senha") && strings.Contains(err.Error(), "ana@") {
		t.Errorf("mensagem vazou detalhe: %v", err)
	}
}

func TestRefreshConcurrentTabsWithinGraceKeepSession(t *testing.T) {
	// M9: duas abas renovando com o mesmo cookie quase juntas. A segunda
	// chegava com o token já rotacionado, era tratada como roubo e todas as
	// abas caíam.
	svc, _, clock := newService(t)
	mustCreate(t, svc, userAna())
	first, err := svc.Login(context.Background(), identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"})
	if err != nil {
		t.Fatal(err)
	}
	tabA, err := svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	clock.T = clock.T.Add(2 * time.Second)
	tabB, err := svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatalf("segunda aba dentro da tolerância deveria renovar: %v", err)
	}
	for name, sess := range map[string]*identity.Session{"aba A": tabA, "aba B": tabB} {
		if _, err := svc.Refresh(context.Background(), sess.RefreshToken); err != nil {
			t.Errorf("%s perdeu a sessão: %v", name, err)
		}
	}
}

func TestRefreshNoGraceAfterUserDisabled(t *testing.T) {
	// A tolerância de M9 não pode reabrir a sessão de quem foi desativado pelo
	// backoffice (BO-08) entre a rotação e a segunda aba.
	svc, _, clock := newService(t)
	mustCreate(t, svc, userAna())
	ctx := context.Background()
	first, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, first.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetUserStatus(ctx, first.User.ID, domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	clock.T = clock.T.Add(2 * time.Second)
	if _, err := svc.Refresh(ctx, first.RefreshToken); !identity.IsUnauthorized(err) {
		t.Fatalf("conta desativada renovou dentro da tolerância: err=%v", err)
	}
}

func TestRefreshNoGraceAfterLogout(t *testing.T) {
	// A tolerância vale só para rotação: logout não pode ser desfeito por uma
	// aba que reapresenta o token logo em seguida.
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())
	first, err := svc.Login(context.Background(), identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Refresh(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), second.RefreshToken, ""); err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"token rotacionado": first.RefreshToken, "token atual": second.RefreshToken} {
		if _, err := svc.Refresh(context.Background(), token); err == nil {
			t.Errorf("%s renovou depois do logout", name)
		}
	}
}

// fakeDisplayNames é o nome de exibição das configurações, por usuário.
type fakeDisplayNames struct {
	names map[string]string
	err   error
}

func (f fakeDisplayNames) DisplayName(_ context.Context, _, userID string) (string, error) {
	return f.names[userID], f.err
}

func (f fakeDisplayNames) DisplayNames(_ context.Context, _ string) (map[string]string, error) {
	return f.names, f.err
}

// O nome que o usuário escolheu nas configurações vai na sessão (token e
// usuário da resposta), no login e no refresh; sem configuração, ou com
// falha ao lê-la, vale o nome do cadastro.
func TestSessionUsesDisplayNameFromSettings(t *testing.T) {
	svc, pub, clock := newService(t)
	mustCreate(t, svc, userAna())
	mustCreate(t, svc, userCoord())
	svc.WithDisplayNames(fakeDisplayNames{names: map[string]string{"usr_ana": "John"}})
	ctx := context.Background()

	sess, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := edjwt.Verify(pub, sess.AccessToken, edjwt.Expected{Issuer: "didax", Audience: "didax-api", Now: clock.Now()})
	// O token e o nome de exibição levam o escolhido; o usuário mantém o
	// nome cadastrado no backoffice (perfil, perto do "Sair").
	if err != nil || claims.Name != "John" || sess.DisplayName != "John" || sess.User.Name != "Prof. Ana Silva" {
		t.Fatalf("login: token %q, exibição %q, cadastro %q, err %v", claims.Name, sess.DisplayName, sess.User.Name, err)
	}
	again, err := svc.Refresh(ctx, sess.RefreshToken)
	if err != nil || again.DisplayName != "John" || again.User.Name != "Prof. Ana Silva" {
		t.Fatalf("refresh: %+v %v", again, err)
	}
	other, err := svc.Login(ctx, identity.Credentials{Email: "celia@escola.didax", Password: "Didax!demo"})
	if err != nil || other.DisplayName != "Coord. Célia" || other.User.Name != "Coord. Célia" {
		t.Fatalf("sem nome de exibição: %+v %v", other, err)
	}

	svc.WithDisplayNames(fakeDisplayNames{err: lessonplan.Internal("fora do ar", nil)})
	fallback, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"})
	if err != nil || fallback.DisplayName != "Prof. Ana Silva" {
		t.Fatalf("falha nas configurações: %+v %v", fallback, err)
	}
}
