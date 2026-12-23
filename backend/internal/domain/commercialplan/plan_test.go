package commercialplan

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func TestDefaultsAreValid(t *testing.T) {
	for _, p := range Defaults() {
		if err := p.Normalize().Validate(); err != nil {
			t.Fatalf("%s: %v", p.Name, err)
		}
	}
}

// COM-001: R$ 4,90 por aluno, mínimo R$ 990.
func TestMonthlyCentsUsesMinimum(t *testing.T) {
	core := Defaults()[0].Terms
	if v := core.MonthlyCents(100); v != 99_000 {
		t.Fatalf("100 alunos = %d, queria o mínimo", v)
	}
	if v := core.MonthlyCents(400); v != 196_000 {
		t.Fatalf("400 alunos = %d", v)
	}
	if v := (Terms{Pricing: Fixed, FixedCents: 5}).MonthlyCents(1000); v != 5 {
		t.Fatalf("fixo = %d", v)
	}
}

func TestValidateRejects(t *testing.T) {
	err := Plan{Package: "x", Terms: Terms{Pricing: PerStudent, Periodicity: "semanal"}, Addons: []string{"video"}, Status: "x"}.Validate()
	for _, f := range []string{"name", "modules", "price_per_student_cents", "periodicity", "addons", "status"} {
		if err == nil || !strings.Contains(err.Error()+fieldsOf(err), f) {
			t.Errorf("sem erro em %s", f)
		}
	}
	// Plano montado por recurso (DIDAX-COM-004): a lista manda e precisa das
	// dependências.
	ok := Plan{Name: "Só ENEM", Modules: []school.Module{school.ModuleRedacaoEnem}, Terms: Terms{Pricing: Fixed, FixedCents: 100, Periodicity: Monthly}}.Normalize()
	if err := ok.Validate(); err != nil {
		t.Fatalf("plano avulso recusado: %v", err)
	}
	if got := ok.ModuleList(); len(got) != 1 || got[0] != school.ModuleRedacaoEnem {
		t.Fatalf("ModuleList = %v", got)
	}
	// Combinação livre (2026-12-23): correção sem avaliações salva; a tela avisa.
	free := ok
	free.Modules = []school.Module{school.ModuleCorrecao}
	if err := free.Validate(); err != nil {
		t.Fatalf("combinação livre recusada: %v", err)
	}
	empty := ok
	empty.Modules, empty.Package = []school.Module{"quiz"}, ""
	if err := empty.Validate(); err == nil {
		t.Fatal("recurso desconhecido aceito")
	}
	legacy := Plan{Package: school.PackageCore, Addons: []string{"fluencia"}}
	if got := legacy.ModuleList(); len(got) != 7 {
		t.Fatalf("plano antigo Core + Letramento = %v", got)
	}
	if d := TermsDiff(Terms{PricePerStudentCents: 490}, Terms{PricePerStudentCents: 550}); !strings.Contains(d, "490 → 550") {
		t.Fatalf("diff = %s", d)
	}
}
