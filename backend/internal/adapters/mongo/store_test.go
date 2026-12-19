package mongo

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func TestFindSchoolBySlug(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI ausente")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := Connect(ctx, uri, "didax_foundation_test")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertSchool(ctx, school.School{
		ID: "sch_demo", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "sch_demo" {
		t.Fatalf("escola = %+v", got)
	}
}
