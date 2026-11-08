package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Campo que o domínio zera precisa sumir do banco. Com `$set` + omitempty o
// valor antigo ficava: plano devolvido continuava na fila (BACKLOG P0-4) e
// plano restaurado da lixeira continuava com purge_after.
func TestUpdateClearsOptionalFields(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	at := t0.Add(time.Hour)

	p := newPlan("pln_clear", "usr_ana", "Plano com estado")
	p.SubmittedAt = &at
	p.ReviewComment = "inclua BNCC"
	p.ReviewDueAt = &at
	p.TrashedAt = &at
	p.PurgeAfter = &at
	p.ArchivedAt = &at
	p.PreTrashStatus = lessonplan.StatusDraft
	p.Shares = []lessonplan.Share{{ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno", Access: lessonplan.ShareAccessView, SharedBy: "usr_ana", CreatedAt: t0}}
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}

	p.SubmittedAt, p.ReviewComment, p.ReviewDueAt = nil, "", nil
	p.TrashedAt, p.PurgeAfter, p.ArchivedAt, p.PreTrashStatus = nil, nil, nil, ""
	p.Shares = nil
	if err := repo.Update(ctx, p, 1); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := repo.FindByID(ctx, tenant, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SubmittedAt != nil || got.ReviewComment != "" || got.ReviewDueAt != nil {
		t.Errorf("revisão não foi limpa: submitted=%v comment=%q due=%v", got.SubmittedAt, got.ReviewComment, got.ReviewDueAt)
	}
	if got.TrashedAt != nil || got.PurgeAfter != nil || got.ArchivedAt != nil || got.PreTrashStatus != "" {
		t.Errorf("lixeira/arquivo não foi limpo: trashed=%v purge=%v archived=%v pre=%q", got.TrashedAt, got.PurgeAfter, got.ArchivedAt, got.PreTrashStatus)
	}
	if len(got.Shares) != 0 {
		t.Errorf("shares = %v, quer vazio", got.Shares)
	}
	// Campos obrigatórios continuam lá.
	if got.Info.Title != "Plano com estado" || got.Status != lessonplan.StatusDraft {
		t.Errorf("update apagou dado obrigatório: %+v", got.Info)
	}
}
