package assessment

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestNewRejectsEmptyTitle(t *testing.T) {
	_, err := New("a1", "t1", "u1", Input{Subject: "Matemática", Grade: "5º ano"}, OriginManual, time.Now())
	if err == nil {
		t.Fatal("avaliação sem título deveria falhar")
	}
}

func TestPublishRequiresItemsAndClass(t *testing.T) {
	now := time.Now()
	item, err := New("a1", "t1", "u1", Input{
		Title: "Frações", Subject: "Matemática", Grade: "5º ano",
		Items: []Item{{Prompt: "Quanto é 1/2 de 8?", Type: question.TypeMCQ, Choices: []string{"2", "4"}, Answer: "4", Points: 1}},
	}, OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := item.Publish(now); err == nil {
		t.Fatal("publicar sem turma deveria falhar")
	}
	item.ClassIDs = []string{"c1"}
	item.Items = nil
	if err := item.Publish(now); err == nil {
		t.Fatal("publicar sem questão deveria falhar")
	}
	item.Items = []Item{{Prompt: "Quanto é 1/2 de 8?", Type: question.TypeMCQ, Choices: []string{"2", "4"}, Answer: "4", Points: 1}}
	if err := item.Publish(now); err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusPublished {
		t.Fatalf("status = %s", item.Status)
	}
}

func TestUpdateDraftAndApplication(t *testing.T) {
	now := time.Now()
	item, err := New("a1", "t1", "u1", Input{Title: "Frações", Subject: "Matemática", Grade: "5º ano"}, OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	title := "Frações equivalentes"
	mode := ApplicationHybrid
	if err := item.Update(Patch{Title: &title, Application: &mode}, now); err != nil {
		t.Fatal(err)
	}
	if item.Title != title || item.Application != ApplicationHybrid {
		t.Fatalf("update = %+v", item)
	}
}

func TestStripAnswersHidesKey(t *testing.T) {
	item := Assessment{Items: []Item{{Prompt: "Q", Type: question.TypeMCQ, Choices: []string{"A", "B"}, Answer: "A"}}}
	got := item.StudentView()
	if got.Items[0].Answer != "" {
		t.Fatal("aluno não pode ver o gabarito")
	}
}
