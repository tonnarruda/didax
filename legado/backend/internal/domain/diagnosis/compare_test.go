package diagnosis

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompareOutcomes(t *testing.T) {
	c := DefaultCriteria() // 3 questões em 2 avaliações; <50 dificuldade; <70 hipótese
	before := &Snapshot{Criteria: c, Students: []SnapshotStudent{
		{StudentID: "reach", SkillCode: "EF07CI02", Status: StatusDifficulty, Percent: 20},
		{StudentID: "better", SkillCode: "EF07CI02", Status: StatusDifficulty, Percent: 25},
		{StudentID: "same", SkillCode: "EF07CI02", Status: StatusHypothesis, Percent: 55},
		{StudentID: "worse", SkillCode: "EF07CI02", Status: StatusHypothesis, Percent: 60},
		{StudentID: "isolated", SkillCode: "EF07CI02", Status: StatusDifficulty, Percent: 10},
		{StudentID: "little", SkillCode: "EF07CI02", Status: StatusDifficulty, Percent: 30},
		{StudentID: "none", SkillCode: "EF07CI02", Status: StatusDifficulty, Percent: 0},
	}}
	after := &Snapshot{Students: []SnapshotStudent{
		{StudentID: "reach", SkillCode: "EF07CI02", Status: StatusAdequate, Percent: 80, Questions: 4, Assessments: 2},
		{StudentID: "better", SkillCode: "EF07CI02", Status: StatusHypothesis, Percent: 60, Questions: 3, Assessments: 2},
		{StudentID: "same", SkillCode: "EF07CI02", Status: StatusHypothesis, Percent: 58, Questions: 3, Assessments: 2},
		{StudentID: "worse", SkillCode: "EF07CI02", Status: StatusDifficulty, Percent: 40, Questions: 3, Assessments: 2},
		// 100% numa atividade só: melhora isolada, não conta (PRD).
		{StudentID: "isolated", SkillCode: "EF07CI02", Status: StatusInsufficient, Percent: 100, Questions: 5, Assessments: 1},
		{StudentID: "little", SkillCode: "EF07CI02", Status: StatusInsufficient, Percent: 40, Questions: 2, Assessments: 1},
		// Habilidade fora da intervenção não entra.
		{StudentID: "reach", SkillCode: "EF07CI99", Status: StatusAdequate, Percent: 100, Questions: 9, Assessments: 3},
	}}
	got := Compare(before, after)
	var lines []string
	for _, ch := range got.Changes {
		d := "—"
		if ch.Delta != nil {
			d = fmt.Sprintf("%+.0f", *ch.Delta)
		}
		lines = append(lines, fmt.Sprintf("%s:%s:%s:%d/%d", ch.StudentID, ch.Outcome, d, ch.MissingQuestions, ch.MissingAssessments))
	}
	want := "worse:worse:-20:0/0 same:unchanged:+3:0/0 none:no_evidence:—:3/2 little:insufficient:+10:1/1 " +
		"isolated:isolated_gain:+90:0/1 better:improving:+35:0/0 reach:reached:+60:0/0"
	if strings.Join(lines, " ") != want {
		t.Fatalf("comparação:\n %s\nquer\n %s", strings.Join(lines, " "), want)
	}
	if len(got.Skills) != 1 {
		t.Fatalf("habilidades = %+v", got.Skills)
	}
	s := got.Skills[0]
	// Médias só dos 6 com evidência depois (o "none" fica fora das duas).
	if s.Students != 7 || s.Compared != 6 || s.Counts[OutcomeReached] != 1 || s.Counts[OutcomeIsolated] != 1 ||
		*s.BeforeAvg != 33.3 || *s.AfterAvg != 63 {
		t.Fatalf("resumo = %+v antes %v depois %v", s, *s.BeforeAvg, *s.AfterAvg)
	}
}

// A régua é a do antes: critérios mais frouxos depois não mudam o resultado.
func TestCompareUsesBaselineCriteria(t *testing.T) {
	strict := Criteria{MinQuestions: 6, MinAssessments: 3, DifficultyBelow: 50, HypothesisBelow: 70, HighQuestions: 9, HighAssessments: 4}
	before := &Snapshot{Criteria: strict, Students: []SnapshotStudent{{StudentID: "s1", SkillCode: "X", Status: StatusDifficulty, Percent: 20}}}
	after := &Snapshot{Criteria: DefaultCriteria(), Students: []SnapshotStudent{{StudentID: "s1", SkillCode: "X", Status: StatusAdequate, Percent: 90, Questions: 4, Assessments: 2}}}
	got := Compare(before, after).Changes[0]
	if got.Outcome != OutcomeIsolated || got.MissingQuestions != 2 || got.MissingAssessments != 1 {
		t.Fatalf("com a régua do antes = %+v", got)
	}
	if empty := Compare(nil, after); len(empty.Changes) != 0 {
		t.Fatal("sem foto de origem não há comparação")
	}
}

// Achado no teste no navegador da F2-09: a média feita sobre o acerto já
// arredondado de cada aluno dava 83,4% em vez de 83,3% (4/6 e 6/6).
func TestCompareAveragesExactPercents(t *testing.T) {
	before := &Snapshot{Criteria: DefaultCriteria(), Students: []SnapshotStudent{
		{StudentID: "b", SkillCode: "X", Status: StatusDifficulty, Percent: 25, Points: 2, Max: 8},
		{StudentID: "d", SkillCode: "X", Status: StatusHypothesis, Percent: 62.5, Points: 5, Max: 8},
	}}
	after := &Snapshot{Students: []SnapshotStudent{
		{StudentID: "b", SkillCode: "X", Status: StatusAdequate, Percent: 100, Points: 6, Max: 6, Questions: 6, Assessments: 2},
		{StudentID: "d", SkillCode: "X", Status: StatusHypothesis, Percent: 66.7, Points: 4, Max: 6, Questions: 6, Assessments: 2},
	}}
	s := Compare(before, after).Skills[0]
	if *s.BeforeAvg != 43.8 || *s.AfterAvg != 83.3 {
		t.Fatalf("médias = %v → %v, quer 43.8 → 83.3", *s.BeforeAvg, *s.AfterAvg)
	}
	// Foto antiga, sem pontos: cai no acerto arredondado.
	after.Students[1].Points, after.Students[1].Max = 0, 0
	if s := Compare(before, after).Skills[0]; *s.AfterAvg != 83.4 {
		t.Fatalf("sem pontos = %v", *s.AfterAvg)
	}
}
