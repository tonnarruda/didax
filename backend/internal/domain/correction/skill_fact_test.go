package correction

import (
	"reflect"
	"testing"
	"time"
)

func TestSkillFacts(t *testing.T) {
	at := time.Date(2026, 5, 10, 14, 0, 0, 0, time.UTC)
	sub := &Submission{ID: "sub_1", TenantID: "sch_a", AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1",
		Status: StatusGraded, DetailVersion: DetailWithSnapshot, UpdatedAt: at,
		ItemScores: []ItemScore{
			{ItemIndex: 0, Points: 2, Max: 2, QuestionID: "q0", SkillCodes: []string{"EF07MA01"}},
			// Duas habilidades: um fato para cada, com a questão inteira; o
			// código repetido e o vazio não geram fato.
			{ItemIndex: 1, Points: 0.5, Max: 2, QuestionID: "q1", SkillCodes: []string{"EF07MA01", " EF07MA02 ", "EF07MA01", ""}},
			// Sem habilidade: fica de fora.
			{ItemIndex: 2, Points: 1, Max: 1, QuestionID: "q2"},
		}}
	got := SkillFacts(sub)
	base := SkillFact{TenantID: "sch_a", SubmissionID: "sub_1", AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", GradedAt: at}
	want := []SkillFact{
		with(base, "sub_1|0|EF07MA01", "q0", 0, "EF07MA01", 2, 2),
		with(base, "sub_1|1|EF07MA01", "q1", 1, "EF07MA01", 0.5, 2),
		with(base, "sub_1|1|EF07MA02", "q1", 1, "EF07MA02", 0.5, 2),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SkillFacts =\n %+v\nquer\n %+v", got, want)
	}
}

func with(f SkillFact, id, question string, item int, code string, points, max float64) SkillFact {
	f.ID, f.QuestionID, f.ItemIndex, f.SkillCode, f.Points, f.Max = id, question, item, code, points, max
	return f
}

// Correções que não entram no diagnóstico não geram fato (PRD §7.1, F0-08).
func TestSkillFactsLeavesOut(t *testing.T) {
	item := []ItemScore{{ItemIndex: 0, Points: 1, Max: 1, SkillCodes: []string{"EF07MA01"}}}
	cases := map[string]*Submission{
		"nula":                          nil,
		"pendente (sugestão da IA)":     {ID: "s", Status: StatusPending, DetailVersion: DetailWithSnapshot, ItemScores: item},
		"antiga, sem a cópia":           {ID: "s", Status: StatusGraded, ItemScores: item},
		"só a nota total":               {ID: "s", Status: StatusGraded, DetailVersion: DetailWithSnapshot},
		"questões todas sem habilidade": {ID: "s", Status: StatusGraded, DetailVersion: DetailWithSnapshot, ItemScores: []ItemScore{{ItemIndex: 0, Points: 1, Max: 1}}},
	}
	for name, s := range cases {
		if got := SkillFacts(s); got != nil {
			t.Errorf("%s: esperava nenhum fato, veio %+v", name, got)
		}
	}
}

// Os fatos somados por habilidade dão o mesmo resultado da F1-14 para uma
// avaliação: as duas leituras não podem divergir.
func TestSkillFactsAgreeWithSummarizeSkills(t *testing.T) {
	a, b := "MA03", "MA04"
	subs := []*Submission{
		graded("ana", ItemScore{ItemIndex: 0, Points: 2, Max: 2, SkillCodes: []string{a}},
			ItemScore{ItemIndex: 1, Points: 1, Max: 2, SkillCodes: []string{a, b}}),
		graded("bia", ItemScore{ItemIndex: 0, Points: 0, Max: 2, SkillCodes: []string{a}},
			ItemScore{ItemIndex: 1, Points: 2, Max: 2, SkillCodes: []string{a, b}}),
		{StudentID: "caio", Status: StatusPending, DetailVersion: DetailWithSnapshot,
			ItemScores: []ItemScore{{ItemIndex: 0, Points: 2, Max: 2, SkillCodes: []string{a}}}},
	}
	type sum struct{ points, max float64 }
	fromFacts := map[string]sum{}
	for i, s := range subs {
		s.ID = string(rune('a' + i))
		for _, f := range SkillFacts(s) {
			v := fromFacts[f.SkillCode]
			fromFacts[f.SkillCode] = sum{v.points + f.Points, v.max + f.Max}
		}
	}
	summary := SummarizeSkills(subs)
	if len(summary.Skills) != len(fromFacts) {
		t.Fatalf("habilidades: resumo %d, fatos %d", len(summary.Skills), len(fromFacts))
	}
	for _, r := range summary.Skills {
		if f := fromFacts[r.Code]; f.points != r.Points || f.max != r.Max {
			t.Errorf("%s: fatos %v/%v, resumo %v/%v", r.Code, f.points, f.max, r.Points, r.Max)
		}
	}
}
