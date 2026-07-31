package httpapi

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestAssessmentDTOHelpers(t *testing.T) {
	items := toAssessmentItems([]assessmentItemRequest{{
		QuestionID: "q1", Prompt: "Pergunta", Type: question.TypeOpen,
		Choices: []string{"a"}, Answer: "x", Points: 2,
		Difficulty: question.DifficultyEasy, SkillCodes: []string{"EF09MA01"},
	}})
	if len(items) != 1 || items[0].Prompt != "Pergunta" {
		t.Fatalf("items = %+v", items)
	}

	now := time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)
	doc, err := assessment.New("a1", "t", "u", assessment.Input{
		Title: "Prova", Subject: "Mat", Grade: "9º",
		Items: items, ClassIDs: []string{"cls_1"}, Rubric: "rubrica",
	}, assessment.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	resp := newAssessmentResponse(doc)
	if resp.ID != "a1" || len(resp.Items) != 1 || resp.Items[0].QuestionID != "q1" {
		t.Fatalf("response = %+v", resp)
	}
}
