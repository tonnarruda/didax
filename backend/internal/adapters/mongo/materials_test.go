package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestMaterialStoreKeepsTenant(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.EnsureMaterialIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := material.New(sys.NewID(), "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34", material.Input{
		Title: "Folha", Type: material.TypeWorksheet, Body: "Texto",
	}, material.OriginManual, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertMaterial(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindMaterial(ctx, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", item.ID); err == nil {
		t.Fatal("material de outra escola não pode aparecer")
	}
	_ = store.DropMaterials(ctx)
}
