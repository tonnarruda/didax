package quizzes_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-020 QZ-06: briefing com padrões, validação e quiz gravado pronto para jogar.
func TestGenerate(t *testing.T) {
	f := setup()
	f.svc.WithAI(&ai.Fake{})
	q, err := f.svc.Generate(f.ctx, ana, quizzes.GenerateInput{Theme: "Sistema Solar", Grade: "6º ano"})
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Questions) != 10 || len(q.ReadyToPlay()) != 0 || q.OwnerID != "usr_ana" || q.Grade != "6º ano" {
		t.Fatalf("quiz gerado: %d perguntas, problemas %v", len(q.Questions), q.ReadyToPlay())
	}
	if _, err := f.svc.Get(f.ctx, ana, q.ID); err != nil {
		t.Fatalf("não foi gravado: %v", err)
	}
	for name, in := range map[string]quizzes.GenerateInput{
		"sem tema":     {Grade: "6º ano"},
		"sem ano":      {Theme: "x"},
		"quantidade 7": {Theme: "x", Grade: "6º", Count: 7},
		"dificuldade":  {Theme: "x", Grade: "6º", Difficulty: question.Difficulty("absurda")},
		"idioma":       {Theme: "x", Grade: "6º", Language: lessonplan.Language("fr")},
	} {
		if _, err := f.svc.Generate(f.ctx, ana, in); code(err) != lessonplan.CodeValidation {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := f.svc.Generate(f.ctx, aluno, quizzes.GenerateInput{Theme: "x", Grade: "6º"}); code(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno gerando: %v", err)
	}
}

// QZ-06: sem IA ligada, indisponível (não grava nada).
func TestGenerateWithoutAI(t *testing.T) {
	f := setup()
	if _, err := f.svc.Generate(f.ctx, ana, quizzes.GenerateInput{Theme: "x", Grade: "6º"}); code(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("sem IA: %v", err)
	}
	if list, _ := f.svc.List(f.ctx, ana, ports.QuizFilter{}); len(list) != 0 {
		t.Fatal("gravou quiz sem IA")
	}
}

// QZ-07: a proposta não grava; IDs e imagens que a IA não conhece saem.
func TestAIEditProposal(t *testing.T) {
	f := setup()
	f.svc.WithAI(&ai.Fake{})
	q, _ := f.svc.Create(f.ctx, ana, quiz.Input{Title: "Planetas", Questions: []quiz.Question{
		{Type: quiz.TypeQuiz, Prompt: "Maior?", Choices: []string{"Terra", "Júpiter"}, Correct: 1, TimeLimit: 30},
	}})
	p, err := f.svc.AIEdit(f.ctx, ana, q.ID, "Adicione uma de verdadeiro ou falso")
	if err != nil {
		t.Fatal(err)
	}
	if p.BaseVersion != 1 || p.Quiz.Version != 1 || len(p.Quiz.Questions) != 2 {
		t.Fatalf("proposta: base %d, %d perguntas", p.BaseVersion, len(p.Quiz.Questions))
	}
	if p.Quiz.Questions[0].ID != q.Questions[0].ID || p.Quiz.Questions[0].TimeLimit != 30 || p.Quiz.Questions[1].ID == "" {
		t.Fatalf("IDs na proposta: %+v", p.Quiz.Questions)
	}
	saved, _ := f.svc.Get(f.ctx, ana, q.ID)
	if len(saved.Questions) != 1 {
		t.Fatal("a proposta foi gravada sem confirmação")
	}
	if _, err := f.svc.AIEdit(f.ctx, ana, q.ID, "   "); code(err) != lessonplan.CodeValidation {
		t.Fatalf("pedido vazio: %v", err)
	}
	if _, err := f.svc.AIEdit(f.ctx, bia, q.ID, "mais difícil"); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("Bia editando quiz da Ana: %v", err)
	}
}
