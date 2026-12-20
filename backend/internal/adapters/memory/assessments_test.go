package memory

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
)

func TestAssessmentStoreKeepsTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	item, err := assessment.New("a1", "t1", "u1", assessment.Input{Title: "Frações", Subject: "Matemática", Grade: "5º ano"}, assessment.OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertAssessment(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindAssessment(ctx, "t2", item.ID); err == nil {
		t.Fatal("avaliação de outra escola não pode aparecer")
	}
}
