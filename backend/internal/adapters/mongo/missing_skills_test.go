package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F1-16: o banco de questões filtra as questões sem habilidade BNCC.
func TestListQuestionsMissingSkills(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	with := moduleQuestion(t, "q_com", "usr_ana")
	without := moduleQuestion(t, "q_sem", "usr_ana")
	without.SkillCodes = nil
	if err := repo.InsertQuestion(ctx, with); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertQuestion(ctx, without); err != nil {
		t.Fatal(err)
	}
	got, err := repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{MissingSkills: true})
	if err != nil || len(got) != 1 || got[0].ID != "q_sem" {
		t.Fatalf("sem habilidade: %+v, %v", got, err)
	}
	all, err := repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("sem filtro: len=%d, %v", len(all), err)
	}
}

// F1-17: sugestões da IA sobrevivem ao banco, na questão e no item da avaliação,
// e questão só com sugestão conta como "sem habilidade".
func TestSuggestedSkillCodesRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	q := moduleQuestion(t, "q_sug", "usr_ana")
	q.SkillCodes, q.SuggestedSkillCodes = nil, []string{"EF05MA03"}
	if err := repo.InsertQuestion(ctx, q); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindQuestionByID(ctx, tenant, "q_sug")
	if err != nil || len(got.SuggestedSkillCodes) != 1 || got.SuggestedSkillCodes[0] != "EF05MA03" {
		t.Fatalf("questão: %+v, %v", got, err)
	}
	missing, err := repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{MissingSkills: true})
	if err != nil || len(missing) != 1 {
		t.Fatalf("só com sugestão tem que contar como sem habilidade: %d, %v", len(missing), err)
	}
	a := moduleAssessment(t, "asm_sug", "usr_ana")
	a.Items[0].SuggestedSkillCodes = []string{"EF05MA04"}
	if err := repo.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	ga, err := repo.FindAssessmentByID(ctx, tenant, "asm_sug")
	if err != nil || len(ga.Items[0].SuggestedSkillCodes) != 1 || ga.Items[0].SuggestedSkillCodes[0] != "EF05MA04" {
		t.Fatalf("avaliação: %+v, %v", ga.Items, err)
	}
}
