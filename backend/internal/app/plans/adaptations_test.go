package plans_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// P3.3: adaptar cria versão separada; o original não muda.
func TestCreateAdaptationKeepsOriginal(t *testing.T) {
	h := newHarness(t)
	src := h.createPlan()
	before := src.Version

	tea, created, err := h.svc.CreateAdaptation(h.ctx(), h.ana, src.ID, lessonplan.ActionAdaptASD)
	if err != nil || !created {
		t.Fatalf("CreateAdaptation: created=%v err=%v", created, err)
	}
	if tea.ID == src.ID || tea.Adaptation == nil || tea.Adaptation.SourcePlanID != src.ID || tea.Adaptation.Action != lessonplan.ActionAdaptASD {
		t.Fatalf("versão adaptada = %+v", tea.Adaptation)
	}
	if tea.Info.Title != src.Info.Title+" (TEA)" || len(tea.Info.ClassIDs) != 1 || tea.Status != lessonplan.StatusDraft {
		t.Errorf("info = %+v status %s", tea.Info, tea.Status)
	}
	orig, _ := h.svc.Get(h.ctx(), h.ana, src.ID)
	if orig.Version != before || orig.Content.Notes == tea.Content.Notes && orig.Content.Syllabus == tea.Content.Syllabus && orig.Content.Methodology == tea.Content.Methodology {
		t.Errorf("original mudou (versão %d → %d) ou a adaptação não mudou nada", before, orig.Version)
	}

	// Pedir de novo devolve a mesma versão, sem gastar IA.
	calls := h.ai.TransformCalls
	again, created, err := h.svc.CreateAdaptation(h.ctx(), h.ana, src.ID, lessonplan.ActionAdaptASD)
	if err != nil || created || again.ID != tea.ID || h.ai.TransformCalls != calls {
		t.Fatalf("repetição: id %s created %v calls %d→%d err %v", again.ID, created, calls, h.ai.TransformCalls, err)
	}
	tdah, _, _ := h.svc.CreateAdaptation(h.ctx(), h.ana, src.ID, lessonplan.ActionAdaptADHD)

	list, err := h.svc.Adaptations(h.ctx(), h.ana, src.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("Adaptations = %d err %v", len(list), err)
	}
	_ = tdah

	// Falsificação: ação que não é adaptação, adaptar uma adaptação e coordenação.
	if _, _, err := h.svc.CreateAdaptation(h.ctx(), h.ana, src.ID, lessonplan.ActionHarden); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Errorf("harden: %v", err)
	}
	if _, _, err := h.svc.CreateAdaptation(h.ctx(), h.ana, tea.ID, lessonplan.ActionAdaptADHD); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Errorf("adaptar a adaptação: %v", err)
	}
	if _, _, err := h.svc.CreateAdaptation(h.ctx(), h.coord, src.ID, lessonplan.ActionAdaptASD); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("coordenação: %v", err)
	}
}
