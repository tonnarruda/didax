package identity_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SPEC-015 US-01, US-02: e-mail ou usuário, pelo menos um.
func TestUserValidateLoginIdentifiers(t *testing.T) {
	base := identity.User{ID: "stu_1", Name: "Ana", Role: lessonplan.RoleStudent, TenantID: "sch_a"}

	cases := []struct {
		name     string
		email    string
		username string
		ok       bool
	}{
		{"só e-mail", "ana@x.com", "", true},
		{"só usuário", "", "ana.souza.5a", true},
		{"os dois", "ana@x.com", "ana.souza", true},
		{"nenhum", "", "", false},
		{"e-mail sem @", "ana.x.com", "", false},
		{"usuário com @", "", "ana@5a", false},
		{"usuário curto", "", "an", false},
		{"usuário com espaço", "", "ana souza", false},
		{"usuário começando com ponto", "", ".ana", false},
		{"usuário longo", "", strings.Repeat("a", 65), false},
		{"usuário em maiúsculas é normalizado", "", "Ana.Souza", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := base
			u.Email, u.Username = tc.email, tc.username
			err := u.Validate()
			if tc.ok && err != nil {
				t.Fatalf("esperava válido: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("esperava inválido")
			}
		})
	}
}

// SPEC-015 US-03, US-04: status e quem pode entrar.
func TestUserStatusAndCanLogin(t *testing.T) {
	u := identity.User{ID: "u", Email: "a@b.c", Name: "A", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	if !u.CanLogin() {
		t.Fatal("status vazio (legado) deve contar como ativo")
	}
	for status, want := range map[identity.Status]bool{
		identity.StatusActive:   true,
		identity.StatusPending:  false,
		identity.StatusDisabled: false,
	} {
		u.Status = status
		if got := u.CanLogin(); got != want {
			t.Errorf("CanLogin(%s) = %v, quer %v", status, got, want)
		}
		if err := u.Validate(); err != nil {
			t.Errorf("status %s recusado: %v", status, err)
		}
	}
	u.Status = "banido"
	if err := u.Validate(); err == nil {
		t.Fatal("status desconhecido deveria falhar")
	}
}

func TestUserLoginPrefersEmail(t *testing.T) {
	u := identity.User{Email: " Ana@X.com ", Username: "ana.souza"}
	if u.Login() != "ana@x.com" {
		t.Errorf("Login = %q", u.Login())
	}
	u.Email = ""
	if u.Login() != "ana.souza" {
		t.Errorf("Login sem e-mail = %q", u.Login())
	}
}

func TestIsEmailLogin(t *testing.T) {
	if !identity.IsEmailLogin("a@b") || identity.IsEmailLogin("ana.souza") {
		t.Fatal("IsEmailLogin errado")
	}
}

// SPEC-015 US-07.
func TestValidatePassword(t *testing.T) {
	ok := []string{"12345678", "senha forte", "ããããããããã"}
	for _, p := range ok {
		if err := identity.ValidatePassword(p); err != nil {
			t.Errorf("%q recusada: %v", p, err)
		}
	}
	bad := []string{"", "        ", "1234567", strings.Repeat("a", 73), strings.Repeat("ç", 37)}
	for _, p := range bad {
		if err := identity.ValidatePassword(p); err == nil {
			t.Errorf("%q deveria ser recusada", p)
		}
	}
	if err := identity.ValidatePassword(strings.Repeat("a", 72)); err != nil {
		t.Errorf("72 bytes é o limite e deve passar: %v", err)
	}
}

// SPEC-015 IV-03 (estado), IV-02.
func TestInviteUsable(t *testing.T) {
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	inv := identity.Invite{ExpiresAt: now.Add(time.Hour)}
	if !inv.Usable(now) {
		t.Fatal("convite novo deveria ser utilizável")
	}
	if inv.Usable(now.Add(time.Hour)) {
		t.Fatal("no instante da expiração já não vale")
	}
	used := inv
	used.UsedAt = &now
	if used.Usable(now) {
		t.Fatal("convite usado não vale")
	}
	revoked := inv
	revoked.RevokedAt = &now
	if revoked.Usable(now) {
		t.Fatal("convite revogado não vale")
	}
	if identity.InviteTTLDefault != 14*24*time.Hour {
		t.Fatalf("TTL padrão = %v", identity.InviteTTLDefault)
	}
}
