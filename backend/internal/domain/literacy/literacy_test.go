package literacy_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func TestRubricPromptActivityAndSubmission(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if _, err := literacy.NewRubric("r1", "t1", "", now); err == nil {
		t.Fatal("rubrica sem nome deveria falhar")
	}
	rubric, err := literacy.NewRubric("r1", "t1", "Produção 5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	if rubric.Version != 1 {
		t.Fatalf("versão = %d", rubric.Version)
	}
	next := rubric.NextVersion(now)
	if next.Version != 2 || next.ID != rubric.ID {
		t.Fatalf("versão seguinte = %+v", next)
	}
	prompt, err := literacy.NewPrompt("p1", "t1", "u1", "O recreio", "narrativa", now)
	if err != nil {
		t.Fatal(err)
	}
	if prompt.Status != literacy.PromptDraft {
		t.Fatalf("proposta = %s", prompt.Status)
	}
	if err := prompt.Approve(now); err != nil {
		t.Fatal(err)
	}
	activity, err := literacy.NewActivity("a1", "t1", prompt.ID, "c1", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.Publish(now); err != nil {
		t.Fatal(err)
	}
	sub, err := literacy.NewSubmission("s1", "t1", activity.ID, "aluno1", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := sub.SaveDraft("Era uma vez o recreio.", now); err != nil {
		t.Fatal(err)
	}
	if err := sub.Submit(now); err != nil {
		t.Fatal(err)
	}
	if sub.Status != literacy.SubmissionSubmitted {
		t.Fatalf("entrega = %s", sub.Status)
	}
}
