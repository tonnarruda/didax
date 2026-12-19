package seed

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
)

func TestDemoCreatesTwoSchools(t *testing.T) {
	store := memory.New()
	if err := Demo(context.Background(), store); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindSchoolBySlug(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindUserByTenantEmail(context.Background(), "sch_demo", "ana@escola.didax"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindUserByTenantEmail(context.Background(), "sch_outra", "bruno@outra.didax"); err != nil {
		t.Fatal(err)
	}
}
