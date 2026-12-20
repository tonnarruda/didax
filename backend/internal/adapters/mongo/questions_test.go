package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestQuestionStoreKeepsTenant(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.EnsureQuestionIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := question.New(sys.NewID(), "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34", question.Input{
		Prompt: "Enunciado", Type: question.TypeOpen, Difficulty: question.DifficultyEasy,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertQuestion(ctx, *item); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindQuestion(ctx, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", item.ID); err == nil {
		t.Fatal("questão de outra escola não pode aparecer")
	}
	_ = store.DropQuestions(ctx)
}
