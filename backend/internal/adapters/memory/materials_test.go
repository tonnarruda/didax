package memory

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func TestMaterialStoreKeepsTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	item, err := material.New("a1", "t1", "u1", material.Input{Title: "Folha", Type: material.TypeWorksheet, Body: "Texto"}, material.OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertMaterial(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindMaterial(ctx, "t2", item.ID); err == nil {
		t.Fatal("material de outra escola não pode aparecer")
	}
}
