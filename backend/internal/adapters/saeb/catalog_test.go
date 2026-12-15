package saeb

import (
	"testing"
)

func TestCycleGrade(t *testing.T) {
	cases := map[string]int{
		"1º ano": 2, "2º ano": 2, "3º ano": 5, "4º ano": 5, "5º ano": 5,
		"6º ano": 9, "9º ano": 9, "1º ano EM": 0, "3º ano EM": 0,
		"Infantil 5": 0, "": 0, "Turma Azul": 0,
	}
	for grade, want := range cases {
		if got := CycleGrade(grade); got != want {
			t.Errorf("CycleGrade(%q) = %d, want %d", grade, got, want)
		}
	}
}

func TestComponentsFor(t *testing.T) {
	if !ComponentsFor("História")["CH"] || !ComponentsFor("Geografia")["CH"] {
		t.Fatal("História e Geografia devem cair em Ciências Humanas")
	}
	if !ComponentsFor("Português")["LP"] || !ComponentsFor("Ciências")["CN"] {
		t.Fatal("Português → LP, Ciências → CN")
	}
	if ComponentsFor("Ensino Religioso") != nil || ComponentsFor("Biologia") != nil {
		t.Fatal("disciplina fora do Saeb não tem componente")
	}
}

func TestNormalizeCodeKeepsPunctuation(t *testing.T) {
	if NormalizeCode(" 5n1.11 ") != "5N1.11" {
		t.Fatalf("got %q", NormalizeCode(" 5n1.11 "))
	}
	if NormalizeCode("5N1.11") == NormalizeCode("5N11.1") {
		t.Fatal("ponto não pode sumir: 5N1.11 e 5N11.1 seriam iguais")
	}
}

// O arquivo real: cada área do Saeb alinhado à BNCC presente, códigos únicos,
// e só Matemática com código oficial.
func TestRealCatalog(t *testing.T) {
	cat, _, err := LoadFirst("../../../data/saeb.json")
	if err != nil {
		t.Fatal(err)
	}
	if cat.Len() < 300 {
		t.Fatalf("catálogo pequeno demais: %d", cat.Len())
	}
	seen := map[string]bool{}
	byComp := map[string]int{}
	for _, d := range cat.Items() {
		if seen[d.Code] {
			t.Fatalf("código repetido: %s", d.Code)
		}
		seen[d.Code] = true
		byComp[d.Component]++
		if d.Description == "" || d.Matrix != Matrix || d.Source == "" {
			t.Fatalf("descritor incompleto: %+v", d)
		}
		if d.Grade != 2 && d.Grade != 5 && d.Grade != 9 {
			t.Fatalf("ano fora da matriz: %+v", d)
		}
		if d.OfficialCode != (d.Component == "MT") {
			t.Fatalf("só Matemática tem código oficial: %+v", d)
		}
	}
	for _, comp := range []string{"MT", "LP", "AR", "EF", "LI", "CN", "CH"} {
		if byComp[comp] == 0 {
			t.Fatalf("componente %s ausente", comp)
		}
	}
	d, ok := cat.Lookup("5n1.1")
	if !ok || d.KnowledgeAxis != "Números" || d.Grade != 5 {
		t.Fatalf("5N1.1: %+v %v", d, ok)
	}
	// 4º ano de Matemática usa a matriz do 5º; nada do 2º nem do 9º.
	got := cat.Search(Query{Subject: "Matemática", Grade: "4º ano", Limit: 100})
	if len(got) == 0 {
		t.Fatal("4º ano de Matemática sem descritor")
	}
	for _, d := range got {
		if d.Grade != 5 || d.Component != "MT" {
			t.Fatalf("fora do recorte: %+v", d)
		}
	}
	if len(cat.Search(Query{Subject: "Matemática", Grade: "1º ano EM"})) != 0 {
		t.Fatal("Ensino Médio não tem matriz do Saeb alinhada à BNCC")
	}
	if len(cat.Search(Query{Subject: "Inglês", Grade: "4º ano"})) != 0 {
		t.Fatal("Inglês só é avaliado no 9º ano")
	}
	if len(cat.Search(Query{Subject: "História", Grade: "7º ano", Limit: 100})) != 18 {
		t.Fatal("Ciências Humanas do 9º ano tem 18 células")
	}
}
