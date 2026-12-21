package commercialplan

import (
	"strings"
	"testing"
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
	for _, f := range []string{"name", "package", "price_per_student_cents", "periodicity", "addons", "status"} {
		if err == nil || !strings.Contains(err.Error()+fieldsOf(err), f) {
			t.Errorf("sem erro em %s", f)
		}
	}
	if d := TermsDiff(Terms{PricePerStudentCents: 490}, Terms{PricePerStudentCents: 550}); !strings.Contains(d, "490 → 550") {
		t.Fatalf("diff = %s", d)
	}
}
