package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/services/identity/internal/token"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

const pw = "Senha-forte-1"

type env struct {
	svc    *Service
	repo   *store.Repo
	clock  *sys.FixedClock
	hasher *token.Hasher
	school string
}

func newEnv(t *testing.T) env {
	t.Helper()
	repo := store.New(mongotest.Database(t))
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clock := sys.NewFixedClock(t0)
	hasher := token.NewHasher(4) // custo mínimo nos testes; o custo real é testado em internal/token
	issuer := token.NewIssuer(priv, "didax", "didax-api", 15*time.Minute, clock, sys.ObjectIDGen{})
	svc := New(repo, issuer, hasher, clock, Config{RefreshTTL: 168 * time.Hour, InviteTTL: 336 * time.Hour, AppBaseURL: "https://app.didax.test"})
	return env{svc: svc, repo: repo, clock: clock, hasher: hasher, school: bson.NewObjectID().Hex()}
}

func (e env) user(t *testing.T, name, email, username string, active bool) domain.User {
	t.Helper()
	hash, err := e.hasher.Hash(pw)
	if err != nil {
		t.Fatal(err)
	}
	u, err := e.repo.CreateUser(context.Background(), domain.User{
		Name: name, Email: email, Username: username, PasswordHash: hash, IsActive: active, CreatedAt: t0, UpdatedAt: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func (e env) member(t *testing.T, userID, schoolID string, role reqctx.Role, status domain.Status) {
	t.Helper()
	if _, err := e.repo.InsertMembership(context.Background(), domain.Membership{UserID: userID, SchoolID: schoolID, Role: role, Status: status, UpdatedAt: t0}); err != nil {
		t.Fatal(err)
	}
}

func (e env) login(t *testing.T, login, password string) (Auth, error) {
	t.Helper()
	return e.svc.Login(context.Background(), LoginInput{Login: login, Password: password, UserAgent: "teste"})
}

func message(err error) string {
	e, _ := errs.As(err)
	if e == nil {
		return ""
	}
	return e.Message
}

// AC-20.
func TestIntegrationAC20Login(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	other1, other2 := bson.NewObjectID().Hex(), bson.NewObjectID().Hex()
	e.member(t, ana.ID, e.school, reqctx.RoleTeacher, domain.StatusActive)
	e.member(t, ana.ID, other1, reqctx.RoleCoordinator, domain.StatusInvited)
	e.member(t, ana.ID, other2, reqctx.RoleTeacher, domain.StatusSuspended)

	a, err := e.login(t, "ana@escola.com", pw)
	if err != nil {
		t.Fatal(err)
	}
	rc, err := e.svc.Authenticate(context.Background(), a.AccessToken)
	if err != nil || rc.UserID != ana.ID {
		t.Fatalf("access token: %+v %v", rc, err)
	}
	if !token.ValidOpaque(a.RefreshToken) || !a.RefreshExpiresAt.Equal(t0.Add(168*time.Hour)) || !a.AccessExpiresAt.Equal(t0.Add(15*time.Minute)) {
		t.Fatalf("tokens: %+v", a)
	}
	if a.User.PasswordHash != "" || a.User.Username != "ana.lima" {
		t.Fatalf("usuário na resposta: %+v", a.User)
	}
	if len(a.Memberships) != 1 || a.Memberships[0].SchoolID != e.school || a.Memberships[0].Role != reqctx.RoleTeacher {
		t.Fatalf("só vínculos ativos: %+v", a.Memberships)
	}
	sess, err := e.repo.SessionByHash(context.Background(), token.HashOpaque(a.RefreshToken))
	if err != nil || sess.UserID != ana.ID || sess.UserAgent != "teste" {
		t.Fatalf("sessão: %+v %v", sess, err)
	}
	got, _ := e.repo.UserByID(context.Background(), ana.ID)
	if !got.LastLoginAt.Equal(t0) {
		t.Fatalf("lastLoginAt: %v", got.LastLoginAt)
	}
}

// AC-37: pelo usuário, pelo usuário em maiúsculas e pelo e-mail em maiúsculas.
func TestIntegrationAC37LoginByUsernameOrEmail(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	for _, login := range []string{"ana.lima", "Ana.Lima", "  ANA@Escola.com "} {
		a, err := e.login(t, login, pw)
		if err != nil || a.User.ID != ana.ID || a.User.Username != "ana.lima" {
			t.Errorf("%q: %+v %v", login, a.User, err)
		}
	}
}

// AC-21: login inexistente e senha errada dão a mesma resposta.
func TestIntegrationAC21SameAnswer(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	cases := map[string][2]string{
		"e-mail inexistente":        {"nao@escola.com", pw},
		"usuário inexistente":       {"nao.existe", pw},
		"usuário fora do formato":   {"ana lima", pw},
		"senha errada pelo e-mail":  {"ana@escola.com", "errada-errada"},
		"senha errada pelo usuário": {"ana.lima", "errada-errada"},
		"senha vazia":               {"ana.lima", ""},
		"login vazio":               {"  ", pw},
	}
	for name, c := range cases {
		_, err := e.login(t, c[0], c[1])
		if !errs.Is(err, errs.Unauthenticated) || message(err) != msgBadLogin {
			t.Errorf("%s: %v", name, err)
		}
	}
	got, _ := e.repo.UserByID(context.Background(), ana.ID)
	if got.FailedLogins != 2 { // só as duas senhas erradas de conta existente contam
		t.Fatalf("falhas contadas: %d", got.FailedLogins)
	}
}

// Usuário sem senha (convite não aceito) recebe o mesmo 401.
func TestIntegrationLoginWithoutPassword(t *testing.T) {
	e := newEnv(t)
	if _, err := e.repo.CreateUser(context.Background(), domain.User{Name: "Nova", Email: "nova@x.io", Username: "nova", IsActive: true, CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.login(t, "nova@x.io", ""); message(err) != msgBadLogin {
		t.Fatalf("sem senha, vazia: %v", err)
	}
	if _, err := e.login(t, "nova@x.io", "qualquer-coisa"); message(err) != msgBadLogin {
		t.Fatalf("sem senha: %v", err)
	}
}

// AC-22: 10 erradas, a 11ª certa → 429; 15 min depois entra e zera.
func TestIntegrationAC22Lockout(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	for i := 1; i <= 10; i++ {
		login := "ana.lima"
		if i%2 == 0 {
			login = "ana@escola.com" // e-mail e usuário somam no mesmo contador
		}
		if _, err := e.login(t, login, "errada-errada"); !errs.Is(err, errs.Unauthenticated) {
			t.Fatalf("tentativa %d: %v", i, err)
		}
	}
	_, err := e.login(t, "ana.lima", pw)
	ee, _ := errs.As(err)
	if ee == nil || ee.Kind != errs.RateLimited || ee.RetryAfter != 15*time.Minute {
		t.Fatalf("11ª com a senha certa: %v", err)
	}
	e.clock.Advance(14 * time.Minute)
	if _, err := e.login(t, "ana.lima", pw); !errs.Is(err, errs.RateLimited) {
		t.Fatalf("aos 14 min: %v", err)
	}
	e.clock.Advance(time.Minute)
	if _, err := e.login(t, "ana.lima", pw); err != nil {
		t.Fatalf("aos 15 min: %v", err)
	}
	got, _ := e.repo.UserByID(context.Background(), ana.ID)
	if got.FailedLogins != 0 || !got.LockedUntil.IsZero() {
		t.Fatalf("depois de entrar: %+v", got)
	}
}

// AC-23 e FR-14: rotação, corrida de abas e reuso.
func TestIntegrationAC23Refresh(t *testing.T) {
	e := newEnv(t)
	e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	ctx := context.Background()
	first, _ := e.login(t, "ana.lima", pw)

	e.clock.Advance(time.Minute)
	second, err := e.svc.Refresh(ctx, first.RefreshToken, "teste")
	if err != nil || second.RefreshToken == first.RefreshToken || second.AccessToken == "" {
		t.Fatalf("1º refresh: %v", err)
	}
	// Corrida de abas: o mesmo token de novo em menos de 10 s → 401, sem revogar nada.
	e.clock.Advance(5 * time.Second)
	if _, err := e.svc.Refresh(ctx, first.RefreshToken, "teste"); message(err) != msgSession {
		t.Fatalf("reuso na janela: %v", err)
	}
	third, err := e.svc.Refresh(ctx, second.RefreshToken, "teste")
	if err != nil {
		t.Fatalf("a sessão nova deveria continuar valendo: %v", err)
	}
	// Reuso depois da janela → 401 e todas as sessões caem.
	e.clock.Advance(time.Hour)
	if _, err := e.svc.Refresh(ctx, first.RefreshToken, "teste"); message(err) != msgSession {
		t.Fatalf("reuso fora da janela: %v", err)
	}
	if _, err := e.svc.Refresh(ctx, third.RefreshToken, "teste"); message(err) != msgSession {
		t.Fatalf("depois do ataque, a sessão mais nova também deveria cair: %v", err)
	}
}

func TestIntegrationRefreshInvalid(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	ctx := context.Background()
	raw, _, _ := token.NewOpaque()
	for name, tok := range map[string]string{"vazio": "", "lixo": "abc", "desconhecido": raw} {
		if _, err := e.svc.Refresh(ctx, tok, ""); message(err) != msgSession {
			t.Errorf("%s: %v", name, err)
		}
	}
	a, _ := e.login(t, "ana.lima", pw)
	e.clock.Advance(169 * time.Hour)
	if _, err := e.svc.Refresh(ctx, a.RefreshToken, ""); message(err) != msgSession {
		t.Fatalf("expirado: %v", err)
	}
	// Usuário desativado: refresh recusado e a sessão revogada.
	e.clock.Set(t0)
	b, _ := e.login(t, "ana.lima", pw)
	if err := e.repo.SetActive(ctx, ana.ID, false, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Refresh(ctx, b.RefreshToken, ""); message(err) != msgSession {
		t.Fatalf("desativado: %v", err)
	}
	sess, _ := e.repo.SessionByHash(ctx, token.HashOpaque(b.RefreshToken))
	if sess.RevokedAt.IsZero() {
		t.Fatal("a sessão do desativado deveria ser revogada")
	}
}

func TestIntegrationLogout(t *testing.T) {
	e := newEnv(t)
	e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	ctx := context.Background()
	a, _ := e.login(t, "ana.lima", pw)
	if err := e.svc.Logout(ctx, a.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Refresh(ctx, a.RefreshToken, ""); message(err) != msgSession {
		t.Fatalf("refresh depois do logout: %v", err)
	}
	raw, _, _ := token.NewOpaque()
	for _, tok := range []string{"", "lixo", raw, a.RefreshToken} {
		if err := e.svc.Logout(ctx, tok); err != nil {
			t.Errorf("logout com %q: %v", tok, err)
		}
	}
}

// AC-32 e FR-10.
func TestIntegrationAC32InactiveUser(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	ctx := context.Background()
	a, _ := e.login(t, "ana.lima", pw)
	if err := e.repo.SetActive(ctx, ana.ID, false, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := e.login(t, "ana.lima", pw); !errs.Is(err, errs.Forbidden) || message(err) != msgDisabled {
		t.Fatalf("senha certa: %v", err)
	}
	if _, err := e.login(t, "ana.lima", "errada-errada"); message(err) != msgBadLogin {
		t.Fatalf("senha errada: %v", err)
	}
	if _, err := e.svc.Authenticate(ctx, a.AccessToken); !errs.Is(err, errs.Unauthenticated) {
		t.Fatalf("token emitido antes de desativar: %v", err)
	}
}

// BR-35: a flag de platform admin vem do banco, não do token.
func TestIntegrationAuthenticateReadsDatabase(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	ctx := context.Background()
	a, _ := e.login(t, "ana.lima", pw)
	_ = e.repo.SetPlatformAdmin(ctx, ana.ID, true, t0)
	if rc, err := e.svc.Authenticate(ctx, a.AccessToken); err != nil || !rc.IsPlatformAdmin {
		t.Fatalf("flag ligada depois do token: %+v %v", rc, err)
	}
	b, _ := e.login(t, "ana.lima", pw) // token com adm=true
	_ = e.repo.SetPlatformAdmin(ctx, ana.ID, false, t0)
	if rc, err := e.svc.Authenticate(ctx, b.AccessToken); err != nil || rc.IsPlatformAdmin {
		t.Fatalf("flag desligada vale na hora: %+v %v", rc, err)
	}
	if _, err := e.svc.Authenticate(ctx, "lixo"); !errs.Is(err, errs.Unauthenticated) {
		t.Fatalf("token inválido: %v", err)
	}
}

func TestIntegrationMeAndSelectSchool(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	suspended := bson.NewObjectID().Hex()
	e.member(t, ana.ID, e.school, reqctx.RoleCoordinator, domain.StatusActive)
	e.member(t, ana.ID, suspended, reqctx.RoleTeacher, domain.StatusSuspended)
	ctx := context.Background()

	u, ms, err := e.svc.Me(ctx, ana.ID)
	if err != nil || u.PasswordHash != "" || u.Username != "ana.lima" || len(ms) != 1 {
		t.Fatalf("me: %+v %+v %v", u, ms, err)
	}
	if _, _, err := e.svc.Me(ctx, bson.NewObjectID().Hex()); !errs.Is(err, errs.Unauthenticated) {
		t.Fatalf("me de usuário apagado: %v", err)
	}
	if role, err := e.svc.SelectSchool(ctx, ana.ID, e.school); err != nil || role != reqctx.RoleCoordinator {
		t.Fatalf("escola ativa: %q %v", role, err)
	}
	if _, err := e.svc.SelectSchool(ctx, ana.ID, suspended); !errs.Is(err, errs.Forbidden) {
		t.Fatalf("suspenso: %v", err)
	}
	if _, err := e.svc.SelectSchool(ctx, ana.ID, "x"); !errs.Is(err, errs.Invalid) {
		t.Fatalf("mal formado: %v", err)
	}
}

func TestIntegrationChangePassword(t *testing.T) {
	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	ctx := context.Background()
	here, _ := e.login(t, "ana.lima", pw)
	elsewhere, _ := e.login(t, "ana.lima", pw)

	err := e.svc.ChangePassword(ctx, ChangePasswordInput{UserID: ana.ID, CurrentPassword: "errada-errada", NewPassword: "Outra-senha-2", RefreshToken: here.RefreshToken})
	if ee, _ := errs.As(err); ee == nil || ee.Kind != errs.Invalid || ee.Details[0].Field != "currentPassword" {
		t.Fatalf("senha atual errada: %v", err)
	}
	if got, _ := e.repo.UserByID(ctx, ana.ID); got.FailedLogins != 1 {
		t.Fatal("senha atual errada deveria contar para o bloqueio")
	}
	for weak, field := range map[string]string{"curta": "newPassword", "ana.lima": "newPassword"} {
		err := e.svc.ChangePassword(ctx, ChangePasswordInput{UserID: ana.ID, CurrentPassword: pw, NewPassword: weak})
		if ee, _ := errs.As(err); ee == nil || ee.Details[0].Field != field {
			t.Errorf("senha nova %q: %v", weak, err)
		}
	}
	e.clock.Advance(time.Minute)
	if err := e.svc.ChangePassword(ctx, ChangePasswordInput{UserID: ana.ID, CurrentPassword: pw, NewPassword: "Outra-senha-2", RefreshToken: here.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.login(t, "ana.lima", pw); message(err) != msgBadLogin {
		t.Fatalf("senha antiga ainda entra: %v", err)
	}
	if _, err := e.login(t, "ana.lima", "Outra-senha-2"); err != nil {
		t.Fatalf("senha nova: %v", err)
	}
	if _, err := e.svc.Refresh(ctx, elsewhere.RefreshToken, ""); message(err) != msgSession {
		t.Fatalf("a outra sessão deveria cair: %v", err)
	}
	if _, err := e.svc.Refresh(ctx, here.RefreshToken, ""); err != nil {
		t.Fatalf("a sessão atual deveria ficar: %v", err)
	}
	got, _ := e.repo.UserByID(ctx, ana.ID)
	if !got.PasswordChangedAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("passwordChangedAt: %v", got.PasswordChangedAt)
	}
}

// AC-34 (casos de uso): nenhum log com senha, token ou e-mail completo.
func TestIntegrationAC34LogsHaveNoSecrets(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(prev)

	e := newEnv(t)
	ana := e.user(t, "Ana Lima", "tonarruda@escola.com", "ana.lima", true)
	ctx := context.Background()
	_, _ = e.login(t, "tonarruda@escola.com", "errada-errada")
	_, _ = e.login(t, "nao@escola.com", pw)
	a, _ := e.login(t, "ana.lima", pw)
	b, _ := e.svc.Refresh(ctx, a.RefreshToken, "")
	e.clock.Advance(time.Hour)
	_, _ = e.svc.Refresh(ctx, a.RefreshToken, "") // reuso: loga aviso
	_ = e.svc.ChangePassword(ctx, ChangePasswordInput{UserID: ana.ID, CurrentPassword: pw, NewPassword: "Outra-senha-2"})

	logs := buf.String()
	if !strings.Contains(logs, "login recusado") || !strings.Contains(logs, "refresh reutilizado") || !strings.Contains(logs, "senha trocada") {
		t.Fatalf("logs esperados ausentes:\n%s", logs)
	}
	for _, secret := range []string{pw, "errada-errada", "Outra-senha-2", "tonarruda@escola.com", "nao@escola.com",
		a.RefreshToken, a.AccessToken, b.RefreshToken, b.AccessToken} {
		if secret != "" && strings.Contains(logs, secret) {
			t.Errorf("log vazou %q", secret)
		}
	}
	if !strings.Contains(logs, "t***@escola.com") {
		t.Error("e-mail deveria aparecer mascarado")
	}
}

// AC-21 (tempo): com custo real de bcrypt, login inexistente gasta o mesmo que senha
// errada. Sem a comparação fictícia, o inexistente seria quase instantâneo.
func TestIntegrationAC21SameTime(t *testing.T) {
	e := newEnv(t)
	e.hasher = token.NewHasher(10)
	e.svc.hasher = e.hasher
	e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	measure := func(login, password string) time.Duration {
		best := time.Hour
		for range 3 {
			start := time.Now()
			_, _ = e.login(t, login, password)
			if d := time.Since(start); d < best {
				best = d
			}
		}
		return best
	}
	_ = measure("nao@escola.com", pw) // aquece a comparação fictícia
	wrong := measure("ana@escola.com", "errada-errada")
	missing := measure("nao@escola.com", pw)
	badFormat := measure("ana lima", pw)
	for name, d := range map[string]time.Duration{"inexistente": missing, "fora do formato": badFormat} {
		if d < wrong/3 {
			t.Errorf("%s: %v contra %v da senha errada: o tempo revela que a conta não existe", name, d, wrong)
		}
	}
}
