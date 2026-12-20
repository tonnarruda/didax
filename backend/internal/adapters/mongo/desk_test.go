package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/notice"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestDeskStoreKeepsTenant(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.EnsureDeskIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	tenant := "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	other := "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22"
	user := "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34"
	item, err := notice.New(sys.NewID(), tenant, user, "welcome", notice.KindInfo, "Bem-vindo", "texto", "primeiro acesso", "/", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertNotice(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindNotice(ctx, other, item.ID); err == nil {
		t.Fatal("aviso de outra escola não pode aparecer")
	}
	if err := store.InsertSearchDoc(ctx, search.Doc{ID: sys.NewID(), TenantID: tenant, Kind: "plan", Title: "Frações", Path: "/planos"}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertSearchDoc(ctx, search.Doc{ID: sys.NewID(), TenantID: other, Kind: "plan", Title: "Frações da outra", Path: "/planos"}); err != nil {
		t.Fatal(err)
	}
	hits, err := store.SearchDocs(ctx, tenant, "frações", 20)
	if err != nil || len(hits) != 1 || hits[0].Title != "Frações" {
		t.Fatalf("busca = %+v %v", hits, err)
	}
}
