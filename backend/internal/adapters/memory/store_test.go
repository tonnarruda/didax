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
	if err := store.InsertSchool(ctx, school.School{ID: "sch_demo", Slug: "demo", Name: "Demo", Status: school.StatusActive}); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "sch_demo" {
		t.Fatalf("escola = %+v", got)
	}
	if _, err := store.FindSchoolBySlug(ctx, "outra"); err == nil {
		t.Fatal("slug inexistente")
	}
}

func TestFindUserIsScopedByTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	_ = store.InsertUser(ctx, identity.User{ID: "usr_a", TenantID: "sch_a", Email: "ana@escola.didax", Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "usr_b", TenantID: "sch_b", Email: "ana@escola.didax", Status: identity.StatusActive})

	a, err := store.FindUserByTenantEmail(ctx, "sch_a", "ana@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.FindUserByTenantEmail(ctx, "sch_b", "ana@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "usr_a" || b.ID != "usr_b" {
		t.Fatalf("mesmo e-mail em escolas diferentes: %s %s", a.ID, b.ID)
	}
}
