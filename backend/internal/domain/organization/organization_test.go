package organization

import (
	"strings"
	"testing"
)

func TestTransitions(t *testing.T) {
	ok := [][2]Status{{StatusProspect, StatusOnboarding}, {StatusOnboarding, StatusActive}, {StatusActive, StatusSuspended}, {StatusSuspended, StatusActive}, {StatusActive, StatusCanceled}, {StatusCanceled, StatusOnboarding}}
	for _, c := range ok {
		if !CanMove(c[0], c[1]) {
			t.Errorf("%s → %s deveria valer", c[0], c[1])
		}
	}
	bad := [][2]Status{{StatusCanceled, StatusActive}, {StatusActive, StatusProspect}, {StatusActive, StatusActive}, {StatusSuspended, StatusOnboarding}}
	for _, c := range bad {
		if CanMove(c[0], c[1]) {
			t.Errorf("%s → %s não deveria valer", c[0], c[1])
		}
	}
}

func TestProfileValidate(t *testing.T) {
	p := Profile{Name: " Rede Alfa ", CNPJ: "11.222.333/0001-81", Email: "Contato@Alfa.com.br", Address: struct2()}.Normalize()
	if err := p.Validate(); err != nil {
		t.Fatalf("válido recusado: %v", err)
	}
	if p.CNPJ != "11222333000181" || p.Email != "contato@alfa.com.br" || p.Name != "Rede Alfa" {
		t.Fatalf("normalização = %+v", p)
	}
	bad := Profile{CNPJ: "11222333000100", Email: "x@", Notes: strings.Repeat("a", MaxNotes+1)}.Normalize()
	err := bad.Validate()
	for _, f := range []string{"name", "cnpj", "email", "notes"} {
		if err == nil || !strings.Contains(errFields(err), f) {
			t.Errorf("faltou erro em %s: %v", f, err)
		}
	}
}

func TestDiffShowsBeforeAfter(t *testing.T) {
	d := Diff(Profile{Name: "A", Notes: "x"}, Profile{Name: "B", Notes: "y"})
	if !strings.Contains(d, `nome: "A" → "B"`) || !strings.Contains(d, "observações internas") || strings.Contains(d, `"x"`) {
		t.Fatalf("diff = %s", d)
	}
}
