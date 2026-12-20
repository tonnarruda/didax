package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCorrectionStoreKeepsTenant(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.EnsureCorrectionIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := correction.New(sys.NewID(), "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", sys.NewID(), sys.NewID(), sys.NewID(), []correction.Item{
		{Prompt: "Explique", Type: question.TypeOpen, Points: 2},
	}, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertCorrection(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindCorrection(ctx, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", item.ID); err == nil {
		t.Fatal("correção de outra escola não pode aparecer")
	}
	_ = store.DropCorrections(ctx)
}
