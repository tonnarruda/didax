package ports_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestQuestionGenerationResolvedDifficulties(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   ports.QuestionGeneration
		want []question.Difficulty
	}{
		{
			name: "default medium",
			in:   ports.QuestionGeneration{},
			want: []question.Difficulty{question.DifficultyMedium},
		},
		{
			name: "single difficulty field",
			in:   ports.QuestionGeneration{Difficulty: question.DifficultyHard},
			want: []question.Difficulty{question.DifficultyHard},
		},
		{
			name: "prefers difficulties list",
			in: ports.QuestionGeneration{
				Difficulty: question.DifficultyHard,
				Difficulties: []question.Difficulty{
					question.DifficultyEasy, question.DifficultyMedium,
				},
			},
			want: []question.Difficulty{question.DifficultyEasy, question.DifficultyMedium},
		},
		{
			name: "dedupes and skips invalid",
			in: ports.QuestionGeneration{
				Difficulties: []question.Difficulty{
					question.DifficultyEasy, "x", question.DifficultyEasy, question.DifficultyHard,
				},
			},
			want: []question.Difficulty{question.DifficultyEasy, question.DifficultyHard},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tc.in.ResolvedDifficulties()
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d (%v)", len(got), len(tc.want), got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}
