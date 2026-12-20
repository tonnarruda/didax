package quiz_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

func TestQuizReadyTrashAndSession(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if _, err := quiz.New("q1", "t1", "u1", "", now); err == nil {
		t.Fatal("quiz sem título deveria falhar")
	}
	item, err := quiz.New("q1", "t1", "u1", "Frações", now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Ready() {
		t.Fatal("quiz sem pergunta não está pronto")
	}
	item.Questions = []quiz.Question{{
		ID: "qq1", Type: quiz.TypeQuiz, Prompt: "Quanto é 1/2 de 8?", Choices: []string{"2", "4", "6"}, Correct: 1, TimeLimit: 20,
	}}
	if !item.Ready() {
		t.Fatal("quiz com pergunta pronta deveria abrir sala")
	}
	item.Trash(now)
	if item.DeletedAt == nil {
		t.Fatal("lixeira deveria marcar a exclusão")
	}
	item.Restore(now)
	if item.DeletedAt != nil {
		t.Fatal("restaurar deveria tirar da lixeira")
	}
	session, err := quiz.OpenSession("s1", *item, "ABC123", now)
	if err != nil {
		t.Fatal(err)
	}
	if session.Code != "ABC123" || session.Status != quiz.SessionLobby {
		t.Fatalf("sala = %+v", session)
	}
	if err := session.Join("p1", "Aluno Demo", now); err != nil {
		t.Fatal(err)
	}
	if err := session.Start(now); err != nil {
		t.Fatal(err)
	}
	if err := session.Answer("p1", 1, now); err != nil {
		t.Fatal(err)
	}
	if session.Score("p1") != 1 {
		t.Fatalf("placar = %d", session.Score("p1"))
	}
}
