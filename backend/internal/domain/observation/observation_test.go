package observation

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

func TestObservationRequiresText(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	author := Author{ID: "p", Name: "Prof. Ana", Role: identity.RoleProfessor}
	if _, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "t", "c", "s", author, "  ", now); err == nil {
		t.Fatal("observação vazia deveria falhar")
	}
	got, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "t", "c", "s", author, "Leu com fluência.", now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "Leu com fluência." {
		t.Fatalf("texto = %q", got.Text)
	}
}
