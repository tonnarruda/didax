package ai

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestFakeGenerateQuestionsBuildsRequestedType(t *testing.T) {
	items, err := Fake{}.GenerateQuestions(context.Background(), QuestionInput{
		Subject: "Matemática", Grade: "5º ano", Theme: "Frações", Count: 2, Type: question.TypeTrueFalse,
	})
	if err != nil || len(items) != 2 {
		t.Fatalf("gerar = %+v %v", items, err)
	}
	if items[0].Type != question.TypeTrueFalse || items[0].Answer != "true" || items[0].Prompt == "" {
		t.Fatalf("questão = %+v", items[0])
	}
}
