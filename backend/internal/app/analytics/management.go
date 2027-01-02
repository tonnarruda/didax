package analytics

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"

	"golang.org/x/sync/errgroup"
)

// Inteligência de gestão (F4-05, PRD §9.5). Tudo aqui é regra sobre os
// mesmos números dos indicadores (F1-08) e do diagnóstico (F2-02), sem IA:
// cada tendência, habilidade crítica e alerta traz os números que o
// sustentam e o link para os registros de origem. As sugestões são
// sugestões; a decisão é da equipe da escola.
//
// Os cortes abaixo são uma decisão técnica de 2026-12-05, pendente da
// validação pedagógica com a escola piloto (como os critérios da D2).
const (
	// TrendMin: variação, em pontos, a partir da qual a média subiu ou caiu.
	TrendMin = 0.5
	// RiskDrop: queda, em pontos, que vira alerta de risco.
	RiskDrop = 1.0
	// RiskAttentionShare: fração dos alunos com nota em atenção que vira
	// alerta (30%).
	RiskAttentionShare = 0.3
	// SmallSample: abaixo de tantos alunos com nota, o número é marcado como
	// amostra pequena (o mesmo mínimo dos conteúdos difíceis, I-09).
	SmallSample = MinDifficultSample
	// managementTop limita as listas de habilidades.
	managementTop = 10
)

// Evidence é um número que sustenta uma conclusão.
type Evidence struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// TrendPoint é a média de um grupo num período.
type TrendPoint struct {
	PeriodID    string   `json:"period_id"`
	Name        string   `json:"name"`
	Average     *float64 `json:"average"`
	Students    int      `json:"students"`
	Assessments int      `json:"assessments"`
}

// Direções da tendência.
const (
	TrendUp     = "alta"
	TrendDown   = "queda"
	TrendStable = "estavel"
	TrendNone   = "sem_dados"
)

// Trend é a tendência de um grupo: o período escolhido contra o anterior.
type Trend struct {
	Section   string       `json:"section"`
	Key       string       `json:"key"`
	Label     string       `json:"label"`
	Points    []TrendPoint `json:"points"`
	Direction string       `json:"direction"`
	Delta     *float64     `json:"delta"`
	// UnequalAssessments: os dois períodos têm quantidades diferentes de
	// avaliações (F4-04); parte da diferença pode vir disso.
	UnequalAssessments bool `json:"unequal_assessments"`
	// SmallSample: menos de SmallSample alunos com nota num dos lados.
	SmallSample bool       `json:"small_sample"`
	Evidence    []Evidence `json:"evidence"`
	Link        string     `json:"link"`
}

// SkillClass é uma turma em que a habilidade está em dificuldade ou hipótese.
type SkillClass struct {
	ClassID   string           `json:"class_id"`
	ClassName string           `json:"class_name"`
	Percent   float64          `json:"percent"`
	Status    diagnosis.Status `json:"status"`
}

// CriticalSkill é uma habilidade da escola em dificuldade (ou em hipótese).
type CriticalSkill struct {
	SkillDiagnosis
	Classes              []SkillClass `json:"classes"`
	StudentsInDifficulty int          `json:"students_in_difficulty"`
	Evidence             []Evidence   `json:"evidence"`
	Suggestion           string       `json:"suggestion"`
	Link                 string       `json:"link"`
}

// Tipos de sinal de risco.
const (
	RiskBelowMin  = "abaixo_media"
	RiskFalling   = "queda"
	RiskAttention = "atencao"
	RiskRecurrent = "recorrente"
)

// RiskSignal é um motivo de risco de uma turma, com a evidência.
type RiskSignal struct {
	Kind       string     `json:"kind"`
	Text       string     `json:"text"`
	Evidence   []Evidence `json:"evidence"`
	Suggestion string     `json:"suggestion"`
	Link       string     `json:"link"`
	// Caveat é o cuidado ao ler o sinal (amostra pequena, avaliações
	// diferentes entre os períodos).
	Caveat string `json:"caveat,omitempty"`
}

// Níveis de risco.
const (
	RiskHigh     = "alto"
	RiskModerate = "moderado"
)

// Risk são os sinais de risco pedagógico de uma turma.
type Risk struct {
	ClassID   string       `json:"class_id"`
	ClassName string       `json:"class_name"`
	Level     string       `json:"level"`
	Signals   []RiskSignal `json:"signals"`
}

// ManagementSummary é o resumo do período contra o anterior.
type ManagementSummary struct {
	Average             *float64 `json:"average"`
	PreviousAverage     *float64 `json:"previous_average"`
	Delta               string   `json:"delta"`
	Students            int      `json:"students"`
	Attention           int      `json:"attention"`
	Assessments         int      `json:"assessments"`
	PreviousAssessments int      `json:"previous_assessments"`
	Classes             int      `json:"classes"`
	ClassesAtRisk       int      `json:"classes_at_risk"`
	CriticalSkills      int      `json:"critical_skills"`
}

// Thresholds ecoam os cortes usados, para a tela explicar.
type Thresholds struct {
	TrendMin           float64 `json:"trend_min"`
	RiskDrop           float64 `json:"risk_drop"`
	RiskAttentionShare float64 `json:"risk_attention_share"`
	SmallSample        int     `json:"small_sample"`
	RecurrentMin       int     `json:"recurrent_min"`
}

// ManagementResult é a inteligência de gestão do recorte.
type ManagementResult struct {
	UpdatedAt      time.Time          `json:"updated_at"`
	Year           int                `json:"year"`
	Period         PeriodRef          `json:"period"`
	Previous       *PeriodRef         `json:"previous,omitempty"`
	Periods        []PeriodRef        `json:"periods"`
	MinGrade       float64            `json:"min_grade"`
	Criteria       diagnosis.Criteria `json:"criteria"`
	Thresholds     Thresholds         `json:"thresholds"`
	Empty          bool               `json:"empty"`
	Summary        ManagementSummary  `json:"summary"`
	Trends         []Trend            `json:"trends"`
	CriticalSkills []CriticalSkill    `json:"critical_skills"`
	// HypothesisSkills: acerto baixo com evidência suficiente, mas acima do
	// corte de dificuldade. É hipótese, não fato, e a tela diz isso.
	HypothesisSkills []CriticalSkill `json:"hypothesis_skills"`
	Risks            []Risk          `json:"risks"`
	Note             string          `json:"note"`
	// classIDs são as turmas do recorte (o histórico da coordenação filtra
	// por turma).
	classIDs []string
}

// RecurrentMin é a partir de quantas habilidades em dificuldade o aluno tem
// dificuldade recorrente (F2-04; o mesmo número do aviso da F4-01).
const RecurrentMin = 2

// ManagementNote é o aviso fixo da tela e do relatório executivo.
const ManagementNote = "Os alertas e as sugestões saem de regras sobre as notas lançadas e o diagnóstico por habilidade, sem IA. " +
	"Cada um mostra os números que o sustentam e leva aos registros de origem. Hipótese aparece como hipótese. " +
	"As sugestões não substituem a decisão da equipe da escola."

// WithAudit liga o histórico da escola (o relatório executivo é registrado).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// Management calcula tendências, habilidades críticas e alertas de risco do
// período pedido (vazio: o atual), no recorte do ator. É da gestão:
// administração, direção e coordenação (no recorte dela).
func (s *Service) Management(ctx context.Context, actor lessonplan.Actor, period string) (*ManagementResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Management, access.View) {
		return nil, lessonplan.Forbidden("a inteligência de gestão é da coordenação, da direção e da administração")
	}
	period = strings.TrimSpace(period)
	if yearOnly.MatchString(period) {
		return nil, lessonplan.Invalid("escolha um período do ano letivo",
			lessonplan.FieldError{Field: "period", Reason: "period_only"})
	}
	sc, err := s.resolve(ctx, actor, Query{Period: period})
	if err != nil {
		return nil, err
	}
	// Notas do período e fatos de habilidade do ano são duas leituras grandes
	// de correções que não dependem uma da outra: saem juntas.
	//
	// Diagnóstico e atenção usam o mesmo recorte (ano todo, sem filtro de
	// habilidade): uma carga só. O recorte do período já lido serve: turmas e
	// pares avaliação × turma cobrem o ano inteiro (o período só filtra
	// depois). Muda só a seleção, que passa a ser o ano todo. Os dois só leem
	// o recorte, então podem rodar ao mesmo tempo.
	dq := DiagnosisQuery{Period: strconv.Itoa(sc.year)}
	var load *diagLoad
	g, gctx := errgroup.WithContext(ctx)
	if s.facts != nil {
		g.Go(func() (err error) {
			year := *sc
			year.whole, year.selected = true, PeriodRef{ID: dq.Period, Name: "Ano todo"}
			load, err = s.loadDiagnosisIn(gctx, actor, &year, dq)
			return err
		})
	}
	var (
		facts           []fact
		graded, pending map[*unit]int
	)
	g.Go(func() (err error) {
		facts, graded, pending, _, err = s.collect(gctx, actor.TenantID, sc, "")
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	min := sc.tm.MinGrade
	res := &ManagementResult{
		UpdatedAt: s.now().UTC(), Year: sc.year, Period: sc.selected, MinGrade: min,
		Thresholds: Thresholds{TrendMin: TrendMin, RiskDrop: RiskDrop, RiskAttentionShare: RiskAttentionShare,
			SmallSample: SmallSample, RecurrentMin: RecurrentMin},
		Trends: []Trend{}, CriticalSkills: []CriticalSkill{}, HypothesisSkills: []CriticalSkill{}, Risks: []Risk{},
		Note: ManagementNote,
	}
	idx := -1
	for i, p := range sc.tm.Periods {
		res.Periods = append(res.Periods, PeriodRef{ID: p.ID, Name: p.Name})
		if p.ID == sc.selected.ID {
			idx = i
		}
	}
	for id := range sc.classes {
		res.classIDs = append(res.classIDs, id)
	}
	sort.Strings(res.classIDs)
	var prev *PeriodRef
	if idx > 0 {
		p := res.Periods[idx-1]
		prev = &p
		res.Previous = prev
	}

	// Fatos e unidades de cada período até o escolhido.
	type cut struct {
		facts []fact
		units map[*unit]bool
	}
	cuts := map[string]cut{}
	for i := 0; i <= idx; i++ {
		pid := res.Periods[i].ID
		c := cut{units: map[*unit]bool{}}
		for _, f := range facts {
			if f.u.period == pid {
				c.facts = append(c.facts, f)
			}
		}
		for _, u := range sc.units {
			if u.period == pid {
				c.units[u] = true
			}
		}
		cuts[pid] = c
	}
	all := func(*unit) bool { return true }
	statsOf := func(pid string) Stats {
		c := cuts[pid]
		return stats(c.facts, c.units, graded, pending, min, all)
	}
	now := statsOf(sc.selected.ID)
	res.Empty = now.Students == 0
	res.Summary = ManagementSummary{Average: now.Average, Students: now.Students, Attention: now.Attention,
		Assessments: now.Assessments, Classes: len(sc.classes), Delta: "—"}
	if prev != nil {
		before := statsOf(prev.ID)
		res.Summary.PreviousAverage, res.Summary.PreviousAssessments = before.Average, before.Assessments
		res.Summary.Delta = fmtDelta(before.Average, now.Average)
	}

	// Tendências: escola, série, disciplina e turma.
	sections := []struct {
		name string
		key  func(*unit) (string, string)
		link func(k string) string
	}{
		{"Série", func(u *unit) (string, string) { return u.c.Grade, u.c.Grade }, func(string) string { return "" }}, // o Relatórios não filtra série: a linha da série está no comparativo da escola
		{"Disciplina", func(u *unit) (string, string) { return u.subject, u.subject }, func(k string) string { return "&disciplina=" + url.QueryEscape(k) }},
		{"Turma", func(u *unit) (string, string) { return u.c.ID, u.c.Name }, func(k string) string { return "&turma=" + url.QueryEscape(k) }},
	}
	byGroup := map[string]map[string]Group{} // section|periodID → key → group
	labels := map[string]map[string]string{}
	for _, sec := range sections {
		labels[sec.name] = map[string]string{}
		for i := 0; i <= idx; i++ {
			pid := res.Periods[i].ID
			c := cuts[pid]
			m := map[string]Group{}
			for _, g := range groups(c.facts, c.units, graded, pending, min, sec.key) {
				m[g.Key] = g
				labels[sec.name][g.Key] = g.Label
			}
			byGroup[sec.name+"|"+pid] = m
		}
	}
	compareLink := func(extra string) string {
		l := "/relatorios?relatorio=comparativo&periodo=" + url.QueryEscape(sc.selected.ID)
		if prev != nil {
			l += "&comparar=" + url.QueryEscape(prev.ID)
		}
		return l + extra
	}
	school := s.trend("Escola", "all", "Todas as turmas do recorte", res.Periods[:idx+1], prev, sc.selected.ID,
		func(pid string) (Stats, bool) { return statsOf(pid), true })
	school.Link = compareLink("")
	res.Trends = append(res.Trends, school)
	trendOf := map[string]Trend{}
	for _, sec := range sections {
		keys := make([]string, 0, len(labels[sec.name]))
		for k := range labels[sec.name] {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return labels[sec.name][keys[i]] < labels[sec.name][keys[j]] })
		for _, k := range keys {
			sec, k := sec, k
			t := s.trend(sec.name, k, labels[sec.name][k], res.Periods[:idx+1], prev, sc.selected.ID, func(pid string) (Stats, bool) {
				g, ok := byGroup[sec.name+"|"+pid][k]
				return g.Stats, ok
			})
			// Grupo sem nota no período escolhido nem no anterior não diz nada.
			if t.Direction == TrendNone && t.Points[len(t.Points)-1].Average == nil {
				continue
			}
			t.Link = compareLink(sec.link(k))
			res.Trends = append(res.Trends, t)
			if sec.name == "Turma" {
				trendOf[k] = t
			}
		}
	}

	// Habilidades críticas: o diagnóstico do ano todo (a evidência de uma
	// habilidade se junta ao longo do ano, F2-02), no mesmo recorte.
	if load != nil {
		d := s.diagnoseFrom(load, dq)
		res.Criteria = d.Criteria
		att := s.attentionFrom(load, AttentionQuery{DiagnosisQuery: dq, OnlyDifficulty: true}, "")
		inDifficulty := map[string]int{}
		for _, g := range att.Groups {
			inDifficulty[g.SkillCode] = g.Difficulty
		}
		classesOf := map[string][]SkillClass{}
		for _, c := range d.Classes {
			for _, sk := range c.Skills {
				if sk.Status == diagnosis.StatusDifficulty || sk.Status == diagnosis.StatusHypothesis {
					classesOf[sk.SkillCode] = append(classesOf[sk.SkillCode], SkillClass{ClassID: c.ClassID, ClassName: c.ClassName, Percent: sk.Percent, Status: sk.Status})
				}
			}
		}
		for _, sk := range d.Skills {
			if sk.Status != diagnosis.StatusDifficulty && sk.Status != diagnosis.StatusHypothesis {
				continue
			}
			cs := CriticalSkill{SkillDiagnosis: sk, Classes: classesOf[sk.SkillCode], StudentsInDifficulty: inDifficulty[sk.SkillCode],
				Link: "/radar/diagnostico?habilidade=" + url.QueryEscape(sk.SkillCode) + "&periodo=" + strconv.Itoa(sc.year)}
			if cs.Classes == nil {
				cs.Classes = []SkillClass{}
			}
			cs.Evidence = []Evidence{
				{"Acerto", pct(sk.Percent) + " (" + num(sk.Points) + " de " + num(sk.Max) + " pontos)"},
				{"Questões", strconv.Itoa(sk.Questions)},
				{"Avaliações", strconv.Itoa(sk.Assessments)},
				{"Alunos avaliados", strconv.Itoa(sk.Students)},
				{"Alunos em dificuldade", strconv.Itoa(cs.StudentsInDifficulty)},
				{"Confiança", confidenceLabel(sk.Confidence)},
			}
			if sk.Status == diagnosis.StatusDifficulty {
				cs.Suggestion = fmt.Sprintf("Sugestão: planejar a retomada de %s nas turmas listadas e conferir as questões que entraram na conta.", sk.SkillCode)
				res.CriticalSkills = append(res.CriticalSkills, cs)
			} else {
				cs.Suggestion = fmt.Sprintf("Sugestão: juntar mais evidência de %s (outra avaliação) antes de concluir.", sk.SkillCode)
				res.HypothesisSkills = append(res.HypothesisSkills, cs)
			}
		}
		byPercent := func(list []CriticalSkill) []CriticalSkill {
			sort.SliceStable(list, func(i, j int) bool {
				if list[i].Percent != list[j].Percent {
					return list[i].Percent < list[j].Percent
				}
				return list[i].SkillCode < list[j].SkillCode
			})
			if len(list) > managementTop {
				list = list[:managementTop]
			}
			return list
		}
		res.Summary.CriticalSkills = len(res.CriticalSkills)
		res.CriticalSkills = byPercent(res.CriticalSkills)
		res.HypothesisSkills = byPercent(res.HypothesisSkills)

		// Dificuldade recorrente por turma (a recorrência da F2-04).
		recurrent := map[string]int{}
		for _, st := range att.Students {
			if st.Difficulties >= RecurrentMin {
				recurrent[st.ClassID]++
			}
		}
		s.risks(res, sc, cuts[sc.selected.ID].facts, cuts[sc.selected.ID].units, graded, pending, trendOf, recurrent)
	} else {
		s.risks(res, sc, cuts[sc.selected.ID].facts, cuts[sc.selected.ID].units, graded, pending, trendOf, nil)
	}
	for _, r := range res.Risks {
		if len(r.Signals) > 0 {
			res.Summary.ClassesAtRisk++
		}
	}
	return res, nil
}

// trend monta a tendência de um grupo pelos períodos até o escolhido.
func (s *Service) trend(section, key, label string, periods []PeriodRef, prev *PeriodRef, selected string, at func(pid string) (Stats, bool)) Trend {
	t := Trend{Section: section, Key: key, Label: label, Direction: TrendNone, Points: []TrendPoint{}}
	var now, before Stats
	for _, p := range periods {
		st, _ := at(p.ID)
		t.Points = append(t.Points, TrendPoint{PeriodID: p.ID, Name: p.Name, Average: st.Average, Students: st.Students, Assessments: st.Assessments})
		if p.ID == selected {
			now = st
		}
		if prev != nil && p.ID == prev.ID {
			before = st
		}
	}
	if prev == nil || now.Average == nil || before.Average == nil {
		return t
	}
	d := round1(round1(*now.Average) - round1(*before.Average))
	t.Delta = &d
	switch {
	case d >= TrendMin:
		t.Direction = TrendUp
	case d <= -TrendMin:
		t.Direction = TrendDown
	default:
		t.Direction = TrendStable
	}
	t.UnequalAssessments = now.Assessments != before.Assessments
	t.SmallSample = now.Students < SmallSample || before.Students < SmallSample
	t.Evidence = []Evidence{
		{"Média · " + prev.Name, fmtScore(before.Average)},
		{"Média · " + periodName(periods, selected), fmtScore(now.Average)},
		{"Diferença", fmtDelta(before.Average, now.Average)},
		{"Avaliações", strconv.Itoa(before.Assessments) + " → " + strconv.Itoa(now.Assessments)},
		{"Alunos com nota", strconv.Itoa(before.Students) + " → " + strconv.Itoa(now.Students)},
	}
	return t
}

// risks monta os sinais de risco de cada turma do recorte no período.
func (s *Service) risks(res *ManagementResult, sc *scoped, facts []fact, units map[*unit]bool, graded, pending map[*unit]int, trends map[string]Trend, recurrent map[string]int) {
	period := sc.selected
	byClass := map[string]Group{}
	for _, g := range groups(facts, units, graded, pending, res.MinGrade, func(u *unit) (string, string) { return u.c.ID, u.c.Name }) {
		byClass[g.Key] = g
	}
	ids := make([]string, 0, len(sc.classes))
	for id := range sc.classes {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return sc.classes[ids[i]].Name < sc.classes[ids[j]].Name })
	report := func(id string) string {
		return "/relatorios?relatorio=turma&turma=" + url.QueryEscape(id) + "&periodo=" + url.QueryEscape(period.ID)
	}
	for _, id := range ids {
		c := sc.classes[id]
		g := byClass[id]
		r := Risk{ClassID: id, ClassName: c.Name, Signals: []RiskSignal{}}
		small := ""
		if g.Students > 0 && g.Students < SmallSample {
			small = fmt.Sprintf("Amostra pequena: %d %s com nota no período.", g.Students, plural(g.Students, "aluno", "alunos"))
		}
		studentsEv := Evidence{"Alunos com nota", strconv.Itoa(g.Students)}
		assessEv := Evidence{"Avaliações no período", strconv.Itoa(g.Assessments)}
		if g.Average != nil && *g.Average < res.MinGrade {
			r.Signals = append(r.Signals, RiskSignal{Kind: RiskBelowMin,
				Text:       fmt.Sprintf("Média %s no %s, abaixo da média mínima de %s.", fmtScore(g.Average), strings.ToLower(period.Name), fmtScore(&res.MinGrade)),
				Evidence:   []Evidence{{"Média da turma", fmtScore(g.Average)}, {"Média mínima", fmtScore(&res.MinGrade)}, studentsEv, assessEv},
				Suggestion: "Sugestão: rever com o professor as avaliações do período e os alunos abaixo da média mínima.",
				Link:       report(id), Caveat: small})
		}
		if t, ok := trends[id]; ok && t.Delta != nil && *t.Delta <= -RiskDrop {
			caveat := small
			if t.UnequalAssessments {
				caveat = strings.TrimSpace(caveat + " Os dois períodos têm quantidades diferentes de avaliações; parte da queda pode vir disso.")
			}
			r.Signals = append(r.Signals, RiskSignal{Kind: RiskFalling,
				Text:       fmt.Sprintf("Média caiu %s pontos do %s para o %s.", fmtScore(ptr(-*t.Delta)), strings.ToLower(res.Previous.Name), strings.ToLower(period.Name)),
				Evidence:   t.Evidence,
				Suggestion: "Sugestão: comparar as avaliações dos dois períodos antes de concluir que a turma piorou.",
				Link:       t.Link, Caveat: caveat})
		}
		if g.Students > 0 && float64(g.Attention) >= RiskAttentionShare*float64(g.Students) {
			share := float64(g.Attention) * 100 / float64(g.Students)
			r.Signals = append(r.Signals, RiskSignal{Kind: RiskAttention,
				Text:       fmt.Sprintf("%d de %d alunos (%s) com média abaixo de %s, a média mínima.", g.Attention, g.Students, pct(share), fmtScore(&res.MinGrade)),
				Evidence:   []Evidence{{LabelBelowMin, strconv.Itoa(g.Attention)}, studentsEv, {"Corte do alerta", pct(RiskAttentionShare*100) + " dos alunos"}},
				Suggestion: "Sugestão: avaliar uma recuperação para os alunos abaixo da média mínima.",
				Link:       report(id), Caveat: small})
		}
		if n := recurrent[id]; n > 0 {
			r.Signals = append(r.Signals, RiskSignal{Kind: RiskRecurrent,
				Text: fmt.Sprintf("%d %s com dificuldade em %d ou mais habilidades em %d.", n, plural(n, "aluno", "alunos"), RecurrentMin, sc.year),
				Evidence: []Evidence{{"Alunos com dificuldade recorrente", strconv.Itoa(n)},
					{"Critério", fmt.Sprintf("dificuldade identificada em %d ou mais habilidades, com evidência suficiente", RecurrentMin)}},
				Suggestion: "Sugestão: registrar uma intervenção para esses alunos.",
				Link:       "/radar/diagnostico?visao=atencao&turma=" + url.QueryEscape(id) + "&mostrar=dificuldade"})
		}
		if len(r.Signals) == 0 {
			continue
		}
		r.Level = RiskModerate
		for _, sg := range r.Signals {
			if sg.Kind == RiskBelowMin {
				r.Level = RiskHigh
			}
		}
		if len(r.Signals) >= 2 {
			r.Level = RiskHigh
		}
		res.Risks = append(res.Risks, r)
	}
	sort.SliceStable(res.Risks, func(i, j int) bool {
		a, b := res.Risks[i], res.Risks[j]
		if (a.Level == RiskHigh) != (b.Level == RiskHigh) {
			return a.Level == RiskHigh
		}
		if len(a.Signals) != len(b.Signals) {
			return len(a.Signals) > len(b.Signals)
		}
		return a.ClassName < b.ClassName
	})
}

// recordExecutive registra no histórico da escola que o relatório executivo
// foi gerado (PRD §9.5: registro de operações relevantes).
func (s *Service) recordExecutive(ctx context.Context, actor lessonplan.Actor, res *ManagementResult, classIDs []string) {
	if s.audit == nil {
		return
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: audit.ExecutiveReport, ClassIDs: classIDs,
		Target: "period:" + res.Period.ID, TargetLabel: "Relatório executivo · " + res.Period.Name + " de " + strconv.Itoa(res.Year)})
}

func periodName(periods []PeriodRef, id string) string {
	for _, p := range periods {
		if p.ID == id {
			return p.Name
		}
	}
	return id
}

func pct(v float64) string {
	return strings.Replace(strconv.FormatFloat(round1(v), 'f', -1, 64), ".", ",", 1) + "%"
}

func num(v float64) string {
	return strings.Replace(strconv.FormatFloat(round1(v), 'f', -1, 64), ".", ",", 1)
}

func ptr(v float64) *float64 { return &v }

func confidenceLabel(c diagnosis.Confidence) string {
	switch c {
	case diagnosis.ConfidenceHigh:
		return "alta"
	case diagnosis.ConfidenceMedium:
		return "média"
	}
	return "baixa"
}
