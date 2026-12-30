package analytics

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// Comparativo entre períodos (F4-04): dois recortes do mesmo serviço de
// indicadores, lado a lado. Período com período ou ano com ano (decisão de
// 2026-12-05: sem semestre, porque o ano letivo pode ter de 1 a 6 períodos).
// Entre anos as turmas são outras (F1-18: a 7º A de 2026 vira a 8º A de
// 2027), então a comparação é por escola, série e disciplina; turma só
// dentro do mesmo ano.

// compareSide é um lado do comparativo.
type compareSide struct {
	res  *Result
	ref  PeriodRef
	year int
}

func (s *Service) compareReport(ctx context.Context, actor lessonplan.Actor, q Query) (*Report, error) {
	q = q.trim()
	ra, err := s.Compute(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	a := compareSide{res: ra, ref: ra.Period, year: ra.Year}
	aWhole := yearOnly.MatchString(a.ref.ID)

	options, err := s.compareOptions(ctx, actor.TenantID, a.year, aWhole, a.ref.ID)
	if err != nil {
		return nil, err
	}
	bID := q.Compare
	if bID == "" {
		bID = defaultCompare(a.ref.ID, aWhole, a.year, ra.Periods, options)
	}
	if bID == "" {
		return nil, lessonplan.Invalid("não há outro período para comparar",
			lessonplan.FieldError{Field: "compare", Reason: "required"})
	}
	if bID == a.ref.ID {
		return nil, lessonplan.Invalid("escolha dois períodos diferentes",
			lessonplan.FieldError{Field: "compare", Reason: "same"})
	}
	bWhole := yearOnly.MatchString(bID)
	if bWhole != aWhole {
		return nil, lessonplan.Invalid("compare período com período, ou ano com ano",
			lessonplan.FieldError{Field: "compare", Reason: "mixed"})
	}
	bYear := 0
	if bWhole {
		bYear, _ = strconv.Atoi(bID)
	} else if y, ok := term.YearOfPeriod(bID); ok {
		bYear = y
	} else {
		return nil, lessonplan.Invalid("período de comparação inválido",
			lessonplan.FieldError{Field: "compare", Reason: "invalid"})
	}
	sameYear := bYear == a.year
	// A turma é de um ano só: entre anos o filtro de turma não vale e sai dos
	// dois lados (a nota diz isso). Recusar daria erro até no padrão, em que
	// o 1º período compara com o último do ano anterior.
	droppedClass := !sameYear && q.ClassID != ""
	if droppedClass {
		q.ClassID = ""
		if ra, err = s.Compute(ctx, actor, q); err != nil {
			return nil, err
		}
		a.res = ra
	}
	qb := q
	qb.Period = bID
	rb, err := s.Compute(ctx, actor, qb)
	if err != nil {
		return nil, err
	}
	b := compareSide{res: rb, ref: rb.Period, year: rb.Year}

	// Da esquerda para a direita, do mais antigo para o mais novo: a
	// diferença é o depois menos o antes.
	before, after := b, a
	if comparePos(a) < comparePos(b) {
		before, after = a, b
	}
	rep := buildCompare(ra, before, after, sameYear, a.ref, b.ref, options)
	if droppedClass {
		rep.Note += " O filtro de turma não vale entre anos letivos e foi ignorado."
	}
	return rep, nil
}

// comparePos ordena os lados no tempo: ano, depois o número do período (o
// ano todo vem antes dos períodos dele, mas nunca se mistura com eles).
func comparePos(s compareSide) int {
	if yearOnly.MatchString(s.ref.ID) {
		return s.year * 100
	}
	var y, n int
	if _, err := fmt.Sscanf(s.ref.ID, "%d-%d", &y, &n); err != nil {
		return s.year * 100
	}
	return y*100 + n
}

// compareOptions são os candidatos a B: do mesmo tipo que A (período ou
// ano), deste ano e do anterior, menos o próprio A.
func (s *Service) compareOptions(ctx context.Context, tenantID string, year int, whole bool, self string) ([]PeriodRef, error) {
	if whole {
		out := []PeriodRef{}
		for _, y := range []int{year - 1, year + 1} {
			if y > s.terms.Today().Year() {
				continue
			}
			out = append(out, PeriodRef{ID: strconv.Itoa(y), Name: "Ano de " + strconv.Itoa(y)})
		}
		return out, nil
	}
	out := []PeriodRef{}
	for _, y := range []int{year - 1, year} {
		tm, err := s.terms.ForTenant(ctx, tenantID, y)
		if err != nil {
			return nil, err
		}
		for _, p := range tm.Periods {
			if p.ID == self {
				continue
			}
			name := p.Name
			if y != year {
				name += " de " + strconv.Itoa(y)
			}
			out = append(out, PeriodRef{ID: p.ID, Name: name})
		}
	}
	return out, nil
}

// defaultCompare é o B quando a tela não escolheu: o período anterior (o 1º
// do ano compara com o último do ano anterior) ou o ano anterior.
func defaultCompare(aID string, whole bool, year int, periods []PeriodRef, options []PeriodRef) string {
	if whole {
		return strconv.Itoa(year - 1)
	}
	prev := ""
	for _, o := range options {
		if o.ID == aID {
			break
		}
		if comparePos(compareSide{ref: o}) < comparePos(compareSide{ref: PeriodRef{ID: aID}}) {
			prev = o.ID
		}
	}
	return prev
}

// compareCell é um lado de uma linha.
type compareCell struct {
	avg       *float64
	students  int
	attention int
	asm       int
	ok        bool
}

func cellOf(st Stats) compareCell {
	return compareCell{avg: st.Average, students: st.Students, attention: st.Attention, asm: st.Assessments, ok: true}
}

func buildCompare(ra *Result, before, after compareSide, sameYear bool, a, b PeriodRef, options []PeriodRef) *Report {
	label := func(s compareSide) string {
		if s.ref.Name == "Ano todo" {
			return "Ano de " + strconv.Itoa(s.year)
		}
		if before.year != after.year {
			return s.ref.Name + " de " + strconv.Itoa(s.year)
		}
		return s.ref.Name
	}
	lb, la := label(before), label(after)
	out := &Report{
		Kind: ReportCompare, Title: reportTitles[ReportCompare], UpdatedAt: ra.UpdatedAt,
		Period: a, Periods: ra.Periods, MinGrade: ra.MinGrade, SmallSample: SmallSample, Filters: ra.Filters, Options: ra.Options,
		Empty: before.res.Empty && after.res.Empty, Rows: []ReportRow{},
		Compare: &b, CompareOptions: options, SameYear: sameYear,
	}
	if !sameYear {
		out.Options.Classes = []Option{}
	}
	out.Subtitle = lb + " × " + la + " · " + subtitleFilters(ra) + "atualizado em " + fmtTime(ra.UpdatedAt)
	out.Columns = []ReportColumn{
		{Label: "Recorte", Weight: 1.3}, {Label: "Grupo", Weight: 2.4},
		{Label: "Média · " + lb, Numeric: true}, {Label: "Média · " + la, Numeric: true}, {Label: "Diferença", Numeric: true},
		{Label: belowCut(before.res.MinGrade) + " · " + lb, Numeric: true}, {Label: belowCut(after.res.MinGrade) + " · " + la, Numeric: true},
		{Label: "Avaliações · " + lb, Numeric: true, Alert: true}, {Label: "Avaliações · " + la, Numeric: true, Alert: true},
	}
	differ := 0
	row := func(section, key, name string, x, y compareCell) {
		alert := x.asm != y.asm
		if alert {
			differ++
		}
		out.Rows = append(out.Rows, ReportRow{Key: section + "|" + key, Alert: alert, SmallSample: isSmall(x.students) || isSmall(y.students), Cells: []string{
			section, name, fmtScore(x.avg), fmtScore(y.avg), fmtDelta(x.avg, y.avg),
			strconv.Itoa(x.attention), strconv.Itoa(y.attention), strconv.Itoa(x.asm), strconv.Itoa(y.asm),
		}})
	}
	bo, ao := before.res.Overview, after.res.Overview
	row("Escola", "all", "Todas as turmas do recorte", cellOf(bo.Stats), cellOf(ao.Stats))
	groups := func(section string, pick func(*Result) []Group) {
		bx, ax := map[string]Group{}, map[string]Group{}
		order := []string{}
		seen := map[string]bool{}
		for _, g := range pick(before.res) {
			bx[g.Key] = g
			if !seen[g.Key] {
				seen[g.Key], order = true, append(order, g.Key)
			}
		}
		for _, g := range pick(after.res) {
			ax[g.Key] = g
			if !seen[g.Key] {
				seen[g.Key], order = true, append(order, g.Key)
			}
		}
		for _, k := range order {
			gb, okb := bx[k]
			ga, oka := ax[k]
			name := ga.Label
			if !oka {
				name = gb.Label
			}
			var cb, ca compareCell
			if okb {
				cb = cellOf(gb.Stats)
			}
			if oka {
				ca = cellOf(ga.Stats)
			}
			// Sem avaliação nos dois lados, a linha não compara nada.
			if cb.asm == 0 && ca.asm == 0 && cb.avg == nil && ca.avg == nil {
				continue
			}
			row(section, k, name, cb, ca)
		}
	}
	groups("Série", func(r *Result) []Group { return r.ByGrade })
	groups("Disciplina", func(r *Result) []Group { return r.BySubject })
	if sameYear {
		groups("Turma", func(r *Result) []Group { return r.ByClass })
	}
	out.Summary = []SummaryItem{
		{Key: "average", Label: "Média · " + lb, Value: fmtScore(bo.Average), Base: withGrade(bo.Students), SmallSample: isSmall(bo.Students)}, {Key: "average", Label: "Média · " + la, Value: fmtScore(ao.Average), Base: withGrade(ao.Students), SmallSample: isSmall(ao.Students)},
		{Key: "difference", Label: "Diferença", Value: fmtDelta(bo.Average, ao.Average)},
		{Key: "assessments", Label: "Avaliações · " + lb, Value: strconv.Itoa(bo.Assessments)}, {Key: "assessments", Label: "Avaliações · " + la, Value: strconv.Itoa(ao.Assessments)},
		{Key: "unequal_assessments", Label: "Linhas com avaliações diferentes", Value: strconv.Itoa(differ)},
	}
	note := "Diferença = média do período mais recente menos a do mais antigo, em pontos. Média do grupo = média das médias dos alunos, ponderadas pelos pontos de cada avaliação."
	if !sameYear {
		note += " Entre anos letivos as turmas são outras: a comparação é por escola, série e disciplina, com alunos diferentes."
	}
	if differ > 0 {
		note = fmt.Sprintf("Atenção: em %d %s os dois períodos têm quantidades diferentes de avaliações (em destaque). Parte da diferença de média pode vir disso, e não do desempenho. ",
			differ, plural(differ, "linha", "linhas")) + note
	}
	if before.res.MinGrade != after.res.MinGrade {
		note += fmt.Sprintf(" A média mínima mudou de %s para %s entre os dois anos.", fmtScore(&before.res.MinGrade), fmtScore(&after.res.MinGrade))
	}
	out.Note = note + smallNote(out)
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// fmtDelta escreve a diferença com sinal ("+0,8", "−0,3", "0,0"); "—" se
// faltar um dos lados.
func fmtDelta(before, after *float64) string {
	if before == nil || after == nil {
		return "—"
	}
	d := round1(round1(*after) - round1(*before))
	switch {
	case d > 0:
		return "+" + fmtScore(&d)
	case d < 0:
		v := -d
		return "−" + fmtScore(&v)
	}
	return "0,0"
}
