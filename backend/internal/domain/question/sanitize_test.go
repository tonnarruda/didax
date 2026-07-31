package question_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestSanitizeAI(t *testing.T) {
	defaults := question.Input{
		Subject: "Matemática", Grade: "1º ano", Difficulty: question.DifficultyMedium,
	}

	tests := []struct {
		name string
		in   question.Input
		want question.Input
	}{
		{
			name: "vf português",
			in:   question.Input{Prompt: "X?", Type: question.TypeTrueFalse, Answer: "Verdadeiro"},
			want: question.Input{Prompt: "X?", Type: question.TypeTrueFalse, Answer: "true", Difficulty: question.DifficultyMedium, Subject: "Matemática", Grade: "1º ano"},
		},
		{
			name: "mcq por letra",
			in: question.Input{
				Prompt: "Y?", Type: question.TypeMCQ, Choices: []string{"4", "3", "7", "1"}, Answer: "C",
			},
			want: question.Input{
				Prompt: "Y?", Type: question.TypeMCQ, Choices: []string{"4", "3", "7", "1"}, Answer: "7",
				Difficulty: question.DifficultyMedium, Subject: "Matemática", Grade: "1º ano",
			},
		},
		{
			name: "mcq resposta com prefixo",
			in: question.Input{
				Prompt: "Y?", Type: question.TypeMCQ,
				Choices: []string{"4", "3", "7", "1"}, Answer: "C) 7",
			},
			want: question.Input{
				Prompt: "Y?", Type: question.TypeMCQ, Choices: []string{"4", "3", "7", "1"}, Answer: "7",
				Difficulty: question.DifficultyMedium, Subject: "Matemática", Grade: "1º ano",
			},
		},
		{
			name: "mcq case-insensitive",
			in: question.Input{
				Prompt: "Y?", Type: question.TypeMCQ,
				Choices: []string{"Paris", "Londres"}, Answer: "paris",
			},
			want: question.Input{
				Prompt: "Y?", Type: question.TypeMCQ, Choices: []string{"Paris", "Londres"}, Answer: "Paris",
				Difficulty: question.DifficultyMedium, Subject: "Matemática", Grade: "1º ano",
			},
		},
		{
			name: "open limpa choices",
			in: question.Input{
				Prompt: "Explique.", Type: question.TypeOpen, Choices: []string{"a"}, Answer: "texto",
				Difficulty: question.DifficultyHard, Subject: "História", Grade: "5º ano",
			},
			want: question.Input{
				Prompt: "Explique.", Type: question.TypeOpen, Answer: "texto",
				Difficulty: question.DifficultyHard, Subject: "História", Grade: "5º ano",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := question.SanitizeAI(tt.in, defaults)
			if err := question.ValidateInput(got); err != nil {
				t.Fatalf("ValidateInput() = %v", err)
			}
			if got.Answer != tt.want.Answer {
				t.Fatalf("Answer = %q, want %q", got.Answer, tt.want.Answer)
			}
			if got.Difficulty != tt.want.Difficulty {
				t.Fatalf("Difficulty = %q, want %q", got.Difficulty, tt.want.Difficulty)
			}
			if got.Subject != tt.want.Subject || got.Grade != tt.want.Grade {
				t.Fatalf("Subject/Grade = %q/%q", got.Subject, got.Grade)
			}
			if len(got.Choices) != len(tt.want.Choices) {
				t.Fatalf("Choices = %#v, want %#v", got.Choices, tt.want.Choices)
			}
			for i := range tt.want.Choices {
				if got.Choices[i] != tt.want.Choices[i] {
					t.Fatalf("Choices = %#v, want %#v", got.Choices, tt.want.Choices)
				}
			}
		})
	}
}

func TestSanitizeAIMoreVariants(t *testing.T) {
	defaults := question.Input{Subject: "Mat", Grade: "5º ano", Difficulty: question.DifficultyEasy}
	got := question.SanitizeAI(question.Input{
		Prompt: "X?", Type: question.TypeTrueFalse, Answer: "Falso",
	}, defaults)
	if got.Answer != "false" {
		t.Fatalf("Answer = %q", got.Answer)
	}
	got = question.SanitizeAI(question.Input{
		Prompt: "Y?", Type: question.TypeMCQ, Choices: []string{"A) Um", "B) Dois"}, Answer: "B.",
	}, defaults)
	if got.Answer != "B) Dois" {
		t.Fatalf("matchByLetter prefix = %q", got.Answer)
	}
	got = question.SanitizeAI(question.Input{
		Prompt: "Z?", Type: question.TypeMCQ, Choices: []string{"10", "20"}, Answer: "desconhecido",
	}, question.Input{})
	if got.Answer != "desconhecido" {
		t.Fatalf("answer desconhecido = %q", got.Answer)
	}
}
