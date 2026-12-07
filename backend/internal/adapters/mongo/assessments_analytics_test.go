package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// A lista dos indicadores vem sem o texto das questões e só com publicadas e
// arquivadas; os pontos, que dão o peso na média, continuam. A lista normal
// não muda.
func TestListAssessmentsForAnalytics(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	counts := false
	for _, st := range []assessment.Status{assessment.StatusPublished, assessment.StatusArchived, assessment.StatusDraft} {
		a := &assessment.Assessment{ID: "asm_" + string(st), TenantID: "sch_a", OwnerID: "usr_ana", Title: "Prova " + string(st),
			Subject: "Ciências", Grade: "7º ano", ClassIDs: []string{"cls_7a"}, Status: st, Kind: assessment.KindExam,
			CountsForGrade: &counts, PeriodID: "2026-2", Rubric: "rubrica longa", CreatedAt: t0, UpdatedAt: t0,
			Items: []assessment.AssessmentItem{
				{Prompt: "enunciado longo", Type: "mcq", Choices: []string{"a", "b"}, Answer: "a", Points: 4, SkillCodes: []string{"EF07CI01"}},
				{Prompt: "outro", Type: "open", Answer: "x", Points: 6},
			}}
		if err := repo.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}

	lean, err := repo.ListAssessments(ctx, "sch_a", "", ports.AssessmentFilter{ForAnalytics: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(lean) != 2 {
		t.Fatalf("lista dos indicadores = %d avaliações; quero 2 (publicada e arquivada)", len(lean))
	}
	for _, a := range lean {
		if a.Status == assessment.StatusDraft {
			t.Fatalf("rascunho %s veio na lista dos indicadores", a.ID)
		}
		if a.Title == "" || a.Subject != "Ciências" || a.PeriodID != "2026-2" || len(a.ClassIDs) != 1 ||
			a.Kind != assessment.KindExam || a.CountsTowardGrade() || a.OwnerID != "usr_ana" {
			t.Fatalf("metadado perdido em %s: %+v", a.ID, a)
		}
		if len(a.Items) != 2 || a.Items[0].Points != 4 || a.Items[1].Points != 6 {
			t.Fatalf("pontos das questões perdidos em %s: %+v", a.ID, a.Items)
		}
		if a.Rubric != "" || a.Items[0].Prompt != "" || a.Items[0].Answer != "" || len(a.Items[0].Choices) != 0 {
			t.Fatalf("texto das questões veio na lista dos indicadores: %+v", a)
		}
	}

	full, err := repo.ListAssessments(ctx, "sch_a", "", ports.AssessmentFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(full) != 3 || full[0].Items[0].Prompt == "" || full[0].Rubric == "" {
		t.Fatalf("a lista normal mudou: %d avaliações, %+v", len(full), full[0])
	}
}
