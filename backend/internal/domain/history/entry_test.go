package history_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/history"
)

func TestNewRequiresActionAndActor(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if _, err := history.New("h1", "t1", "", "Ana", "professor", "calendario.alterar", "Aula", now); err == nil {
		t.Fatal("ator vazio deveria falhar")
	}
	if _, err := history.New("h1", "t1", "u1", "Ana", "professor", "", "Aula", now); err == nil {
		t.Fatal("ação vazia deveria falhar")
	}
	entry, err := history.New("h1", "t1", "u1", "Ana", "professor", "calendario.alterar", "Aula de frações", now)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Group() != "calendario" {
		t.Fatalf("grupo = %s", entry.Group())
	}
}
