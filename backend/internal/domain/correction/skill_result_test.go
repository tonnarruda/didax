package correction

import (
	"reflect"
	"testing"
)

func graded(student string, items ...ItemScore) *Submission {
	return &Submission{StudentID: student, Status: StatusGraded, ItemScores: items, DetailVersion: DetailWithSnapshot}
}

func TestSummarizeSkills(t *testing.T) {
	a, b := "MA03", "MA04"
	subs := []*Submission{
		graded("ana",
			ItemScore{ItemIndex: 0, Points: 2, Max: 2, SkillCodes: []string{a}},
			ItemScore{ItemIndex: 1, Points: 1, Max: 2, SkillCodes: []string{a, b}},
			ItemScore{ItemIndex: 2, Points: 1, Max: 1}),
		graded("bia",
			ItemScore{ItemIndex: 0, Points: 0, Max: 2, SkillCodes: []string{a}},
			ItemScore{ItemIndex: 1, Points: 2, Max: 2, SkillCodes: []string{a, b}},
			ItemScore{ItemIndex: 2, Points: 0, Max: 1}),
		// Fora da conta: pendente, antiga sem a cópia (versão 0) e só nota total.
		{StudentID: "caio", Status: StatusPending, DetailVersion: DetailWithSnapshot,
			ItemScores: []ItemScore{{ItemIndex: 0, Points: 2, Max: 2, SkillCodes: []string{a}}}},
		{StudentID: "davi", Status: StatusGraded,
			ItemScores: []ItemScore{{ItemIndex: 0, Points: 2, Max: 2, SkillCodes: []string{a}}}},
		{StudentID: "eva", Status: StatusGraded},
		nil,
	}
	got := SummarizeSkills(subs)
	want := SkillSummary{
		Skills: []SkillResult{
			// MA03: (2+1) + (0+2) = 5 de 8 = 62,5%, nas questões 1 e 2.
			{Code: a, Questions: 2, Students: 2, Points: 5, Max: 8, Percent: 62.5},
			// MA04: 1 + 2 = 3 de 4 = 75%, só na questão 2.
			{Code: b, Questions: 1, Students: 2, Points: 3, Max: 4, Percent: 75},
		},
		Counted: 2, WithoutDetail: 2, Pending: 1, ItemsWithoutSkill: []int{3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SummarizeSkills =\n %+v\nquer\n %+v", got, want)
	}
}

func TestSummarizeSkillsEmpty(t *testing.T) {
	got := SummarizeSkills(nil)
	if got.Counted != 0 || got.Skills != nil || got.ItemsWithoutSkill != nil {
		t.Fatalf("sem correções: %+v", got)
	}
}
