package mongo_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-020 QZ-01, QZ-03, QZ-04, QZ-10: ida e volta, versão, lixeira, busca e
// isolamento entre escolas.
func TestQuizRoundTripVersionAndList(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	n := 0
	ids := func() string { n++; return fmt.Sprintf("qq_%d", n) }
	q, err := quiz.New("quz_1", tenant, "usr_ana", quiz.Input{Title: "Sistema Solar", Questions: []quiz.Question{
		{Type: quiz.TypeQuiz, Prompt: "Maior planeta?", Choices: []string{"Terra", "Júpiter"}, Correct: 1, TimeLimit: 20, SkillCodes: []string{"EF05CI10"}},
		{Type: quiz.TypePoll, Prompt: "Visitaria?", Choices: []string{"Sim", "Não"}, TimeLimit: 30},
	}}, ids, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertQuiz(ctx, q); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindQuizByID(ctx, tenant, "quz_1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Questions, q.Questions) || got.Title != q.Title || got.Version != 1 {
		t.Fatalf("ida e volta:\n %+v\nquer\n %+v", got, q)
	}

	title := "Planetas"
	if err := got.Update(quiz.Patch{Title: &title}, ids, t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateQuiz(ctx, got, 1); err != nil {
		t.Fatal(err)
	}
	// A outra aba grava em cima da versão 1: conflito, sem gravar.
	stale := *q
	stale.Version = 2
	err = repo.UpdateQuiz(ctx, &stale, 1)
	var e *lessonplan.Error
	if !errors.As(err, &e) || e.Code != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha: %v", err)
	}
	if err := repo.UpdateQuiz(ctx, &quiz.Quiz{ID: "quz_x", TenantID: tenant, Version: 2}, 1); !errors.As(err, &e) || e.Code != lessonplan.CodeNotFound {
		t.Fatalf("quiz inexistente: %v", err)
	}

	other, _ := quiz.New("quz_2", "sch_outra", "usr_ana", quiz.Input{Title: "Planetas da outra"}, ids, t0)
	_ = repo.InsertQuiz(ctx, other)
	list, err := repo.ListQuizzes(ctx, tenant, "usr_ana", ports.QuizFilter{Text: "planeta"})
	if err != nil || len(list) != 1 || list[0].ID != "quz_1" {
		t.Fatalf("lista com busca: %+v %v", list, err)
	}
	if _, err := repo.FindQuizByID(ctx, tenant, "quz_2"); !errors.As(err, &e) || e.Code != lessonplan.CodeNotFound {
		t.Fatalf("quiz de outra escola: %v", err)
	}

	cur, _ := repo.FindQuizByID(ctx, tenant, "quz_1")
	_ = cur.Trash(t0)
	if err := repo.UpdateQuiz(ctx, cur, 2); err != nil {
		t.Fatal(err)
	}
	active, _ := repo.ListQuizzes(ctx, tenant, "", ports.QuizFilter{})
	trash, _ := repo.ListQuizzes(ctx, tenant, "", ports.QuizFilter{Trashed: true})
	if len(active) != 0 || len(trash) != 1 || trash[0].DeletedAt == nil {
		t.Fatalf("ativos %d, lixeira %d", len(active), len(trash))
	}

	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 8)...)
	img, _ := quiz.NewImage("qim_1", tenant, "usr_ana", png, t0)
	if err := repo.InsertQuizImage(ctx, img); err != nil {
		t.Fatal(err)
	}
	back, err := repo.FindQuizImage(ctx, tenant, "qim_1")
	if err != nil || back.ContentType != "image/png" || len(back.Data) != len(png) {
		t.Fatalf("imagem: %+v %v", back, err)
	}
	if _, err := repo.FindQuizImage(ctx, "sch_outra", "qim_1"); err == nil {
		t.Fatal("imagem lida por outra escola")
	}
}
