package mongo_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// F1-15: saneamento dos códigos gravados antes da checagem. audit não altera
// nada; fix corrige só a grafia, em todas as escolas, e nunca remove código
// fora do catálogo.
func TestSanitizeSkillCodes(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	cat := bncc.New([]bncc.Skill{{Code: "EF05MA03"}, {Code: "EF05MA04"}})

	insertQ := func(id, tenantID string, codes ...string) {
		q, err := question.New(id, tenantID, "usr_ana", question.Input{Prompt: "P", Type: question.TypeOpen,
			Difficulty: question.DifficultyMedium, SkillCodes: codes}, t0)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertQuestion(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	insertQ("q_grafia", "sch_a", "ef05ma03")
	insertQ("q_ok", "sch_a", "EF05MA04")
	insertQ("q_outra_escola", "sch_b", "ef05ma04", "LEGADO01")
	a, err := assessment.New("asm_1", "sch_a", "usr_ana", assessment.Input{Title: "Prova", Items: []assessment.AssessmentItem{
		{Prompt: "1", Type: question.TypeOpen, Points: 1, SkillCodes: []string{"EF05MA03"}},
		{Prompt: "2", Type: question.TypeOpen, Points: 1, SkillCodes: []string{"(ef05ma04)", "EF05MA04"}},
	}}, assessment.OriginManual, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}

	audit, err := repo.SanitizeSkillCodes(ctx, cat, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(audit) != 3 {
		t.Fatalf("audit achou %d registros, quer 3 (q_grafia, q_outra_escola, asm_1 questão 2): %+v", len(audit), audit)
	}
	if got, _ := repo.FindQuestionByID(ctx, "sch_a", "q_grafia"); got.SkillCodes[0] != "ef05ma03" {
		t.Fatalf("audit alterou o banco: %v", got.SkillCodes)
	}

	if _, err := repo.SanitizeSkillCodes(ctx, cat, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.FindQuestionByID(ctx, "sch_a", "q_grafia"); !reflect.DeepEqual(got.SkillCodes, []string{"EF05MA03"}) || !got.UpdatedAt.Equal(t0) {
		t.Fatalf("q_grafia depois do fix = %v (updated_at %v)", got.SkillCodes, got.UpdatedAt)
	}
	if got, _ := repo.FindQuestionByID(ctx, "sch_b", "q_outra_escola"); !reflect.DeepEqual(got.SkillCodes, []string{"EF05MA04", "LEGADO01"}) {
		t.Fatalf("outra escola depois do fix = %v: grafia corrigida e código fora do catálogo mantido", got.SkillCodes)
	}
	got, err := repo.FindAssessmentByID(ctx, "sch_a", "asm_1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Items[0].SkillCodes, []string{"EF05MA03"}) || !reflect.DeepEqual(got.Items[1].SkillCodes, []string{"EF05MA04"}) {
		t.Fatalf("avaliação depois do fix = %v / %v", got.Items[0].SkillCodes, got.Items[1].SkillCodes)
	}

	again, err := repo.SanitizeSkillCodes(ctx, cat, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 1 || again[0].ID != "q_outra_escola" || again[0].Changed || !reflect.DeepEqual(again[0].Unknown, []string{"LEGADO01"}) {
		t.Fatalf("depois do fix sobra só o código fora do catálogo: %+v", again)
	}
}
