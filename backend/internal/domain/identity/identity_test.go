package identity

import (
	"testing"
	"time"
)

func TestRoleValid(t *testing.T) {
	t.Parallel()

	roles := []Role{RoleProfessor, RoleCoordinator, RoleDirector, RoleAdmin, RoleStudent, RoleGuardian}
	for _, role := range roles {
		if !role.Valid() {
			t.Fatalf("papel %q deveria ser válido", role)
		}
	}
	if Role("operador").Valid() {
		t.Fatal("operador não é papel da escola")
	}
}

func TestPassword(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "Didax!demo" {
		t.Fatal("senha não pode ficar em texto")
	}
	if !CheckPassword(hash, "Didax!demo") {
		t.Fatal("senha correta deveria conferir")
	}
	if CheckPassword(hash, "outra") {
		t.Fatal("senha errada não pode conferir")
	}
}

func TestUserBelongsTo(t *testing.T) {
	t.Parallel()

	u := User{TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Status: StatusActive}
	if !u.BelongsTo("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11") {
		t.Fatal("usuário da escola")
	}
	if u.BelongsTo("b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22") {
		t.Fatal("usuário de outra escola")
	}
	pending := User{TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Status: StatusPending}
	if pending.BelongsTo("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11") {
		t.Fatal("conta pendente não entra")
	}
}

func TestValidatePassword(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "vazia", password: "   ", wantErr: true},
		{name: "curta", password: "1234567", wantErr: true},
		{name: "minimo", password: "12345678", wantErr: false},
		{name: "longa demais", password: string(make([]byte, 73)), wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePassword(tc.password)
			if tc.wantErr && err == nil {
				t.Fatal("esperava erro")
			}
			if !tc.wantErr && err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUserLoginPrefersEmail(t *testing.T) {
	t.Parallel()

	withEmail := User{Email: "Ana@Escola.Didax", Username: "ana.souza"}
	if withEmail.Login() != "ana@escola.didax" {
		t.Fatalf("login = %q", withEmail.Login())
	}
	onlyUser := User{Username: "Ana.Souza.5A"}
	if onlyUser.Login() != "ana.souza.5a" {
		t.Fatalf("login = %q", onlyUser.Login())
	}
}

func TestInviteUsable(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	ok := Invite{ExpiresAt: now.Add(time.Hour)}
	if !ok.Usable(now) {
		t.Fatal("convite no prazo deveria valer")
	}
	expired := Invite{ExpiresAt: now}
	if expired.Usable(now) {
		t.Fatal("convite vencido não vale")
	}
	usedAt := now
	used := Invite{ExpiresAt: now.Add(time.Hour), UsedAt: &usedAt}
	if used.Usable(now) {
		t.Fatal("convite usado não vale")
	}
}
