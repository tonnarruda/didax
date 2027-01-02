package diagnosis

import (
	"math"
	"sort"
	"time"
)

// Outcome é o que aconteceu com um aluno numa habilidade, do diagnóstico de
// origem da intervenção (antes) para a evidência das atividades dela
// (depois) (F2-09, PRD §7.4).
//
// Regra do PRD: uma melhora isolada não conta como domínio. "Atingiu o
// critério" exige evidência suficiente depois (o mínimo de questões e de
// avaliações dos critérios da foto); acerto alto com pouca evidência é
// "melhora isolada" e não fecha a dificuldade.
type Outcome string

const (
	// OutcomeReached: evidência suficiente depois e situação adequada.
	OutcomeReached Outcome = "reached"
	// OutcomeImproving: evidência suficiente e situação melhor (dificuldade
	// para hipótese), ainda em atenção.
	OutcomeImproving Outcome = "improving"
	// OutcomeUnchanged: evidência suficiente e a mesma situação.
	OutcomeUnchanged Outcome = "unchanged"
	// OutcomeWorse: evidência suficiente e situação pior.
	OutcomeWorse Outcome = "worse"
	// OutcomeIsolated: acerto no nível adequado, mas sem evidência
	// suficiente: melhora isolada, não conta.
	OutcomeIsolated Outcome = "isolated_gain"
	// OutcomeInsufficient: pouca evidência depois e sem acerto adequado.
	OutcomeInsufficient Outcome = "insufficient"
	// OutcomeNoEvidence: nenhuma questão da habilidade corrigida depois.
	OutcomeNoEvidence Outcome = "no_evidence"
)

// Change é a comparação de um aluno numa habilidade.
type Change struct {
	StudentID string           `json:"student_id"`
	SkillCode string           `json:"skill_code"`
	Before    SnapshotStudent  `json:"before"`
	After     *SnapshotStudent `json:"after,omitempty"`
	Outcome   Outcome          `json:"outcome"`
	// Delta é o acerto depois menos o antes, em pontos percentuais.
	Delta *float64 `json:"delta,omitempty"`
	// MissingQuestions e MissingAssessments dizem quanto falta de
	// evidência depois para o resultado contar (0 quando já conta).
	MissingQuestions   int `json:"missing_questions"`
	MissingAssessments int `json:"missing_assessments"`
}

// SkillSummary é a turma (os alunos da intervenção) numa habilidade.
type SkillSummary struct {
	SkillCode string          `json:"skill_code"`
	Students  int             `json:"students"`
	Counts    map[Outcome]int `json:"counts"`
	// Compared são os alunos com alguma evidência depois; as médias são só
	// deles, antes e depois, para comparar os mesmos alunos.
	Compared  int      `json:"compared"`
	BeforeAvg *float64 `json:"before_avg,omitempty"`
	AfterAvg  *float64 `json:"after_avg,omitempty"`
}

// Comparison é o antes e depois da intervenção.
type Comparison struct {
	Changes []Change       `json:"changes"`
	Skills  []SkillSummary `json:"skills"`
}

// Compare compara a foto de origem (antes) com a foto da evidência depois.
// Os critérios são os do antes: a régua não muda no meio da intervenção,
// mesmo que a escola altere os critérios depois. Só os alunos e as
// habilidades do antes entram.
func Compare(before, after *Snapshot) Comparison {
	out := Comparison{Changes: []Change{}, Skills: []SkillSummary{}}
	if before == nil {
		return out
	}
	c := before.Criteria.OrDefault()
	afterBy := map[string]SnapshotStudent{}
	if after != nil {
		for _, st := range after.Students {
			afterBy[st.StudentID+"|"+st.SkillCode] = st
		}
	}
	type acc struct {
		sum      SkillSummary
		bsum     float64
		asum     float64
		compared int
	}
	skills := map[string]*acc{}
	order := []string{}
	for _, b := range before.Students {
		ch := Change{StudentID: b.StudentID, SkillCode: b.SkillCode, Before: b}
		a, ok := afterBy[b.StudentID+"|"+b.SkillCode]
		if ok {
			a := a
			ch.After = &a
			// Só pela investigação não há acerto comparável: as questões dela
			// mudam de dificuldade conforme a resposta.
			if a.Questions > 0 {
				d := round1(a.Percent - b.Percent)
				ch.Delta = &d
			}
		}
		ch.Outcome, ch.MissingQuestions, ch.MissingAssessments = outcome(c, b, ch.After)
		out.Changes = append(out.Changes, ch)

		s := skills[b.SkillCode]
		if s == nil {
			s = &acc{sum: SkillSummary{SkillCode: b.SkillCode, Counts: map[Outcome]int{}}}
			skills[b.SkillCode] = s
			order = append(order, b.SkillCode)
		}
		s.sum.Students++
		s.sum.Counts[ch.Outcome]++
		if ch.After != nil && ch.After.Questions > 0 {
			s.compared++
			s.bsum += b.Exact()
			s.asum += ch.After.Exact()
		}
	}
	for _, code := range order {
		s := skills[code]
		s.sum.Compared = s.compared
		if s.compared > 0 {
			bv, av := round1(s.bsum/float64(s.compared)), round1(s.asum/float64(s.compared))
			s.sum.BeforeAvg, s.sum.AfterAvg = &bv, &av
		}
		out.Skills = append(out.Skills, s.sum)
	}
	sort.SliceStable(out.Changes, func(i, j int) bool {
		if out.Changes[i].SkillCode != out.Changes[j].SkillCode {
			return out.Changes[i].SkillCode < out.Changes[j].SkillCode
		}
		return rank(out.Changes[i].Outcome) < rank(out.Changes[j].Outcome)
	})
	return out
}

func outcome(c Criteria, before SnapshotStudent, after *SnapshotStudent) (Outcome, int, int) {
	// A investigação conclusiva já tem a evidência dela: não pede o mínimo de
	// questões e avaliações de prova.
	if after != nil && after.Investigation.Conclusive() {
		return byLevel(before, after), 0, 0
	}
	if after == nil || after.Questions == 0 {
		return OutcomeNoEvidence, c.MinQuestions, c.MinAssessments
	}
	mq := int(math.Max(0, float64(c.MinQuestions-after.Questions)))
	ma := int(math.Max(0, float64(c.MinAssessments-after.Assessments)))
	if mq > 0 || ma > 0 {
		if after.Percent >= c.HypothesisBelow {
			return OutcomeIsolated, mq, ma
		}
		return OutcomeInsufficient, mq, ma
	}
	return byLevel(before, after), 0, 0
}

func byLevel(before SnapshotStudent, after *SnapshotStudent) Outcome {
	switch b, a := level(before.Status), level(after.Status); {
	case after.Status == StatusAdequate:
		return OutcomeReached
	case a > b:
		return OutcomeImproving
	case a < b:
		return OutcomeWorse
	}
	return OutcomeUnchanged
}

// Reassess junta a investigação feita como reavaliação ao depois de um
// aluno. Sem prova corrigida, parte da situação de antes; com prova, da
// situação dela. A regra é a de WithFinding.
func Reassess(before SnapshotStudent, after *SnapshotStudent, f *Finding, lastGraded time.Time) *SnapshotStudent {
	if !f.Conclusive() || lastGraded.After(f.At) {
		return after
	}
	out := SnapshotStudent{StudentID: before.StudentID, SkillCode: before.SkillCode, Status: before.Status, Confidence: ConfidenceMedium}
	if after != nil {
		out = *after
		if out.Status == StatusInsufficient {
			out.Status = before.Status
		}
	}
	cp := *f
	out.Status, out.Investigation = settle(out.Status, f.Conclusion), &cp
	return &out
}

// level ordena as situações com evidência: dificuldade < hipótese < adequado.
func level(s Status) int {
	switch s {
	case StatusDifficulty:
		return 0
	case StatusHypothesis:
		return 1
	case StatusAdequate:
		return 2
	}
	return -1
}

// rank ordena os resultados para a tela: o que precisa de atenção primeiro.
func rank(o Outcome) int {
	switch o {
	case OutcomeWorse:
		return 0
	case OutcomeUnchanged:
		return 1
	case OutcomeNoEvidence:
		return 2
	case OutcomeInsufficient:
		return 3
	case OutcomeIsolated:
		return 4
	case OutcomeImproving:
		return 5
	case OutcomeReached:
		return 6
	}
	return 7
}
