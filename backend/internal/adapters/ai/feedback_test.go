package ai

import (
	"context"
	"testing"
)

func TestFakeSuggestsFeedbackWithoutFinalGrade(t *testing.T) {
	got, err := Fake{}.SuggestFeedback(context.Background(), FeedbackInput{
		Title: "Frações", Answers: []string{"4", "parte de um todo"},
	})
	if err != nil || got == "" {
		t.Fatalf("feedback = %q %v", got, err)
	}
}
