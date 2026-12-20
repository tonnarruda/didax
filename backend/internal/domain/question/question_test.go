package question

import (
	"testing"
	"time"
)

func TestNewRejectsEmptyPrompt(t *testing.T) {
	_, err := New("q1", "t1", "u1", Input{Type: TypeOpen, Difficulty: DifficultyMedium, Prompt: "  "}, time.Now())
	if err == nil {
		t.Fatal("questão sem enunciado deveria falhar")
	}
}

func TestNewAcceptsThreeTypes(t *testing.T) {
	now := time.Now()
	mcq, err := New("q1", "t1", "u1", Input{
		Prompt: "Quanto é 1/2 de 8?", Type: TypeMCQ, Difficulty: DifficultyEasy,
		Choices: []string{"2", "4", "8"}, Answer: "4", Subject: "Matemática", Grade: "5º ano",
		SkillCodes: []string{"EF05MA03"},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if mcq.Type != TypeMCQ || mcq.Answer != "4" || len(mcq.SkillCodes) != 1 {
		t.Fatalf("múltipla escolha = %+v", mcq)
	}
	open, err := New("q2", "t1", "u1", Input{
		Prompt: "Explique o que é fração.", Type: TypeOpen, Difficulty: DifficultyMedium,
	}, now)
	if err != nil || open.Type != TypeOpen {
		t.Fatalf("discursiva = %+v %v", open, err)
	}
	tf, err := New("q3", "t1", "u1", Input{
		Prompt: "1/2 é maior que 1/4.", Type: TypeTrueFalse, Difficulty: DifficultyHard, Answer: "true",
	}, now)
	if err != nil || tf.Answer != "true" {
		t.Fatalf("verdadeiro ou falso = %+v %v", tf, err)
	}
}

func TestNewRejectsInvalidChoiceAndAnswer(t *testing.T) {
	now := time.Now()
	if _, err := New("q1", "t1", "u1", Input{
		Prompt: "Escolha", Type: TypeMCQ, Difficulty: DifficultyEasy, Choices: []string{"A"}, Answer: "A",
	}, now); err == nil {
		t.Fatal("múltipla escolha com uma alternativa deveria falhar")
	}
	if _, err := New("q1", "t1", "u1", Input{
		Prompt: "Escolha", Type: TypeMCQ, Difficulty: DifficultyEasy, Choices: []string{"A", "B"}, Answer: "C",
	}, now); err == nil {
		t.Fatal("gabarito fora das alternativas deveria falhar")
	}
	if _, err := New("q1", "t1", "u1", Input{
		Prompt: "Afirmação", Type: TypeTrueFalse, Difficulty: DifficultyEasy, Answer: "talvez",
	}, now); err == nil {
		t.Fatal("verdadeiro ou falso com gabarito inválido deveria falhar")
	}
}

func TestUpdateChangesPromptAndSkills(t *testing.T) {
	now := time.Now()
	item, err := New("q1", "t1", "u1", Input{
		Prompt: "Original", Type: TypeOpen, Difficulty: DifficultyEasy,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	prompt := "Revisado"
	skills := []string{"EF05MA03"}
	if err := item.Update(Patch{Prompt: &prompt, SkillCodes: &skills}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if item.Prompt != "Revisado" || len(item.SkillCodes) != 1 || item.SkillCodes[0] != "EF05MA03" {
		t.Fatalf("atualização = %+v", item)
	}
}
