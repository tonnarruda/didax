package plans_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestApproveWithReviewStoresComment(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID)
	due := h.clock.T.Add(24 * time.Hour)
	got, err := h.svc.ApproveWithReview(h.ctx(), h.coord, p.ID, plans.ReviewInput{
		Comment: "pode publicar", DueAt: &due,
	})
	if err != nil {
		t.Fatalf("ApproveWithReview: %v", err)
	}
	if got.Status != lessonplan.StatusPublished {
		t.Fatalf("status = %s", got.Status)
	}
	if got.ReviewComment != "pode publicar" || got.ReviewedBy != h.coord.UserID {
		t.Fatalf("review = %+v", got)
	}
}

func TestReturnForRevisionRequiresCommentAndKeepsDraft(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.SubmitForReview(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatalf("SubmitForReview: %v", err)
	}
	if _, err := h.svc.ReturnForRevision(h.ctx(), h.coord, p.ID, plans.ReviewInput{}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem comentário = %v", err)
	}
	got, err := h.svc.ReturnForRevision(h.ctx(), h.coord, p.ID, plans.ReviewInput{Comment: "refaça a BNCC"})
	if err != nil {
		t.Fatalf("ReturnForRevision: %v", err)
	}
	if got.Status != lessonplan.StatusDraft || got.ReviewComment != "refaça a BNCC" {
		t.Fatalf("got = %+v", got)
	}
	if got.AwaitingReview {
		t.Fatal("devolutiva deve limpar AwaitingReview")
	}
	if got.Version != 1 {
		t.Fatalf("version = %d, quer 1 (devolutiva não gera snapshot)", got.Version)
	}
	if _, err := h.svc.ReturnForRevision(h.ctx(), h.ana, p.ID, plans.ReviewInput{Comment: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor = %v", err)
	}
}

func TestSubmitForReviewMarksAwaiting(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	got, err := h.svc.SubmitForReview(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("SubmitForReview: %v", err)
	}
	if !got.AwaitingReview || got.Status != lessonplan.StatusDraft {
		t.Fatalf("got = %+v", got)
	}
	if _, err := h.svc.SubmitForReview(h.ctx(), h.coord, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenador sem CapEdit no rascunho alheio = %v", err)
	}
}

func TestHandoffIsPersistedAndReadable(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionGenerateAssessment})
	if err != nil || res.Handoff == nil {
		t.Fatalf("ApplyAI = %+v %v", res, err)
	}
	got, err := h.svc.GetHandoff(h.ctx(), h.ana, "avaliacoes")
	if err != nil || got.Seed.SourcePlanID != p.ID || got.Seed.Title != p.Info.Title {
		t.Fatalf("GetHandoff = %+v %v", got, err)
	}
	if _, err := h.svc.GetHandoff(h.ctx(), h.ana, "fluencia"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("módulo inválido = %v", err)
	}
}
