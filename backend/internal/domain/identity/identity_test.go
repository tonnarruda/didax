package identity

import "testing"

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

	u := User{TenantID: "sch_demo", Status: StatusActive}
	if !u.BelongsTo("sch_demo") {
		t.Fatal("usuário da escola")
	}
	if u.BelongsTo("sch_outra") {
		t.Fatal("usuário de outra escola")
	}
}
