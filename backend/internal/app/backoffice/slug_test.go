package backoffice_test

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// IM-06.
func TestGenerateUsername(t *testing.T) {
	cases := map[[2]string]string{
		{"Ana Beatriz Souza", "5A"}:       "ana.beatriz.souza.5a",
		{"  João  da Conceição ", "5º A"}: "joao.da.conceicao.5a",
		{"Maria-Clara O'Neil", "9B-MAT"}:  "maria.clara.o.neil.9bmat",
	}
	for in, want := range cases {
		got := backoffice.GenerateUsername(in[0], in[1])
		if got != want {
			t.Errorf("GenerateUsername(%q, %q) = %q, quer %q", in[0], in[1], got, want)
		}
		if !domainid.ValidUsername(got) {
			t.Errorf("%q não é um usuário válido", got)
		}
	}
	long := backoffice.GenerateUsername(strings.Repeat("Nome ", 30), "5A")
	if len(long) > 64 || !strings.HasSuffix(long, ".5a") || !domainid.ValidUsername(long) {
		t.Errorf("nome longo = %q (%d)", long, len(long))
	}
}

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
