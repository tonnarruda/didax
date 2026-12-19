package plans_test

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestExportMarkdownAllSections(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	comp := []lessonplan.BNCCRef{{Code: "EF09HI01", Description: "Competência"}}
	skills := []lessonplan.BNCCRef{{Code: "EF09HI02", Description: "Habilidade"}}
	acts := []lessonplan.Activity{{Title: "Dinâmica", Description: "Em grupo", DurationMinutes: 15}}
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch: lessonplan.Patch{Content: &lessonplan.ContentPatch{
			Competencies: &comp,
			Skills:       &skills,
			Activities:   &acts,
			Resources:    &[]string{"Projetor", "Cartolina"},
			Assessment:   &[]string{"Participação", "Produção escrita"},
			Homework:     strPtr("Ler capítulo 2"),
			Notes:        strPtr("Separar material com antecedência"),
		}},
	}); err != nil {
		t.Fatal(err)
	}

	md, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	body := string(md.Body)
	for _, want := range []string{
		"## Competências BNCC", "## Habilidades BNCC", "## Recursos",
		"## Avaliação", "## Atividades", "## Tarefa de casa", "## Observações",
		"EF09HI01", "Dinâmica",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("markdown sem %q", want)
		}
	}

	htmlOut, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	htmlBody := string(htmlOut.Body)
	if !strings.Contains(htmlBody, "Competências BNCC") || !strings.Contains(htmlBody, "Dinâmica") {
		t.Fatalf("html incompleto:\n%s", htmlBody)
	}
}

func TestShareBySchoolTarget(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	share, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetSchool, TargetID: tenant, Access: lessonplan.ShareAccessView,
	})
	if err != nil {
		t.Fatal(err)
	}
	if share.Target != lessonplan.ShareTargetSchool {
		t.Fatalf("share = %+v", share)
	}
	bruno := h.bruno
	bruno.ClassIDs = nil
	if _, err := h.svc.Get(h.ctx(), bruno, p.ID); err != nil {
		t.Fatalf("compartilhamento escola deveria permitir visualização: %v", err)
	}
}

func strPtr(s string) *string { return &s }
