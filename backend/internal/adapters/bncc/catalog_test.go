package bncc

import "testing"

func TestSearchFindsSkillByCodeAndWord(t *testing.T) {
	catalog := New([]Skill{
		{Code: "EF05MA03", Description: "Identificar e representar frações", ComponentName: "Matemática", YearsLabel: "5º ano"},
		{Code: "EF05LP01", Description: "Ler textos", ComponentName: "Língua Portuguesa", YearsLabel: "5º ano"},
	})
	hits := catalog.Search("EF05MA03", "", "", 10)
	if len(hits) != 1 || hits[0].Code != "EF05MA03" {
		t.Fatalf("código = %+v", hits)
	}
	hits = catalog.Search("frações", "Matemática", "5º ano", 10)
	if len(hits) != 1 {
		t.Fatalf("palavra = %+v", hits)
	}
}
