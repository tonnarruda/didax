package question_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestNewValidaQuestao(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		in   question.Input
		ok   bool
	}{
		{"válida", question.Input{Prompt: "Quanto é 2 + 2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4", Difficulty: question.DifficultyEasy, Subject: "Matemática", Grade: "5º ano"}, true},
		{"enunciado obrigatório", question.Input{Type: question.TypeOpen, Difficulty: question.DifficultyEasy}, false},
		{"tipo inválido", question.Input{Prompt: "Explique.", Type: "essay", Difficulty: question.DifficultyEasy}, false},
		{"mcq exige alternativas", question.Input{Prompt: "Escolha.", Type: question.TypeMCQ, Answer: "A", Difficulty: question.DifficultyEasy}, false},
		{"resposta deve estar nas alternativas", question.Input{Prompt: "Escolha.", Type: question.TypeMCQ, Choices: []string{"A", "B"}, Answer: "C", Difficulty: question.DifficultyEasy}, false},
		{"dificuldade inválida", question.Input{Prompt: "Explique.", Type: question.TypeOpen, Difficulty: "extreme"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := question.New("q_1", "sch_a", "usr_ana", tt.in, now)
			if tt.ok && err != nil {
				t.Fatalf("New() erro = %v", err)
			}
			if !tt.ok && lessonplan.CodeOf(err) != lessonplan.CodeValidation {
				t.Fatalf("New() erro = %v, quer validation_failed", err)
			}
			if tt.ok && (got.CreatedAt != now || got.UpdatedAt != now) {
				t.Fatalf("datas = %+v", got)
			}
		})
	}
}

func TestUpdateAplicaCamposEValida(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	q, err := question.New("q_1", "sch_a", "usr_ana", question.Input{
		Prompt: "Explique frações.", Type: question.TypeOpen, Difficulty: question.DifficultyMedium,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	prompt := "Explique números primos."
	if err := q.Update(question.Patch{Prompt: &prompt}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if q.Prompt != prompt || !q.UpdatedAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("questão = %+v", q)
	}
	invalid := question.Type("inválido")
	if err := q.Update(question.Patch{Type: &invalid}, now.Add(2*time.Hour)); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() erro = %v", err)
	}
	if q.Type != question.TypeOpen {
		t.Fatal("atualização inválida alterou a questão")
	}
}

func TestUpdateAllFields(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	q, _ := question.New("q_1", "sch_a", "usr_ana", question.Input{
		Prompt: "Explique.", Type: question.TypeOpen, Difficulty: question.DifficultyEasy,
	}, now)
	prompt := "Escolha."
	typ := question.TypeMCQ
	choices := []string{"A", "B"}
	answer := "A"
	diff := question.DifficultyHard
	subject := "Mat"
	grade := "5º"
	skills := []string{"EF05MA03"}
	tags := []string{"frações"}
	if err := q.Update(question.Patch{
		Prompt: &prompt, Type: &typ, Choices: &choices, Answer: &answer,
		Difficulty: &diff, Subject: &subject, Grade: &grade, SkillCodes: &skills, Tags: &tags,
	}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if q.Type != typ || q.Answer != answer || q.Difficulty != diff {
		t.Fatalf("Update() = %+v", q)
	}
}
