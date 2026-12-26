package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestReadingTextsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	tx := &literacy.ReadingText{ID: "rtx1", TenantID: tenant, Title: "A canoa", Content: "O menino pescava no lago", Grade: "EF6", CreatedAt: t0}
	if err := repo.InsertReadingText(ctx, tx); err != nil {
		t.Fatal(err)
	}
	count := func(archived bool) int {
		l, err := repo.ListReadingTexts(ctx, tenant, ports.ReadingTextFilter{Grade: "EF6", Archived: archived})
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	tx.Archive(t0)
	if err := repo.UpdateReadingText(ctx, tx); err != nil || count(false) != 0 || count(true) != 1 {
		t.Fatalf("arquivado = %v %d %d", err, count(false), count(true))
	}
	tx.Restore()
	if err := repo.UpdateReadingText(ctx, tx); err != nil || count(false) != 1 || count(true) != 0 {
		t.Fatalf("reativado = %v %d %d", err, count(false), count(true))
	}
	other := *tx
	other.TenantID = "outra_escola"
	if err := repo.UpdateReadingText(ctx, &other); err == nil {
		t.Error("outra escola gravou o texto")
	}
	if err := repo.InsertReadingActivity(ctx, &literacy.ReadingActivity{ID: "rac1", TenantID: tenant, ReadingActivityInput: literacy.ReadingActivityInput{TextID: "rtx1"}, CreatedAt: t0, UpdatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	used, err := repo.UsedReadingTexts(ctx, tenant)
	if err != nil || !used["rtx1"] || len(used) != 1 {
		t.Errorf("usados = %v %v", used, err)
	}
	if used, _ := repo.UsedReadingTexts(ctx, "outra_escola"); len(used) != 0 {
		t.Error("uso vazou entre escolas")
	}
}
