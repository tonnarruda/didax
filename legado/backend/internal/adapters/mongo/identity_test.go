package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestUserDirectoryAndSessions(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	u := &identity.User{
		ID: "usr_ana", Email: "ana@escola.didax", Name: "Ana",
		Role: lessonplan.RoleProfessor, TenantID: "sch_a", PasswordHash: "x",
		CreatedAt: t0,
	}
	if err := repo.InsertUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindUserByEmail(ctx, "Ana@Escola.Didax")
	if err != nil || got.ID != "usr_ana" {
		t.Fatalf("FindUserByEmail = %+v, %v", got, err)
	}
	n, err := repo.CountUsers(ctx)
	if err != nil || n != 1 {
		t.Fatalf("Count = %d %v", n, err)
	}
	s := ports.RefreshSession{TokenHash: "h1", UserID: "usr_ana", FamilyID: "f1", ExpiresAt: t0.Add(time.Hour)}
	if err := repo.InsertRefresh(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err := repo.RevokeAccess(ctx, "jti_1", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	ok, err := repo.AccessRevoked(ctx, "jti_1")
	if err != nil || !ok {
		t.Fatalf("denylist = %v %v", ok, err)
	}
}

// A busca em lote traz só os IDs pedidos e só da escola informada.
func TestFindUsersByIDsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, u := range []*identity.User{
		{ID: "usr_ana", Email: "ana@a.didax", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", PasswordHash: "x", CreatedAt: t0},
		{ID: "usr_bia", Email: "bia@a.didax", Name: "Bia", Role: lessonplan.RoleProfessor, TenantID: "sch_a", PasswordHash: "x", CreatedAt: t0},
		{ID: "usr_caio", Email: "caio@a.didax", Name: "Caio", Role: lessonplan.RoleProfessor, TenantID: "sch_a", PasswordHash: "x", CreatedAt: t0},
		{ID: "usr_out", Email: "out@b.didax", Name: "Outra", Role: lessonplan.RoleProfessor, TenantID: "sch_b", PasswordHash: "x", CreatedAt: t0},
	} {
		if err := repo.InsertUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindUsersByIDs(ctx, "sch_a", []string{"usr_ana", "usr_caio", "usr_out", "usr_sumiu"})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, u := range got {
		names[u.ID] = u.Name
	}
	if len(names) != 2 || names["usr_ana"] != "Ana" || names["usr_caio"] != "Caio" {
		t.Fatalf("FindUsersByIDs = %v; quero só Ana e Caio", names)
	}
	if none, err := repo.FindUsersByIDs(ctx, "sch_a", nil); err != nil || len(none) != 0 {
		t.Fatalf("lista vazia = %v, %v", none, err)
	}
}

func TestRevokeUserRefreshMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	exp := t0.Add(24 * time.Hour)
	for _, s := range []ports.RefreshSession{
		{TokenHash: "h1", UserID: "usr_a", FamilyID: "f1", ExpiresAt: exp},
		{TokenHash: "h2", UserID: "usr_a", FamilyID: "f2", ExpiresAt: exp},
		{TokenHash: "h3", UserID: "usr_b", FamilyID: "f3", ExpiresAt: exp},
	} {
		if err := repo.InsertRefresh(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.RevokeUserRefresh(ctx, "usr_a", t0); err != nil {
		t.Fatal(err)
	}
	for hash, want := range map[string]bool{"h1": true, "h2": true, "h3": false} {
		got, err := repo.FindRefresh(ctx, hash)
		if err != nil {
			t.Fatal(err)
		}
		if (got.RevokedAt != nil) != want {
			t.Errorf("%s revogado = %v, quer %v", hash, got.RevokedAt != nil, want)
		}
	}
}

func TestUserAccessCutoffMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	cutoff := t0.Add(30*time.Second + 400*time.Millisecond)
	if err := repo.RevokeUserAccess(ctx, "usr_a", cutoff, cutoff.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, jti, user string
		iat             time.Time
		want            bool
	}{
		{"emitido antes do corte", "j1", "usr_a", t0, true},
		{"emitido no mesmo segundo (sessão nova)", "j2", "usr_a", t0.Add(30 * time.Second), false},
		{"emitido depois", "j3", "usr_a", t0.Add(time.Minute), false},
		{"outro usuário", "j4", "usr_b", t0, false},
	}
	for _, c := range cases {
		got, err := repo.AccessRevokedFor(ctx, c.jti, c.user, c.iat)
		if err != nil || got != c.want {
			t.Errorf("%s = %v (%v), quer %v", c.name, got, err, c.want)
		}
	}
	if err := repo.RevokeAccess(ctx, "j9", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.AccessRevokedFor(ctx, "j9", "usr_b", t0); !got {
		t.Error("jti na denylist deveria continuar revogado")
	}
}

// Usuário obrigatório: o backfill acha quem não tem usuário e grava só o campo,
// sem sobrescrever quem ganhou usuário no meio-tempo.
func TestUsernameBackfillMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, u := range []*identity.User{
		{ID: "usr_a", Email: "a@x.com", Name: "Ana Silva", Role: lessonplan.RoleProfessor, TenantID: "sch_a", CreatedAt: t0},
		{ID: "usr_b", Email: "b@x.com", Username: "bia.souza", Name: "Bia Souza", Role: lessonplan.RoleProfessor, TenantID: "sch_a", CreatedAt: t0},
		{ID: "usr_c", Email: "c@x.com", Name: "Caio", Role: lessonplan.RoleProfessor, TenantID: "sch_a", CreatedAt: t0},
	} {
		if err := repo.InsertUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	missing, err := repo.ListUsersWithoutUsername(ctx)
	if err != nil || len(missing) != 2 || missing[0].ID != "usr_a" || missing[1].ID != "usr_c" {
		t.Fatalf("sem usuário = %+v, %v", missing, err)
	}
	if err := repo.SetUsernameIfMissing(ctx, "usr_a", "Ana.Silva"); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindUserByUsername(ctx, "ana.silva")
	if err != nil || got.ID != "usr_a" || got.Email != "a@x.com" || got.Name != "Ana Silva" {
		t.Fatalf("depois do $set = %+v, %v", got, err)
	}
	// Já tem usuário: não troca.
	if err := repo.SetUsernameIfMissing(ctx, "usr_b", "outro"); err != nil {
		t.Fatal(err)
	}
	if b, _ := repo.FindUserByID(ctx, "usr_b"); b.Username != "bia.souza" {
		t.Fatalf("sobrescreveu usuário existente: %q", b.Username)
	}
	// Usuário de outra pessoa: Conflict (índice único).
	if err := repo.SetUsernameIfMissing(ctx, "usr_c", "ana.silva"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("usuário repetido = %v", err)
	}
}
