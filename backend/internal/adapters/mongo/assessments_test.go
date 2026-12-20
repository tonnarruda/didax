package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestAssessmentStoreKeepsTenant(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.EnsureAssessmentIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := assessment.New(sys.NewID(), "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34", assessment.Input{
		Title: "Frações", Subject: "Matemática", Grade: "5º ano",
	}, assessment.OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertAssessment(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindAssessment(ctx, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", item.ID); err == nil {
		t.Fatal("avaliação de outra escola não pode aparecer")
	}
	_ = store.DropAssessments(ctx)
}
