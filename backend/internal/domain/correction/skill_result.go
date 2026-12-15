package correction

import (
	"sort"
)

// SkillResult é o desempenho da turma numa habilidade BNCC dentro de uma
// avaliação (F1-14). Points e Max somam, entre os alunos, os pontos das
// questões ligadas à habilidade; Percent é Points/Max em porcentagem, com
// uma casa. Questão ligada a mais de uma habilidade conta inteira em cada uma.
type SkillResult struct {
	Code      string
	Questions int
	Students  int
	Points    float64
	Max       float64
	Percent   float64
}

// SkillSummary é o resultado por habilidade de um conjunto de correções.
type SkillSummary struct {
	// Skills vem da pior para a melhor porcentagem; empate, pelo código.
	Skills []SkillResult
	// Counted é o número de correções que entraram na conta.
	Counted int
	// WithoutDetail são as correções concluídas que ficaram de fora porque não
	// têm a nota por questão com a cópia das habilidades (F0-08).
	WithoutDetail int
	// Pending são as correções ainda não concluídas.
	Pending int
	// ItemsWithoutSkill são as posições (1, 2, …) das questões sem habilidade
	// nas correções contadas: elas não aparecem em nenhuma habilidade.
	ItemsWithoutSkill []int
}

// SummarizeSkills soma o desempenho por habilidade usando só as correções com
// detalhe (HasItemDetail) e a cópia das habilidades gravada em cada uma, nunca
// as habilidades atuais da prova.
func SummarizeSkills(subs []*Submission) SkillSummary {
	return summarizeBy(subs, func(it ItemScore) []string { return it.SkillCodes })
}

// SummarizeSaeb é SummarizeSkills pelos descritores do Saeb copiados na
// correção (SPEC-022 SA-03). ItemsWithoutSkill passa a ser "sem descritor".
func SummarizeSaeb(subs []*Submission) SkillSummary {
	return summarizeBy(subs, func(it ItemScore) []string { return it.SaebCodes })
}

func summarizeBy(subs []*Submission, codesOf func(ItemScore) []string) SkillSummary {
	type acc struct {
		points, max float64
		items       map[int]bool
		students    map[string]bool
	}
	by := map[string]*acc{}
	noSkill := map[int]bool{}
	var out SkillSummary
	for _, s := range subs {
		switch {
		case s == nil:
			continue
		case s.Status != StatusGraded:
			out.Pending++
			continue
		case !s.HasItemDetail():
			out.WithoutDetail++
			continue
		}
		out.Counted++
		for _, it := range s.ItemScores {
			codes := codesOf(it)
			if len(codes) == 0 {
				noSkill[it.ItemIndex] = true
				continue
			}
			for _, code := range codes {
				a := by[code]
				if a == nil {
					a = &acc{items: map[int]bool{}, students: map[string]bool{}}
					by[code] = a
				}
				a.points += it.Points
				a.max += it.Max
				a.items[it.ItemIndex] = true
				a.students[s.StudentID] = true
			}
		}
	}
	for code, a := range by {
		r := SkillResult{Code: code, Questions: len(a.items), Students: len(a.students), Points: round2(a.points), Max: round2(a.max)}
		if a.max > 0 {
			r.Percent = round1(a.points / a.max * 100)
		}
		out.Skills = append(out.Skills, r)
	}
	sort.Slice(out.Skills, func(i, j int) bool {
		if out.Skills[i].Percent != out.Skills[j].Percent {
			return out.Skills[i].Percent < out.Skills[j].Percent
		}
		return out.Skills[i].Code < out.Skills[j].Code
	})
	for idx := range noSkill {
		out.ItemsWithoutSkill = append(out.ItemsWithoutSkill, idx+1)
	}
	sort.Ints(out.ItemsWithoutSkill)
	return out
}
