package bncc_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
)

func TestSearchByCodeAndKeyword(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF04MA05","stage":"EF","description":"Utilizar e comparar diferentes representações de um mesmo número racional","years":"04","years_label":"4º ano","component":"MA","component_name":"Matemática"},
		{"code":"EF09HI03","stage":"EF","description":"Identificar as características das revoluções burguesas","years":"09","years_label":"9º ano","component":"HI","component_name":"História"},
		{"code":"EF05LP10","stage":"EF","description":"Ler e compreender textos de divulgação científica","years":"05","years_label":"5º ano","component":"LP","component_name":"Língua Portuguesa"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	byCode := cat.Search(bncc.Query{Q: "EF04MA05", Limit: 10})
	if len(byCode) != 1 || byCode[0].Code != "EF04MA05" {
		t.Fatalf("por código = %+v", byCode)
	}

	byWord := cat.Search(bncc.Query{Q: "revoluções", Limit: 10})
	if len(byWord) != 1 || byWord[0].Code != "EF09HI03" {
		t.Fatalf("por palavra = %+v", byWord)
	}
}

func TestSearchFiltersBySubjectAndGrade(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF04MA01","stage":"EF","description":"Números naturais","years":"04","years_label":"4º ano","component":"MA","component_name":"Matemática"},
		{"code":"EF04MA05","stage":"EF","description":"Frações equivalentes","years":"04","years_label":"4º ano","component":"MA","component_name":"Matemática"},
		{"code":"EF09MA01","stage":"EF","description":"Números reais","years":"09","years_label":"9º ano","component":"MA","component_name":"Matemática"},
		{"code":"EF04HI01","stage":"EF","description":"Fontes históricas","years":"04","years_label":"4º ano","component":"HI","component_name":"História"},
		{"code":"EF15MA05","stage":"EF","description":"Faixa 1 ao 5","years":"15","years_label":"1º ao 5º ano","component":"MA","component_name":"Matemática"},
		{"code":"EM13MAT101","stage":"EM","description":"Funções no EM","area":"MAT","area_name":"Matemática e suas Tecnologias"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	got := cat.Search(bncc.Query{
		Subject: "Matemática",
		Grade:   "4º ano",
		Limit:   20,
	})
	codes := map[string]bool{}
	for _, s := range got {
		codes[s.Code] = true
	}
	if !codes["EF04MA01"] || !codes["EF04MA05"] || !codes["EF15MA05"] {
		t.Fatalf("esperava MA do 4º (e faixa 15), got %v", codes)
	}
	if codes["EF09MA01"] || codes["EF04HI01"] || codes["EM13MAT101"] {
		t.Fatalf("filtrou mal: %v", codes)
	}
}

func TestSearchEMBySubjectAndGrade(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EM13MAT101","stage":"EM","description":"Funções","area":"MAT","area_name":"Matemática e suas Tecnologias"},
		{"code":"EM13LP01","stage":"EM","description":"Língua","area":"LP","area_name":"Língua Portuguesa"},
		{"code":"EF09MA01","stage":"EF","description":"EF","years":"09","component":"MA","component_name":"Matemática"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := cat.Search(bncc.Query{Subject: "Matemática", Grade: "1º ano EM", Limit: 10})
	if len(got) != 1 || got[0].Code != "EM13MAT101" {
		t.Fatalf("EM matemática = %+v", got)
	}
}

func TestSearchWithQAndFilters(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF04MA05","stage":"EF","description":"Frações equivalentes","years":"04","component":"MA","component_name":"Matemática"},
		{"code":"EF04MA01","stage":"EF","description":"Números naturais","years":"04","component":"MA","component_name":"Matemática"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := cat.Search(bncc.Query{Q: "frações", Subject: "Matemática", Grade: "4º ano", Limit: 10})
	if len(got) != 1 || got[0].Code != "EF04MA05" {
		t.Fatalf("got %+v", got)
	}
}

func TestSearchRespectsLimit(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF01MA01","stage":"EF","description":"frações um","years":"01","component":"MA"},
		{"code":"EF02MA01","stage":"EF","description":"frações dois","years":"02","component":"MA"},
		{"code":"EF03MA01","stage":"EF","description":"frações três","years":"03","component":"MA"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := cat.Search(bncc.Query{Q: "frações", Limit: 2})
	if len(got) != 2 {
		t.Fatalf("len = %d, quer 2", len(got))
	}
}

func TestSearchEnsinoMedioWithoutYearNumber(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF04MA01","stage":"EF","description":"Números EF","years":"04","years_label":"4º","component":"MA","component_name":"Matemática"},
		{"code":"EM13MAT101","stage":"EM","description":"Funções EM","area":"MAT","area_name":"Matemática e suas Tecnologias"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got := cat.Search(bncc.Query{Grade: "Ensino Médio", Limit: 10})
	if len(got) != 1 || got[0].Code != "EM13MAT101" {
		t.Fatalf("Ensino Médio sem ano = %+v, quer só EM", got)
	}
}

func TestSearchMatchesYearRanges(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF69MA01","stage":"EF","description":"Faixa 6 ao 9","years":"69","years_label":"6º ao 9º","component":"MA","component_name":"Matemática"},
		{"code":"EF12MA01","stage":"EF","description":"Faixa 1 e 2","years":"12","years_label":"1º e 2º","component":"MA","component_name":"Matemática"},
		{"code":"EF04MA01","stage":"EF","description":"Só 4","years":"04","years_label":"4º","component":"MA","component_name":"Matemática"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got69 := cat.Search(bncc.Query{Subject: "Matemática", Grade: "7º ano", Limit: 10})
	if len(got69) != 1 || got69[0].Code != "EF69MA01" {
		t.Fatalf("faixa 69 = %+v", got69)
	}
	got12 := cat.Search(bncc.Query{Subject: "Matemática", Grade: "2º ano", Limit: 10})
	codes := map[string]bool{}
	for _, item := range got12 {
		codes[item.Code] = true
	}
	if !codes["EF12MA01"] {
		t.Fatalf("faixa 12 deveria incluir 2º: %+v", got12)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := bncc.Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("quer erro para arquivo inexistente")
	}
}

func TestItemsAndLen(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF04MA01","stage":"EF","description":"Números","years":"04","component":"MA","component_name":"Matemática"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cat.Len() != 1 {
		t.Fatalf("Len() = %d", cat.Len())
	}
	items := cat.Items()
	if len(items) != 1 || items[0].Code != "EF04MA01" {
		t.Fatalf("Items() = %+v", items)
	}
	var nilCat *bncc.Catalog
	if nilCat.Len() != 0 || nilCat.Items() != nil || nilCat.Search(bncc.Query{Q: "x"}) != nil {
		t.Fatal("nil catalog deveria ser seguro")
	}
}

func TestSearchEmptyQueryAndFilters(t *testing.T) {
	path := writeFixture(t, `[
		{"code":"EF04MA01","stage":"EF","description":"Números","years":"04","component":"MA","component_name":"Matemática"}
	]`)
	cat, _ := bncc.Load(path)
	if cat.Search(bncc.Query{}) != nil {
		t.Fatal("consulta vazia deveria retornar nil")
	}
}

func writeFixture(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bncc.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}
