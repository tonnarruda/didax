package domain

import (
	"strings"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Mensagens dos erros da IA (vão para o cliente).
const (
	MsgInvalidOutput = "A IA devolveu um resultado inválido. Seus créditos não foram debitados."
	MsgUnavailable   = "A IA está indisponível no momento. Seus créditos não foram debitados."
)

// InvalidOutput é o erro de saída da IA que não serve (BR-49, BR-50): 502, com
// os campos que falharam em details (para o log; o cliente vê a mensagem).
func InvalidOutput(details error) error {
	e := errs.Wrap(errs.BadGateway, MsgInvalidOutput, details)
	if d, ok := errs.As(details); ok {
		e.Details = d.Details
	}
	return e
}

// Generated é o plano devolvido pela IA na geração.
type Generated struct {
	Title   string
	Content Content
	Annual  *Annual
}

// Candidates são as habilidades BNCC da série e disciplina da turma, por código,
// com a descrição oficial. A IA só pode citar estas (BR-50).
type Candidates map[string]string

// PostProcess aplica a BR-50 à saída da geração, na ordem da main: tipo certo;
// estrutura do anual imposta pelo briefing; limpeza da BNCC (devolve os códigos
// removidos); ajuste das etapas à duração; validação. Falha → InvalidOutput (502).
func PostProcess(g *Generated, b Briefing, cand Candidates) (removed []string, err error) {
	switch {
	case b.IsAnnual() && g.Annual == nil:
		return nil, InvalidOutput(errs.NewInvalid("annual", errs.ReasonRequired))
	case !b.IsAnnual() && g.Annual != nil:
		return nil, InvalidOutput(errs.NewInvalid("annual", "only_for_annual"))
	}
	if g.Annual != nil {
		AlignAnnual(g.Annual, b)
	}
	removed = CleanBNCC(&g.Content, g.Annual, cand)
	if !b.IsAnnual() {
		FitStageDurations(g.Content.Stages, b.DurationMinutes)
	}
	if err := g.Validate(); err != nil {
		return removed, InvalidOutput(err)
	}
	return removed, nil
}

// Validate é o contrato da geração (main, BR-03 de lá: "a IA sempre considera a
// BNCC"): competências, objetivos e habilidades; na aula, etapas preenchidas;
// no anual, ao menos uma unidade por período. Depois, os limites de forma.
func (g Generated) Validate() error {
	var f errs.Fields
	f.Check(len(g.Content.Competencies) > 0, "content.competencies", "required_by_bncc")
	f.Check(len(g.Content.Objectives) > 0, "content.objectives", errs.ReasonRequired)
	f.Check(len(skillCodes(g.Content, g.Annual)) > 0, "content.skills", "required_by_bncc")
	if a := g.Annual; a != nil {
		f.Check(len(a.Periods) > 0, "annual.periods", errs.ReasonRequired)
		for n, p := range a.Periods {
			f.Check(len(p.Units) > 0, idx("annual.periods", n)+".units", errs.ReasonRequired)
		}
		a.check(&f)
	} else {
		f.Check(len(g.Content.Stages) > 0, "content.stages", errs.ReasonRequired)
	}
	requireFilledStages(&f, g.Content.Stages)
	g.Content.check(&f)
	return f.Err()
}

// requireFilledStages recusa etapa vazia vinda da IA (main): sem nome de verdade
// ou sem nenhum texto. Gravar isso entregaria ao professor uma aula sem roteiro.
func requireFilledStages(f *errs.Fields, stages []Stage) {
	for n, s := range stages {
		p := idx("content.stages", n)
		f.Check(runes(strings.TrimSpace(s.Name)) >= 2, p+".name", errs.ReasonRequired)
		hasText := strings.TrimSpace(s.Description) != "" || strings.TrimSpace(s.TeacherScript) != "" ||
			strings.TrimSpace(s.StudentAction) != ""
		f.Check(hasText, p, "empty")
	}
}

// CleanBNCC remove os códigos que não estão entre as candidatas e troca a
// descrição pela oficial (main: checkBNCC). Vale para as habilidades do plano,
// das etapas e das unidades do anual. Competências não estão no catálogo e
// passam sem conferência. Devolve os removidos, sem repetição, na ordem.
func CleanBNCC(c *Content, a *Annual, cand Candidates) []string {
	var removed []string
	seen := map[string]bool{}
	drop := func(code string) {
		if !seen[code] {
			seen[code] = true
			removed = append(removed, code)
		}
	}
	norm := func(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }
	filter := func(in []BNCCRef) []BNCCRef {
		if in == nil {
			return nil
		}
		out := make([]BNCCRef, 0, len(in))
		for _, r := range in {
			code := norm(r.Code)
			desc, ok := cand[code]
			if !ok {
				drop(r.Code)
				continue
			}
			out = append(out, BNCCRef{Code: code, Description: desc})
		}
		return out
	}
	c.Skills = filter(c.Skills)
	for i := range c.Stages {
		if c.Stages[i].Skills == nil {
			continue
		}
		codes := make([]string, 0, len(c.Stages[i].Skills))
		for _, code := range c.Stages[i].Skills {
			if _, ok := cand[norm(code)]; ok {
				codes = append(codes, norm(code))
			} else {
				drop(code)
			}
		}
		c.Stages[i].Skills = codes
	}
	if a != nil {
		for pi := range a.Periods {
			for ui := range a.Periods[pi].Units {
				u := &a.Periods[pi].Units[ui]
				u.Skills = filter(u.Skills)
			}
		}
	}
	return removed
}

// FitStageDurations ajusta as etapas para somarem exatamente total, mantendo a
// proporção; o arredondamento vai para a etapa mais longa (main). Sem total, sem
// etapas ou com todas zeradas, não mexe. Devolve se mudou algo.
func FitStageDurations(stages []Stage, total int) bool {
	if total <= 0 || len(stages) == 0 {
		return false
	}
	sum := 0
	for _, s := range stages {
		if s.DurationMinutes > 0 {
			sum += s.DurationMinutes
		}
	}
	if sum == total || sum == 0 {
		return false
	}
	assigned, longest := 0, 0
	for i := range stages {
		d := max(stages[i].DurationMinutes, 0)
		scaled := (d*total + sum/2) / sum
		if d > 0 && scaled == 0 {
			scaled = 1
		}
		stages[i].DurationMinutes = scaled
		assigned += scaled
		if scaled > stages[longest].DurationMinutes {
			longest = i
		}
	}
	stages[longest].DurationMinutes += total - assigned
	return true
}

// AlignAnnual impõe ao anual gerado o que o professor escolheu (main): divisão,
// alcance e aulas por semana; o número de períodos e os nomes ("1º bimestre").
// A IA propõe o conteúdo; a estrutura do ano não é decisão dela. Sem calendário
// escolar, os períodos não têm datas.
func AlignAnnual(a *Annual, b Briefing) {
	a.PeriodKind, a.PeriodNumber, a.LessonsPerWeek = b.PeriodKind, b.PeriodNumber, b.LessonsPerWeek
	want := b.PeriodKind.Count()
	if b.PeriodNumber > 0 {
		want = 1
	}
	if len(a.Periods) > want {
		a.Periods = a.Periods[:want]
	}
	for i := range a.Periods {
		n := i + 1
		if b.PeriodNumber > 0 {
			n = b.PeriodNumber
		}
		a.Periods[i].Name = DefaultPeriodName(b.PeriodKind, n)
	}
}
