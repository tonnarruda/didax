package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func reason(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	e, ok := errs.As(err)
	if !ok {
		t.Fatalf("erro sem Kind: %v", err)
	}
	if e.Kind != errs.Invalid {
		return e.Kind.String()
	}
	return e.Details[0].Field + ":" + e.Details[0].Reason
}

// --- e-mail, nome, senha, login (FR-07..FR-09, FR-11) ---------------------------------

func TestNormalizeEmail(t *testing.T) {
	ok := map[string]string{
		"  Ana.Lima@Escola.COM.br ": "ana.lima@escola.com.br",
		"t@x.io":                    "t@x.io",
	}
	for in, want := range ok {
		got, err := NormalizeEmail(in)
		if err != nil || got != want {
			t.Errorf("%q → %q %v, quero %q", in, got, err, want)
		}
	}
	bad := map[string]string{
		"":                                 "email:required",
		"   ":                              "email:required",
		"ana.lima":                         "email:invalid",
		"@escola.com":                      "email:invalid",
		"ana@":                             "email:invalid",
		"ana@escola":                       "email:invalid",
		"ana@@escola.com":                  "email:invalid",
		"ana@.escola.com":                  "email:invalid",
		"ana@escola.com.":                  "email:invalid",
		"ana lima@escola.com":              "email:invalid",
		strings.Repeat("a", 250) + "@x.io": "email:too_long",
	}
	for in, want := range bad {
		if _, err := NormalizeEmail(in); reason(t, err) != want {
			t.Errorf("%q: %q, quero %q", in, reason(t, err), want)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	if got, err := NormalizeName("  Ana   Beatriz\tLima "); err != nil || got != "Ana Beatriz Lima" {
		t.Fatalf("%q %v", got, err)
	}
	for in, want := range map[string]string{
		"":                       "name:required",
		"A":                      "name:too_short",
		strings.Repeat("á", 121): "name:too_long",
	} {
		if _, err := NormalizeName(in); reason(t, err) != want {
			t.Errorf("%q: %q, quero %q", in, reason(t, err), want)
		}
	}
	if _, err := NormalizeName(strings.Repeat("á", 120)); err != nil {
		t.Errorf("120 runas deveria passar: %v", err)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("password", "Senha-forte-1", "ana@x.io", "ana.lima"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ pw, want string }{
		{"", "password:required"},
		{"curta", "password:too_short"},
		{"        ", "password:invalid"},
		{strings.Repeat("a", 73), "password:too_long"},
		{strings.Repeat("é", 37), "password:too_long"}, // 74 bytes: o limite do bcrypt é em bytes
		{"ANA@X.IO", "password:same_as_login"},
		{"Ana.Lima", "password:same_as_login"},
	} {
		if got := reason(t, ValidatePassword("password", c.pw, "ana@x.io", "ana.lima")); got != c.want {
			t.Errorf("%q: %q, quero %q", c.pw, got, c.want)
		}
	}
	if got := reason(t, ValidatePassword("newPassword", "x", "", "")); got != "newPassword:too_short" {
		t.Errorf("campo: %q", got)
	}
}

func TestParseLogin(t *testing.T) {
	for in, want := range map[string]struct {
		login string
		kind  LoginKind
	}{
		" Ana.Lima ":     {"ana.lima", LoginByUsername},
		"ANA@Escola.com": {"ana@escola.com", LoginByEmail},
		"maria.silva2":   {"maria.silva2", LoginByUsername},
	} {
		got, kind, ok := ParseLogin(in)
		if !ok || got != want.login || kind != want.kind {
			t.Errorf("%q → %q %v %v", in, got, kind, ok)
		}
	}
	if _, _, ok := ParseLogin("   "); ok {
		t.Error("login vazio deveria ser recusado")
	}
}

func TestMaskEmail(t *testing.T) {
	for in, want := range map[string]string{
		"tonarruda@educbank.com.br": "t***@educbank.com.br",
		"á@x.io":                    "á***@x.io",
		"sem-arroba":                "***",
		"@x.io":                     "***",
		"":                          "***",
	} {
		if got := MaskEmail(in); got != want {
			t.Errorf("%q → %q, quero %q", in, got, want)
		}
	}
}

// --- nome de usuário (FR-29, AC-38) ----------------------------------------------------

func TestUsernameFromName(t *testing.T) {
	for in, want := range map[string]string{
		"Ana Beatriz Souza Lima":         "ana.lima",
		"Ana Lima":                       "ana.lima",
		"Maria da Silva":                 "maria.silva",
		"José dos Santos e":              "jose.santos", // partícula no fim não conta
		"Prof. Célia":                    "celia",
		"Prof Célia":                     "prof.celia", // título só conta com ponto
		"Dra. Ana Paula Gonçalves":       "ana.goncalves",
		"Célia":                          "celia",
		"Li":                             "li",
		"João D'Ávila":                   "joao.davila",
		"  ":                             "",
		"!!! ???":                        "",
		"Ana " + strings.Repeat("b", 80): "ana." + strings.Repeat("b", 56),
	} {
		if got := UsernameFromName(in); got != want {
			t.Errorf("%q → %q, quero %q", in, got, want)
		}
	}
}

func TestUsernameCandidate(t *testing.T) {
	for _, c := range []struct {
		base string
		i    int
		want string
	}{
		{"ana.lima", 1, "ana.lima"}, {"ana.lima", 2, "ana.lima2"}, {"ana.lima", 10, "ana.lima10"},
		{"li", 1, "li01"}, {"li", 2, "li02"}, {"ana", 1, "ana"}, {"ana.lima", 0, "ana.lima"},
	} {
		if got := UsernameCandidate(c.base, c.i); got != c.want {
			t.Errorf("(%q,%d) → %q, quero %q", c.base, c.i, got, c.want)
		}
	}
}

// AC-38 no domínio: homônimos de escolas diferentes ganham sufixo.
func TestPickUsername(t *testing.T) {
	used := map[string]bool{}
	pick := func(name string) string {
		t.Helper()
		u, err := PickUsername(name, func(c string) (bool, error) { return used[c], nil })
		if err != nil {
			t.Fatal(err)
		}
		used[u] = true
		return u
	}
	got := []string{
		pick("Ana Beatriz Souza Lima"), pick("Ana Lima"), pick("Maria da Silva"), pick("Prof. Célia"), pick("Li"), pick("Li"),
	}
	if strings.Join(got, " ") != "ana.lima ana.lima2 maria.silva celia li01 li02" {
		t.Fatalf("usuários = %v", got)
	}
	for _, u := range got {
		if !ValidUsername(u) || strings.Contains(u, "@") {
			t.Errorf("%q fora do formato", u)
		}
	}
}

func TestPickUsernameErrors(t *testing.T) {
	if _, err := PickUsername("???", func(string) (bool, error) { return false, nil }); reason(t, err) != "name:no_username" {
		t.Errorf("nome sem letras: %v", err)
	}
	boom := errors.New("mongo fora")
	if _, err := PickUsername("Ana Lima", func(string) (bool, error) { return false, boom }); !errors.Is(err, boom) {
		t.Errorf("erro do banco: %v", err)
	}
	if _, err := PickUsername("Ana Lima", func(string) (bool, error) { return true, nil }); !errs.Is(err, errs.Conflict) {
		t.Errorf("todos ocupados: %v", err)
	}
}

func TestValidUsername(t *testing.T) {
	for s, want := range map[string]bool{
		"ana.lima": true, "ana.lima2": true, "li01": true, "celia": true,
		"an": false, "ana..lima": false, ".ana": false, "ana.": false, "Ana.Lima": false,
		"ana@lima": false, "ana lima": false, strings.Repeat("a", 65): false,
	} {
		if got := ValidUsername(s); got != want {
			t.Errorf("%q: %v, quero %v", s, got, want)
		}
	}
}

// --- vínculo e permissões (FR-21..FR-27, FR-31, FR-32, D-16) --------------------------

var (
	admin = Actor{UserID: "a", Role: reqctx.RoleSchoolAdmin}
	coord = Actor{UserID: "c", Role: reqctx.RoleCoordinator}
	prof  = Actor{UserID: "p", Role: reqctx.RoleTeacher}
	ops   = Actor{UserID: "o", IsPlatformAdmin: true}
)

// D-16 / AC-30 / AC-39 no domínio.
func TestCanInvite(t *testing.T) {
	cases := []struct {
		actor Actor
		role  reqctx.Role
		want  string
	}{
		{ops, reqctx.RoleSchoolAdmin, ""}, {ops, reqctx.RoleCoordinator, ""}, {ops, reqctx.RoleTeacher, ""},
		{admin, reqctx.RoleTeacher, ""}, {coord, reqctx.RoleTeacher, ""},
		{admin, reqctx.RoleCoordinator, "Forbidden"}, {admin, reqctx.RoleSchoolAdmin, "Forbidden"},
		{coord, reqctx.RoleCoordinator, "Forbidden"}, {prof, reqctx.RoleTeacher, "Forbidden"},
		{ops, reqctx.RolePlatformAdmin, "role:not_allowed"}, {ops, "STUDENT", "role:not_allowed"},
		{admin, "", "role:not_allowed"},
	}
	for _, c := range cases {
		if got := reason(t, CanInvite(c.actor, c.role)); got != c.want {
			t.Errorf("%+v convida %q: %q, quero %q", c.actor, c.role, got, c.want)
		}
	}
}

func TestInviteVisibilityAndListing(t *testing.T) {
	for _, c := range []struct {
		actor Actor
		role  reqctx.Role
		want  bool
	}{
		{ops, reqctx.RoleSchoolAdmin, true}, {admin, reqctx.RoleCoordinator, true}, {coord, reqctx.RoleTeacher, true},
		{coord, reqctx.RoleCoordinator, false}, {coord, reqctx.RoleSchoolAdmin, false}, {prof, reqctx.RoleTeacher, false},
	} {
		if got := InviteVisibleTo(c.actor, c.role); got != c.want {
			t.Errorf("%+v vê convite %q: %v", c.actor, c.role, got)
		}
	}
	if !CanListMembers(ops) || !CanListMembers(admin) || !CanListMembers(coord) || CanListMembers(prof) {
		t.Error("CanListMembers errado")
	}
}

func ptrRole(r reqctx.Role) *reqctx.Role { return &r }
func ptrStatus(s Status) *Status         { return &s }

func TestCanChangeMember(t *testing.T) {
	teacher := Membership{UserID: "t", Role: reqctx.RoleTeacher, Status: StatusActive}
	otherAdmin := Membership{UserID: "a2", Role: reqctx.RoleSchoolAdmin, Status: StatusActive}
	self := Membership{UserID: "a", Role: reqctx.RoleSchoolAdmin, Status: StatusActive}
	suspend := MemberChange{Status: ptrStatus(StatusSuspended)}
	cases := []struct {
		name   string
		actor  Actor
		target Membership
		ch     MemberChange
		want   string
	}{
		{"admin suspende professor", admin, teacher, suspend, ""},
		{"admin torna professor coordenador", admin, teacher, MemberChange{Role: ptrRole(reqctx.RoleCoordinator)}, ""},
		{"admin altera a si", admin, self, suspend, "Forbidden"},
		{"admin altera outro admin", admin, otherAdmin, suspend, "Forbidden"},
		{"admin promove a admin", admin, teacher, MemberChange{Role: ptrRole(reqctx.RoleSchoolAdmin)}, "Forbidden"},
		{"coordenador altera", coord, teacher, suspend, "Forbidden"},
		{"professor altera", prof, teacher, suspend, "Forbidden"},
		{"backoffice suspende admin", ops, otherAdmin, suspend, ""},
		{"backoffice promove a admin", ops, teacher, MemberChange{Role: ptrRole(reqctx.RoleSchoolAdmin)}, ""},
		{"papel inválido", ops, teacher, MemberChange{Role: ptrRole(reqctx.RolePlatformAdmin)}, "role:not_allowed"},
		{"pedido vazio", admin, teacher, MemberChange{}, "body:required"},
	}
	for _, c := range cases {
		if got := reason(t, CanChangeMember(c.actor, c.target, c.ch)); got != c.want {
			t.Errorf("%s: %q, quero %q", c.name, got, c.want)
		}
	}
	// A recusa de "alterar a si" precisa vir da regra do próprio vínculo, não da regra
	// de vínculo de admin, que também recusaria: hoje uma cobre a outra.
	err := CanChangeMember(admin, self, suspend)
	if e, _ := errs.As(err); e == nil || !strings.Contains(e.Message, "próprio vínculo") {
		t.Fatalf("alterar a si recusado pela regra errada: %v", err)
	}
}

func TestMembershipTransitions(t *testing.T) {
	m := Membership{Status: StatusInvited}
	if err := m.SetStatus(StatusSuspended, t0); !errs.Is(err, errs.Conflict) {
		t.Fatalf("suspender convidado: %v", err)
	}
	if err := m.Activate(t0); err != nil || m.Status != StatusActive || !m.ActivatedAt.Equal(t0) {
		t.Fatalf("ativar: %v %+v", err, m)
	}
	if err := m.Activate(t0); !errs.Is(err, errs.Conflict) {
		t.Fatalf("ativar de novo: %v", err)
	}
	t1 := t0.Add(time.Hour)
	if err := m.SetStatus(StatusSuspended, t1); err != nil || m.Status != StatusSuspended || !m.SuspendedAt.Equal(t1) {
		t.Fatalf("suspender: %v %+v", err, m)
	}
	if err := m.SetStatus(StatusSuspended, t1.Add(time.Hour)); err != nil || !m.SuspendedAt.Equal(t1) {
		t.Fatalf("suspender de novo não muda nada: %v %+v", err, m)
	}
	if err := m.SetStatus(StatusActive, t1); err != nil || m.Status != StatusActive {
		t.Fatalf("reativar: %v", err)
	}
	for _, s := range []Status{StatusInvited, "BANIDO"} {
		if got := reason(t, m.SetStatus(s, t1)); got != "status:not_allowed" {
			t.Errorf("status %q: %q", s, got)
		}
	}
}

func TestPlanInvite(t *testing.T) {
	if p, err := PlanInvite(nil); err != nil || p != InviteNewMembership {
		t.Fatalf("sem vínculo: %v %v", p, err)
	}
	if p, err := PlanInvite(&Membership{Status: StatusInvited}); err != nil || p != InviteReuseMembership {
		t.Fatalf("convidado: %v %v", p, err)
	}
	for _, s := range []Status{StatusActive, StatusSuspended} {
		if _, err := PlanInvite(&Membership{Status: s}); !errs.Is(err, errs.Conflict) {
			t.Errorf("%s: %v", s, err)
		}
	}
	if !StatusActive.Valid() || Status("X").Valid() || IsSchoolRole(reqctx.RolePlatformAdmin) {
		t.Error("Valid/IsSchoolRole errados")
	}
}

// --- convite, sessão, bloqueio --------------------------------------------------------

func TestInviteUsable(t *testing.T) {
	inv := Invite{ExpiresAt: t0.Add(time.Hour)}
	if !inv.Usable(t0) || inv.Usable(t0.Add(time.Hour)) || inv.Usable(t0.Add(2*time.Hour)) {
		t.Fatal("vencimento errado (o instante exato já não vale)")
	}
	used, revoked := inv, inv
	used.UsedAt, revoked.RevokedAt = t0, t0
	if used.Usable(t0) || revoked.Usable(t0) {
		t.Fatal("convite usado ou revogado continua valendo")
	}
	if !(User{PasswordHash: "h"}).HasPassword() || (User{}).HasPassword() {
		t.Fatal("HasPassword errado")
	}
}

// FR-14: corrida de abas dentro de 10 s; reuso depois disso é ataque.
func TestJudgeRefresh(t *testing.T) {
	s := Session{ExpiresAt: t0.Add(7 * 24 * time.Hour)}
	if JudgeRefresh(s, t0) != RefreshOK {
		t.Fatal("sessão válida")
	}
	if JudgeRefresh(s, s.ExpiresAt) != RefreshInvalid {
		t.Fatal("expirada no instante exato")
	}
	revoked := s
	revoked.RevokedAt = t0
	if JudgeRefresh(revoked, t0) != RefreshInvalid {
		t.Fatal("revogada")
	}
	rotated := s
	rotated.RotatedAt = t0
	for d, want := range map[time.Duration]RefreshVerdict{
		0: RefreshRace, 9*time.Second + 999*time.Millisecond: RefreshRace,
		RefreshReuseGrace: RefreshReuseAttack, time.Hour: RefreshReuseAttack,
	} {
		if got := JudgeRefresh(rotated, t0.Add(d)); got != want {
			t.Errorf("rotacionada há %v: %v, quero %v", d, got, want)
		}
	}
}

// FR-19: 10 falhas seguidas bloqueiam por 15 min e zeram o contador.
func TestLockout(t *testing.T) {
	failed, until := 0, time.Time{}
	for i := 1; i <= 9; i++ {
		failed, until = RegisterFailure(failed, t0)
		if failed != i || !until.IsZero() {
			t.Fatalf("falha %d: %d %v", i, failed, until)
		}
	}
	failed, until = RegisterFailure(failed, t0)
	if failed != 0 || !until.Equal(t0.Add(15*time.Minute)) {
		t.Fatalf("10ª falha: %d %v", failed, until)
	}
	for at, want := range map[time.Duration]time.Duration{
		0: 15 * time.Minute, 14 * time.Minute: time.Minute, 15 * time.Minute: 0, time.Hour: 0,
	} {
		if got := LockRemaining(until, t0.Add(at)); got != want {
			t.Errorf("aos %v: restam %v, quero %v", at, got, want)
		}
	}
	if LockRemaining(time.Time{}, t0) != 0 {
		t.Error("sem bloqueio")
	}
}
