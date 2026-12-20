package memory

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestQuestionStoreKeepsTenant(t *testing.T) {
	store := New()
	ctx := context.Background()
	item, err := question.New("q1", "t1", "u1", question.Input{Prompt: "Enunciado", Type: question.TypeOpen, Difficulty: question.DifficultyEasy}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertQuestion(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindQuestion(ctx, "t2", item.ID); err == nil {
		t.Fatal("questão de outra escola não pode aparecer")
	}
}
