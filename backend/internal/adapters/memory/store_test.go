package memory

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func TestFindSchoolBySlugUsesIndex(t *testing.T) {
	store := New()
	ctx := context.Background()
	const schoolID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	if err := store.InsertSchool(ctx, school.School{ID: schoolID, Slug: "demo", Name: "Demo", Status: school.StatusActive}); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != schoolID {
		t.Fatalf("escola = %+v", got)
	}
	if err := store.InsertSchool(ctx, school.School{ID: "sch_demo", Slug: "legado", Name: "Legado", Status: school.StatusActive}); err == nil {
		t.Fatal("id fora do UUID deve falhar")
	}
	if _, err := store.FindSchoolBySlug(ctx, "outra"); err == nil {
		t.Fatal("slug inexistente")
	}
}

func TestFindUserIsScopedByTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	const (
		tenantA = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01"
		tenantB = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02"
		userA   = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01"
		userB   = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02"
	)
	_ = store.InsertUser(ctx, identity.User{ID: userA, TenantID: tenantA, Email: "ana@escola.didax", Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: userB, TenantID: tenantB, Email: "ana@escola.didax", Status: identity.StatusActive})

	a, err := store.FindUserByTenantEmail(ctx, tenantA, "ana@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.FindUserByTenantEmail(ctx, tenantB, "ana@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != userA || b.ID != userB {
		t.Fatalf("mesmo e-mail em escolas diferentes: %s %s", a.ID, b.ID)
	}
	if _, err := store.FindUserInTenant(ctx, tenantB, userA); err == nil {
		t.Fatal("usuário da escola A não pode ser lido no tenant B")
	}
}

func TestFindUserByTenantLoginAndInvite(t *testing.T) {
	store := New()
	ctx := context.Background()
	const (
		tenant = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01"
		userID = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	)
	if err := store.InsertUser(ctx, identity.User{
		ID: userID, TenantID: tenant, Username: "ana.souza.5a", Name: "Ana", Status: identity.StatusPending,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindUserByTenantLogin(ctx, tenant, "Ana.Souza.5A")
	if err != nil || got.ID != userID {
		t.Fatalf("login por usuário = %+v %v", got, err)
	}
	if _, err := store.FindUserByTenantLogin(ctx, "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02", "ana.souza.5a"); err == nil {
		t.Fatal("usuário de outra escola não aparece")
	}

	inv := identity.Invite{TokenHash: "hash-1", UserID: userID, TenantID: tenant}
	if err := store.InsertInvite(ctx, inv); err != nil {
		t.Fatal(err)
	}
	found, err := store.FindInviteByHash(ctx, "hash-1")
	if err != nil || found.UserID != userID {
		t.Fatalf("convite = %+v %v", found, err)
	}
}
