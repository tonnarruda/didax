package intervention_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
)

func TestNewAndStatus(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if _, err := intervention.New("i1", "t1", "", "Matemática", "Reforço", []string{"EF05MA03"}, []string{"s1"}, "u1", now); err == nil {
		t.Fatal("turma vazia deveria falhar")
	}
	item, err := intervention.New("i1", "t1", "c1", "Matemática", "Reforço de frações", []string{"EF05MA03"}, []string{"s1"}, "u1", now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != intervention.StatusActive {
		t.Fatalf("status = %s", item.Status)
	}
	if err := item.SetStatus(intervention.StatusDone, now); err != nil {
		t.Fatal(err)
	}
	if item.Status != intervention.StatusDone {
		t.Fatalf("depois = %s", item.Status)
	}
}
