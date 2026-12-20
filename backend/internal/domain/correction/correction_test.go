package correction

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestAutoGradeScoresObjectiveAndLeavesOpenPending(t *testing.T) {
	item, err := New("c1", "t1", "a1", "s1", "cl1", []Item{
		{Prompt: "1/2 de 8", Type: question.TypeMCQ, Answer: "4", Points: 1},
		{Prompt: "Explique", Type: question.TypeOpen, Answer: "definição", Points: 2},
	}, []Answer{{ItemIndex: 0, Text: "4"}, {ItemIndex: 1, Text: "metade"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	item.AutoGrade(time.Now())
	if item.Items[0].Score != 1 || item.Items[0].Status != ItemGraded {
		t.Fatalf("objetiva = %+v", item.Items[0])
	}
	if item.Items[1].Status != ItemPending {
		t.Fatalf("discursiva = %+v", item.Items[1])
	}
	if item.Status != StatusPending {
		t.Fatalf("status = %s", item.Status)
	}
}

func TestTeacherGradeOpenAndRelease(t *testing.T) {
	now := time.Now()
	item, err := New("c1", "t1", "a1", "s1", "cl1", []Item{
		{Prompt: "Explique", Type: question.TypeOpen, Answer: "definição", Points: 2},
	}, []Answer{{ItemIndex: 0, Text: "é metade"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	item.AutoGrade(now)
	if err := item.GradeItem(0, 1.5, "Bom exemplo.", now); err != nil {
		t.Fatal(err)
	}
	if err := item.Conclude("Continue praticando.", now); err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusGraded || item.Score != 1.5 || item.Feedback != "Continue praticando." {
		t.Fatalf("conclusão = %+v", item)
	}
}

func TestGradeRejectsScoreAboveMax(t *testing.T) {
	item, err := New("c1", "t1", "a1", "s1", "cl1", []Item{
		{Prompt: "Explique", Type: question.TypeOpen, Points: 2},
	}, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := item.GradeItem(0, 3, "", time.Now()); err == nil {
		t.Fatal("nota acima do máximo deveria falhar")
	}
}
