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
	due := h.clock.T.Add(24 * time.Hour)
	if _, err := h.svc.SubmitForReview(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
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
	if got.Version != 1 {
		t.Fatalf("version = %d, quer 1 (devolutiva não gera snapshot)", got.Version)
	}
	if _, err := h.svc.ReturnForRevision(h.ctx(), h.ana, p.ID, plans.ReviewInput{Comment: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor = %v", err)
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

// BACKLOG P0-4 (falsificação): a coordenação não publica rascunho que o
// professor não enviou — nem pela fila, nem pelo editor, nem pela lista.
func TestApproveRequiresSubmission(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.Approve(h.ctx(), h.coord, p.ID)
	wantCode(t, err, lessonplan.CodeConflict)
	got, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if got.Status != lessonplan.StatusDraft {
		t.Fatalf("status = %s, quer draft", got.Status)
	}
	if _, err := h.svc.SubmitForReview(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatalf("depois de enviado deveria aprovar: %v", err)
	}
}

// O professor esvazia o plano depois de enviar: a aprovação recusa e diz o que falta.
func TestApproveRechecksMinimumContent(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.SubmitForReview(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	empty := []string{}
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{ExpectedVersion: got.Version, Patch: lessonplan.Patch{Content: &lessonplan.ContentPatch{Objectives: &empty}}}); err != nil {
		t.Fatalf("esvaziar objetivos: %v", err)
	}
	_, err := h.svc.Approve(h.ctx(), h.coord, p.ID)
	wantCode(t, err, lessonplan.CodeValidation)
}
