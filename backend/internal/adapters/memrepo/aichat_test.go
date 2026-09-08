package memrepo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestAIChatThreadRoundTrip(t *testing.T) {
	repo := memrepo.New()
	ctx := context.Background()
	if _, err := repo.FindAIChatThread(ctx, "sch_a", "usr_ana"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Find vazio = %v", err)
	}
	thread := aichat.NewThread("thr_1", "sch_a", "usr_ana", time.Now())
	if err := thread.AddMessage(aichat.RoleUser, "oi", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAIChatThread(ctx, thread); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindAIChatThread(ctx, "sch_a", "usr_ana")
	if err != nil || got.ID != "thr_1" || len(got.Messages) != 1 {
		t.Fatalf("Find = %+v %v", got, err)
	}
	got.Messages[0].Content = "mutado"
	again, err := repo.FindAIChatThread(ctx, "sch_a", "usr_ana")
	if err != nil || again.Messages[0].Content != "oi" {
		t.Fatalf("clone = %+v %v", again, err)
	}
	if err := repo.UpsertAIChatThread(ctx, nil); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Upsert nil = %v", err)
	}
}
