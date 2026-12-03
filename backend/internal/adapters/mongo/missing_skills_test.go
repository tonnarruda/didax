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

// F0-05: dono vazio lista a escola toda, e só ela.
func TestListQuestionsWholeTenant(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, q := range []struct{ id, owner string }{{"q_ana", "usr_ana"}, {"q_bia", "usr_bia"}} {
		if err := repo.InsertQuestion(ctx, moduleQuestion(t, q.id, q.owner)); err != nil {
			t.Fatal(err)
		}
	}
	outside := moduleQuestion(t, "q_outra", "usr_ana")
	outside.TenantID = "sch_outra"
	if err := repo.InsertQuestion(ctx, outside); err != nil {
		t.Fatal(err)
	}
	all, err := repo.ListQuestions(ctx, tenant, "", ports.QuestionFilter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("escola toda: %d, %v; quer 2 (sem a da outra escola)", len(all), err)
	}
	mine, err := repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{})
	if err != nil || len(mine) != 1 || mine[0].ID != "q_ana" {
		t.Fatalf("só da Ana: %+v, %v", mine, err)
	}
}

// F1-05: o histórico da turma filtra no banco pelas turmas da avaliação.
func TestListAssessmentsByClass(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for id, classes := range map[string][]string{"asm_a": {"cls_a"}, "asm_ab": {"cls_a", "cls_b"}, "asm_b": {"cls_b"}} {
		a := moduleAssessment(t, id, "usr_ana")
		a.ClassIDs = classes
		if err := repo.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.ListAssessments(ctx, tenant, "", ports.AssessmentFilter{ClassID: "cls_a"})
	ids := map[string]bool{}
	for _, a := range got {
		ids[a.ID] = true
	}
	if err != nil || len(got) != 2 || !ids["asm_a"] || !ids["asm_ab"] {
		t.Fatalf("turma A = %v, %v", ids, err)
	}
}
