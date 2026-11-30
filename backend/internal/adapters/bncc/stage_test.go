package bncc_test

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
)

// Catálogo real: o bug de prod era "Infantil 5" virar 5º ano do fundamental.
func loadReal(t *testing.T) *bncc.Catalog {
	t.Helper()
	c, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return c
}

func allPrefix(t *testing.T, items []bncc.Skill, prefix string) {
	t.Helper()
	if len(items) == 0 {
		t.Fatalf("nenhum item; queria %s", prefix)
	}
	for _, s := range items {
		if !strings.HasPrefix(s.Code, prefix) {
			t.Fatalf("veio %s; queria só %s", s.Code, prefix)
		}
	}
}

func TestSearchInfantilTrazTodaAEtapa(t *testing.T) {
	c := loadReal(t)
	// Etapa explícita: qualquer série e qualquer disciplina, só EI, os 93.
	got := c.Search(bncc.Query{Stage: "EI", Subject: "Matemática", Grade: "Turma Azul", Limit: 100})
	allPrefix(t, got, "EI")
	if len(got) != 93 {
		t.Fatalf("Infantil trouxe %d objetivos; a BNCC tem 93", len(got))
	}
	// Sem etapa, a série "Infantil 5" já basta (turmas antigas).
	allPrefix(t, c.Search(bncc.Query{Subject: "Matemática", Grade: "Infantil 5", Limit: 100}), "EI")
	// Busca por código e por palavra dentro do Infantil.
	allPrefix(t, c.Search(bncc.Query{Q: "EI03", Grade: "Infantil 5", Limit: 40}), "EI03")
	allPrefix(t, c.Search(bncc.Query{Q: "corpo", Stage: "EI", Subject: "Português", Limit: 40}), "EI")
}

func TestSearchFundamentalEMedioSeguemASerie(t *testing.T) {
	c := loadReal(t)
	allPrefix(t, c.Search(bncc.Query{Stage: "EF", Subject: "Matemática", Grade: "5º ano", Limit: 40}), "EF05MA")
	for _, s := range c.Search(bncc.Query{Stage: "EM", Subject: "Matemática", Grade: "1º ano", Limit: 40}) {
		if !strings.HasPrefix(s.Code, "EM") {
			t.Fatalf("Médio trouxe %s", s.Code)
		}
	}
	// Falsificação: Fundamental nunca traz objetivo do Infantil.
	for _, s := range c.Search(bncc.Query{Q: "corpo", Stage: "EF", Limit: 100}) {
		if strings.HasPrefix(s.Code, "EI") {
			t.Fatalf("Fundamental trouxe %s", s.Code)
		}
	}
}

func TestSearchSkillsInfantilIgnoraDisciplina(t *testing.T) {
	c := loadReal(t)
	got := c.SearchSkills("", "EI", "Educação Infantil", "Infantil 5", 150)
	if len(got) != 93 {
		t.Fatalf("recorte da IA no Infantil = %d, quer 93", len(got))
	}
	for _, s := range got {
		if !strings.HasPrefix(s.Code, "EI") {
			t.Fatalf("veio %s", s.Code)
		}
	}
}

func TestSearchInfantilGrupoDaSeriePrimeiro(t *testing.T) {
	c := loadReal(t)
	got := c.Search(bncc.Query{Stage: "EI", Grade: "Infantil 5", Limit: 100})
	if len(got) != 93 {
		t.Fatalf("trouxe %d; a etapa inteira tem 93", len(got))
	}
	// Os 32 do EI03 primeiro, depois os outros grupos (que continuam na lista).
	n := 0
	for n < len(got) && strings.HasPrefix(got[n].Code, "EI03") {
		n++
	}
	if n != 32 {
		t.Fatalf("EI03 no topo = %d, quer 32 (primeiro fora: %s)", n, got[n].Code)
	}
	for _, s := range got[n:] {
		if strings.HasPrefix(s.Code, "EI03") {
			t.Fatalf("%s fora do bloco do grupo", s.Code)
		}
	}
	// Limite pequeno: o corte vem depois da ordem, então só EI03.
	allPrefix(t, c.Search(bncc.Query{Stage: "EI", Grade: "Pré II", Limit: 10}), "EI03")
	// Maternal: EI02 primeiro.
	if g := c.Search(bncc.Query{Stage: "EI", Grade: "Maternal I", Limit: 5}); !strings.HasPrefix(g[0].Code, "EI02") {
		t.Fatalf("Maternal começou por %s", g[0].Code)
	}
	// Série sem grupo: ordem do catálogo (EI01 primeiro), etapa inteira.
	if g := c.Search(bncc.Query{Stage: "EI", Grade: "Turma Azul", Limit: 100}); len(g) != 93 || !strings.HasPrefix(g[0].Code, "EI01") {
		t.Fatalf("sem grupo: %d itens, primeiro %s", len(g), g[0].Code)
	}
	// Recorte da IA na mesma ordem.
	if s := c.SearchSkills("", "EI", "", "Infantil 5", 150); !strings.HasPrefix(s[0].Code, "EI03") || len(s) != 93 {
		t.Fatalf("recorte da IA: %d itens, primeiro %s", len(s), s[0].Code)
	}
}
