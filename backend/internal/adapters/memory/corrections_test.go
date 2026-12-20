package memory

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

func TestCorrectionStoreKeepsTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	item, err := correction.New("c1", "t1", "a1", "s1", "cl1", []correction.Item{
		{Prompt: "Explique", Type: question.TypeOpen, Points: 2},
	}, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertCorrection(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindCorrection(ctx, "t2", item.ID); err == nil {
		t.Fatal("correção de outra escola não pode aparecer")
	}
}

func TestScanStoreKeepsTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	batch, err := scan.NewBatch("b1", "t1", "a1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertScanBatch(ctx, *batch); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindScanBatch(ctx, "t2", batch.ID); err == nil {
		t.Fatal("lote de outra escola não pode aparecer")
	}
}
