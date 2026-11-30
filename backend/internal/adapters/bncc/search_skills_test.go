package bncc

import (
	"strings"
	"testing"
)

func loadReal(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load("../../../data/bncc.json")
	if err != nil {
		t.Fatalf("carregar bncc.json: %v", err)
	}
	return c
}

func codes(t *testing.T, c *Catalog, term, subject, grade string, limit int) []string {
	t.Helper()
	var out []string
	for _, s := range c.SearchSkills(term, "", subject, grade, limit) {
		out = append(out, s.Code)
	}
	return out
}

func TestSearchSkillsFractionsFifthGrade(t *testing.T) {
	c := loadReal(t)
	// A pergunta real do QA: os modelos citaram EF05MA06 e EF05MA07 como
	// "de frações" de memória. O catálogo devolve só as três que tratam disso.
	got := strings.Join(codes(t, c, "frações", "Matemática", "5º ano", 15), ",")
	if got != "EF05MA03,EF05MA04,EF05MA05" {
		t.Fatalf("frações 5º ano = %s", got)
	}
	// Mais palavras encontradas sobem na lista.
	if first := codes(t, c, "frações equivalentes", "Matemática", "5º ano", 15)[0]; first != "EF05MA04" {
		t.Fatalf("frações equivalentes: primeira = %s, quer EF05MA04", first)
	}
}

func TestSearchSkillsStemsPluralAndAccents(t *testing.T) {
	c := loadReal(t)
	for _, term := range []string{"porcentagem", "porcentagens", "PORCENTAGEM"} {
		if got := codes(t, c, term, "Matemática", "5º ano", 15); len(got) != 1 || got[0] != "EF05MA06" {
			t.Errorf("%q = %v, quer [EF05MA06]", term, got)
		}
	}
	if got := codes(t, c, "fração", "Matemática", "5º ano", 15); len(got) != 3 {
		t.Errorf("singular \"fração\" = %v, quer as 3 de frações", got)
	}
}

func TestSearchSkillsByCodeListAndHighSchool(t *testing.T) {
	c := loadReal(t)
	got := c.SearchSkills("ef05ma04", "", "", "", 15)
	if len(got) != 1 || got[0].Code != "EF05MA04" || got[0].Description != "Identificar frações equivalentes." ||
		got[0].Component != "Matemática" || got[0].Years != "5º ano" {
		t.Fatalf("código = %+v", got)
	}
	// Termo vazio com disciplina e ano lista o recorte (25 habilidades de Matemática no 5º ano).
	if n := len(codes(t, c, "", "Matemática", "5º ano", 40)); n != 25 {
		t.Fatalf("lista 5º ano Matemática = %d, quer 25", n)
	}
	em := c.SearchSkills("funções", "", "Matemática", "1º ano EM", 5)
	if len(em) == 0 || !strings.HasPrefix(em[0].Code, "EM13MAT") || em[0].Component != "Matemática e suas Tecnologias" || em[0].Years != "Ensino Médio" {
		t.Fatalf("ensino médio = %+v", em)
	}
}

func TestSearchSkillsNothingToSearch(t *testing.T) {
	c := loadReal(t)
	if got := c.SearchSkills("", "", "", "", 15); got != nil {
		t.Fatalf("sem termo nem recorte devolveu %d itens", len(got))
	}
	if got := c.SearchSkills("xyzinexistente", "", "Matemática", "5º ano", 15); len(got) != 0 {
		t.Fatalf("termo sem correspondência devolveu %v", got)
	}
}

func TestSearchSkillsUnknownSubjectReturnsNothing(t *testing.T) {
	c := loadReal(t)
	if got := c.SearchSkills("", "", "Robótica", "5º ano", 200); len(got) != 0 {
		t.Fatalf("disciplina fora do catálogo devolveu %d habilidades (de outras disciplinas)", len(got))
	}
	if got := c.SearchSkills("frações", "", "Robótica", "", 15); len(got) != 0 {
		t.Fatalf("disciplina fora do catálogo com termo devolveu %v", got)
	}
}
