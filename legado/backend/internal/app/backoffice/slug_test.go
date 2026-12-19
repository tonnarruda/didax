package backoffice_test

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
)

// IM-05: ID de turma determinístico por escola e código, sem diferenciar caixa.
func TestClassIDDeterministic(t *testing.T) {
	a := backoffice.ClassID("sch_a", "5A")
	if a != backoffice.ClassID("sch_a", " 5a ") {
		t.Fatal("mesmo código em caixa diferente deveria dar o mesmo ID")
	}
	if a == backoffice.ClassID("sch_b", "5A") {
		t.Fatal("escolas diferentes não podem colidir")
	}
	if !strings.HasPrefix(a, "cls_") || len(a) != 20 {
		t.Fatalf("formato = %q", a)
	}
}
