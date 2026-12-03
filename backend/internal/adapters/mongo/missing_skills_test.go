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
