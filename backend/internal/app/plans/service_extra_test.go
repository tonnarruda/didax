package plans_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestListArchivedStatusFilter(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.SubmitForReview(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Archive(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}

	page, err := h.svc.List(h.ctx(), h.ana, lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusArchived}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != p.ID {
		t.Fatalf("arquivados = %+v", page.Items)
	}
}

func TestRestoreVersionOnArchivedPlanIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plansUpdateTitle()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Archive(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err := h.svc.RestoreVersion(h.ctx(), h.ana, p.ID, 1)
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("RestoreVersion arquivado: %v", err)
	}
}

func plansUpdateTitle() plans.UpdateInput {
	title := "editado"
	return plans.UpdateInput{ExpectedVersion: 1, Patch: lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}}}
}
