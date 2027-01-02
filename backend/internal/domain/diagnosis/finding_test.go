package diagnosis

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
)

var now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

// facts monta questões de peso 1: "111" certa, "000" errada, por avaliação.
func factsOf(perAssessment ...string) []correction.SkillFact {
	out := []correction.SkillFact{}
	for a, marks := range perAssessment {
		for i, m := range marks {
			p := 0.0
			if m == '1' {
				p = 1
			}
			out = append(out, correction.SkillFact{SkillCode: "EF06MA03", StudentID: "s", AssessmentID: string(rune('a' + a)), ItemIndex: i, Points: p, Max: 1})
		}
	}
	return out
}

func one(t *testing.T, f []correction.SkillFact) Result {
	t.Helper()
	r := Summarize(f, DefaultCriteria())
	if len(r) != 1 {
		t.Fatalf("%+v", r)
	}
	return r[0]
}

// Cenários 1, 2 e 4 do PRD do Radar. O 6 (nunca avaliada) é do serviço.
func TestRadarScenarios(t *testing.T) {
	if r := one(t, factsOf("0")); r.Status != StatusInsufficient || r.NeedsInvestigation || r.Conflicting {
		t.Fatalf("erro isolado: %+v", r)
	}
	if r := one(t, factsOf("00", "00")); r.Status != StatusDifficulty || r.Recurrence != 2 || r.Conflicting {
		t.Fatalf("erros recorrentes: %+v", r)
	}
	if r := one(t, factsOf("111", "000")); !r.Conflicting || !r.NeedsInvestigation {
		t.Fatalf("evidências conflitantes: %+v", r)
	}
	// Uma questão errada numa prova não conflita com a outra.
	if r := one(t, factsOf("111", "0")); r.Conflicting {
		t.Fatalf("um erro virou conflito: %+v", r)
	}
	// A turma não tem evidência conflitante: são alunos diferentes.
	f := factsOf("111", "000")
	for i := range f {
		if f[i].AssessmentID == "b" {
			f[i].StudentID = "s2"
		}
	}
	if r := one(t, f); r.Conflicting || r.NeedsInvestigation {
		t.Fatalf("marca de aluno na turma: %+v", r)
	}
}

func TestWithFinding(t *testing.T) {
	c := []struct {
		s    Status
		c    Conclusion
		want Status
	}{
		{StatusInsufficient, ConclusionConfirmed, StatusDifficulty},
		{StatusHypothesis, ConclusionPrerequisite, StatusDifficulty},
		{StatusHypothesis, ConclusionNotConfirmed, StatusAdequate},
		{StatusDifficulty, ConclusionNotConfirmed, StatusHypothesis},
		{StatusInsufficient, ConclusionNotConfirmed, StatusInsufficient},
		{StatusAdequate, ConclusionConfirmed, StatusAdequate},
		{StatusHypothesis, ConclusionInconclusive, StatusHypothesis},
	}
	for _, x := range c {
		r := WithFinding(Result{Status: x.s, Percent: 40, Questions: 4}, &Finding{Conclusion: x.c, At: now}, now.Add(-time.Hour))
		if r.Status != x.want || r.Percent != 40 || r.Questions != 4 || r.Investigation == nil {
			t.Errorf("%s + %s = %+v", x.s, x.c, r)
		}
	}
	// Prova corrigida depois da investigação manda.
	if r := WithFinding(Result{Status: StatusHypothesis}, &Finding{Conclusion: ConclusionConfirmed, At: now}, now.Add(time.Hour)); r.Status != StatusHypothesis {
		t.Fatalf("investigação velha valeu: %+v", r)
	}
}

// Só o acerto baixo não basta para a prioridade alta.
func TestPriorityIsNotOnlyTheGrade(t *testing.T) {
	low := Result{Status: StatusDifficulty, Percent: 0, Max: 4, Confidence: ConfidenceMedium, Recurrence: 1}
	if p, _ := Prioritize(low, 0); p != PriorityLow {
		t.Fatalf("só a nota: %s", p)
	}
	low.Percent, low.Recurrence = 45, 2
	if p, why := Prioritize(low, 4); p != PriorityHigh || len(why) != 3 {
		t.Fatalf("dependentes e recorrência: %s %v", p, why)
	}
	if p, _ := Prioritize(Result{Status: StatusAdequate}, 9); p != "" {
		t.Fatalf("adequado com prioridade %s", p)
	}
}

// Investigação como reavaliação: conta sem o mínimo de provas, mas não
// inventa um acerto comparável.
func TestReassessWithInvestigation(t *testing.T) {
	before := &Snapshot{Criteria: DefaultCriteria(), Students: []SnapshotStudent{{StudentID: "s", SkillCode: "X", Status: StatusHypothesis, Percent: 60}}}
	get := func(c Conclusion) Change {
		st := Reassess(before.Students[0], nil, &Finding{Conclusion: c, At: now}, time.Time{})
		after := &Snapshot{}
		if st != nil {
			after.Students = append(after.Students, *st)
		}
		return Compare(before, after).Changes[0]
	}
	if ch := get(ConclusionNotConfirmed); ch.Outcome != OutcomeReached || ch.Delta != nil || ch.MissingQuestions != 0 {
		t.Fatalf("%+v", ch)
	}
	if ch := get(ConclusionConfirmed); ch.Outcome != OutcomeWorse {
		t.Fatalf("%+v", ch)
	}
	if ch := get(ConclusionInconclusive); ch.Outcome != OutcomeNoEvidence {
		t.Fatalf("%+v", ch)
	}
}
