package catalog

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func TestSyncLegacyReadsBackofficeSchoolBySlug(t *testing.T) {
	store := memory.New()
	ctx := context.Background()
	if err := store.InsertSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil || got.Name != "Escola Demo" {
		t.Fatalf("sistema novo lê a escola pelo slug: %+v %v", got, err)
	}
	if school.SlugFromLegacyID("sch_a") != "a" {
		t.Fatal("slug do backoffice atual sai do id sch_a")
	}
}
