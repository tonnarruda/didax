package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestPlanStoreKeepsTenant(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.EnsurePlanIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	plan, err := lessonplan.New(sys.NewID(), "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34", lessonplan.OriginManual, lessonplan.Info{Title: "Frações"}, lessonplan.Content{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertPlan(ctx, *plan); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindPlan(ctx, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", plan.ID); err == nil {
		t.Fatal("plano de outra escola não pode aparecer")
	}
	_ = store.DropPlans(ctx)
}
