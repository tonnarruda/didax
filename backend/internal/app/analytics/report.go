package analytics

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Relatórios do PRD §6.3 (F1-12). Cada relatório é uma tabela montada só a
// partir do Result do serviço: a tela e o PDF (F1-13) desenham a mesma
// tabela, célula por célula, então os números não têm como divergir.

// Tipos de relatório.
const (
	ReportClass      = "turma"
	ReportSubject    = "disciplina"
	ReportStudent    = "aluno"
	ReportAssessment = "avaliacao"
	ReportTeacher    = "professor"
	ReportEvolution  = "evolucao"
	ReportCompare    = "comparativo"
)

// ReportKinds são os relatórios, na ordem da tela.
var ReportKinds = []string{ReportClass, ReportSubject, ReportStudent, ReportAssessment, ReportTeacher, ReportEvolution, ReportCompare}

var reportTitles = map[string]string{
	ReportClass: "Relatório por turma", ReportSubject: "Relatório por disciplina", ReportStudent: "Relatório por aluno",
	ReportAssessment: "Relatório por avaliação", ReportTeacher: "Relatório por professor", ReportEvolution: "Evolução por período",
	ReportCompare: "Comparativo entre períodos",
}

// ReportColumn é uma coluna da tabela.
type ReportColumn struct {
	Label   string  `json:"label"`
	Numeric bool    `json:"numeric"`
	Weight  float64 `json:"-"`
	// Alert: a célula desta coluna fica em destaque nas linhas em alerta
	// (comparativo: as quantidades de avaliações que diferem).
	Alert bool `json:"alert,omitempty"`
}

// ReportRow é uma linha: as células já formatadas (pt-BR, uma casa) e, se
// houver, o registro de origem (Ref) para chegar até ele.
type ReportRow struct {
	Key   string   `json:"key"`
	Ref   *Ref     `json:"ref,omitempty"`
	Cells []string `json:"cells"`
	Alert bool     `json:"alert"`
	// SmallSample marca o grupo com poucos alunos com nota (F04-5).
	SmallSample bool `json:"small_sample,omitempty"`
}

// Ref aponta o registro de origem de uma linha.
type Ref struct {
	Type string `json:"type"` // class, assessment, student
	ID   string `json:"id"`
}

// LabelBelowMin é o nome do indicador I-04 (F-04): alunos com média abaixo da
// média mínima do ano letivo. A dificuldade por habilidade é outra conta.
const LabelBelowMin = "Alunos abaixo da média mínima"

// belowCut é o mesmo indicador em coluna estreita, com o corte da escola.
func belowCut(min float64) string { return "Abaixo de " + fmtScore(&min) }

// SummaryItem é um número do resumo do relatório.
type SummaryItem struct {
	// Key identifica o número para a tela, que não depende do rótulo.
	Key   string `json:"key,omitempty"`
	Label string `json:"label"`
	Value string `json:"value"`
	// Base é sobre quantos o número foi calculado (F04-3).
	Base string `json:"base,omitempty"`
	// SmallSample marca o número calculado sobre poucos alunos (F04-5).
	SmallSample bool `json:"small_sample,omitempty"`
}

// isSmall diz se n alunos com nota são amostra pequena. Zero não é amostra:
// aí o número nem existe.
func isSmall(n int) bool { return n > 0 && n < SmallSample }

// withGrade é a base dos números de nota: "12 alunos com nota".
func withGrade(n int) string {
	return fmt.Sprintf("%d %s com nota", n, plural(n, "aluno", "alunos"))
}

// smallNote explica a marca, quando algum número a leva.
func smallNote(rep *Report) string {
	marked := false
	for _, it := range rep.Summary {
		marked = marked || it.SmallSample
	}
	for _, r := range rep.Rows {
		marked = marked || r.SmallSample
	}
	if !marked {
		return ""
	}
	return fmt.Sprintf(" Amostra pequena (* no PDF) = menos de %d alunos com nota: um aluno só já muda muito o número.", SmallSample)
}

// Report é um relatório pronto para a tela e para o PDF.
type Report struct {
	Kind      string      `json:"kind"`
	Title     string      `json:"title"`
	Subtitle  string      `json:"subtitle"`
	UpdatedAt time.Time   `json:"updated_at"`
	Period    PeriodRef   `json:"period"`
	Periods   []PeriodRef `json:"periods"`
	MinGrade  float64     `json:"min_grade"`
	// SmallSample é o corte de amostra pequena (F04-5).
	SmallSample int            `json:"small_sample"`
	Filters     Filters        `json:"filters"`
	Options     Options        `json:"options"`
	Empty       bool           `json:"empty"`
	Summary     []SummaryItem  `json:"summary"`
	Columns     []ReportColumn `json:"columns"`
	Rows        []ReportRow    `json:"rows"`
	Note        string         `json:"note"`
	// StudentName é o nome do aluno filtrado (relatório de um aluno).
	StudentName string `json:"student_name,omitempty"`
	// Comparativo (F4-04): o segundo período (B), as opções para ele e se
	// os dois são do mesmo ano (entre anos, sem filtro nem linha de turma).
	Compare        *PeriodRef  `json:"compare,omitempty"`
	CompareOptions []PeriodRef `json:"compare_options,omitempty"`
	SameYear       bool        `json:"same_year,omitempty"`
}

// Report calcula o relatório pedido.
func (s *Service) Report(ctx context.Context, actor lessonplan.Actor, kind string, q Query) (*Report, error) {
	if reportTitles[kind] == "" {
		return nil, lessonplan.NotFound("relatório não encontrado")
	}
	if kind == ReportCompare {
		return s.compareReport(ctx, actor, q)
	}
	r, err := s.Compute(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	return BuildReport(kind, r), nil
}

// BuildReport monta o relatório a partir dos indicadores.
func BuildReport(kind string, r *Result) *Report {
	out := &Report{
		Kind: kind, Title: reportTitles[kind], UpdatedAt: r.UpdatedAt, Period: r.Period, Periods: r.Periods,
		MinGrade: r.MinGrade, SmallSample: SmallSample, Filters: r.Filters, Options: r.Options, Empty: r.Empty, Rows: []ReportRow{},
	}
	out.Subtitle = subtitle(r)
	for _, st := range r.Students {
		if st.ID == r.Filters.StudentID {
			out.StudentName = st.Name
		}
	}
	o := r.Overview
	out.Summary = []SummaryItem{
		{Key: "average", Label: "Média", Value: fmtScore(o.Average), Base: withGrade(o.Students), SmallSample: isSmall(o.Students)}, {Key: "graded_students", Label: "Alunos com nota", Value: strconv.Itoa(o.Students)},
		{Key: "attention", Label: LabelBelowMin, Value: strconv.Itoa(o.Attention), Base: "de " + withGrade(o.Students), SmallSample: isSmall(o.Students)}, {Key: "assessments", Label: "Avaliações", Value: strconv.Itoa(o.Assessments)},
		{Key: "rate", Label: "Correção", Value: fmtRate(o.CorrectionRate), Base: fmt.Sprintf("%d de %d envios", o.Graded, o.Graded+o.Pending)}, {Key: "without_grade", Label: "Sem nota", Value: strconv.Itoa(o.WithoutGrade)},
	}
	below := func(v *float64) bool { return v != nil && *v < r.MinGrade }
	groupCols := func(first string) []ReportColumn {
		return []ReportColumn{{Label: first, Weight: 3}, {Label: "Com nota", Numeric: true}, {Label: "Média", Numeric: true},
			{Label: belowCut(r.MinGrade), Numeric: true}, {Label: "Avaliações", Numeric: true}, {Label: "Corrigidas", Numeric: true}, {Label: "Pendentes", Numeric: true}}
	}
	groupRow := func(g Group, ref *Ref) ReportRow {
		return ReportRow{Key: g.Key, Ref: ref, Alert: below(g.Average), SmallSample: isSmall(g.Students), Cells: []string{
			g.Label, strconv.Itoa(g.Students), fmtScore(g.Average), strconv.Itoa(g.Attention),
			strconv.Itoa(g.Assessments), strconv.Itoa(g.Graded), strconv.Itoa(g.Pending)}}
	}
	switch kind {
	case ReportClass:
		out.Columns = groupCols("Turma")
		for _, g := range r.ByClass {
			out.Rows = append(out.Rows, groupRow(g, &Ref{Type: "class", ID: g.Key}))
		}
	case ReportSubject:
		out.Columns = groupCols("Disciplina")
		for _, g := range r.BySubject {
			out.Rows = append(out.Rows, groupRow(g, nil))
		}
	case ReportTeacher:
		out.Columns = groupCols("Professor")
		for _, g := range r.ByTeacher {
			out.Rows = append(out.Rows, groupRow(g, nil))
		}
	case ReportStudent:
		out.Columns = []ReportColumn{{Label: "Aluno", Weight: 3}, {Label: "Turma", Weight: 1.5}, {Label: "Notas", Numeric: true},
			{Label: "Média", Numeric: true}, {Label: "Situação", Weight: 1.3}}
		for _, st := range r.Students {
			status := "—"
			if st.Attention {
				status = belowCut(r.MinGrade)
			}
			avg := st.Average
			out.Rows = append(out.Rows, ReportRow{Key: st.ID, Ref: &Ref{Type: "student", ID: st.ID}, Alert: st.Attention,
				Cells: []string{nonEmpty(st.Name, "Aluno"), st.ClassName, strconv.Itoa(st.Graded), fmtScore(&avg), status}})
		}
	case ReportAssessment:
		out.Columns = []ReportColumn{{Label: "Avaliação", Weight: 3}, {Label: "ID", Weight: 2}, {Label: "Tipo", Weight: 1.2},
			{Label: "Disciplina", Weight: 1.5}, {Label: "Turmas", Weight: 1.5}, {Label: "Na média", Weight: 1},
			{Label: "Alunos", Numeric: true}, {Label: "Média", Numeric: true}, {Label: "Pendentes", Numeric: true}}
		for _, a := range r.ByAssessment {
			counts := "Sim"
			if !a.Counts {
				counts = "Não"
			}
			out.Rows = append(out.Rows, ReportRow{Key: a.ID, Ref: &Ref{Type: "assessment", ID: a.ID}, Alert: below(a.Average), SmallSample: isSmall(a.Students),
				Cells: []string{a.Title, a.ID, kindLabel(a.Kind), nonEmpty(a.Subject, "—"), strings.Join(a.Classes, ", "), counts,
					strconv.Itoa(a.Students), fmtScore(a.Average), strconv.Itoa(a.Pending)}})
		}
	case ReportEvolution:
		out.Columns = []ReportColumn{{Label: "Período", Weight: 3}, {Label: "Média", Numeric: true},
			{Label: "Alunos com nota", Numeric: true}, {Label: belowCut(r.MinGrade), Numeric: true}}
		for _, p := range r.Evolution {
			out.Rows = append(out.Rows, ReportRow{Key: p.PeriodID, Alert: below(p.Average), SmallSample: isSmall(p.Students),
				Cells: []string{p.Name, fmtScore(p.Average), strconv.Itoa(p.Students), strconv.Itoa(p.Attention)}})
		}
	}
	switch {
	case kind == ReportEvolution:
		out.Note = "A evolução mostra sempre o ano letivo inteiro, com os mesmos filtros. Período sem nota aparece com \"—\", e não como zero."
	case r.Empty:
		out.Note = "Sem dados suficientes: nenhum aluno tem nota corrigida neste recorte."
	default:
		out.Note = fmt.Sprintf("Média do grupo = média das médias dos alunos, ponderadas pelos pontos de cada avaliação. Abaixo da média mínima = média do aluno abaixo de %s, o corte do ano letivo.", fmtScore(&r.MinGrade))
	}
	out.Note += smallNote(out)
	return out
}

func subtitle(r *Result) string {
	return r.Period.Name + " · " + subtitleFilters(r) + "atualizado em " + fmtTime(r.UpdatedAt)
}

func fmtTime(t time.Time) string { return t.In(terms.Location).Format("02/01/2006 15:04") }

// subtitleFilters são os filtros do recorte, cada um seguido de " · ".
func subtitleFilters(r *Result) string {
	parts := []string{}
	add := func(label, id string, opts []Option) {
		if id == "" {
			return
		}
		name := id
		for _, o := range opts {
			if o.ID == id {
				name = o.Label
			}
		}
		parts = append(parts, label+" "+name)
	}
	add("Turma", r.Filters.ClassID, r.Options.Classes)
	if r.Filters.Subject != "" {
		parts = append(parts, "Disciplina "+r.Filters.Subject)
	}
	if r.Filters.Grade != "" {
		parts = append(parts, "Série "+r.Filters.Grade)
	}
	add("Professor", r.Filters.TeacherID, r.Options.Teachers)
	if r.Filters.StudentID != "" {
		name := r.Filters.StudentID
		for _, st := range r.Students {
			if st.ID == r.Filters.StudentID && st.Name != "" {
				name = st.Name
			}
		}
		parts = append(parts, "Aluno "+name)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " · ") + " · "
}

var kindLabels = map[string]string{"prova": "Prova", "simulado": "Simulado", "trabalho": "Trabalho", "atividade": "Atividade"}

func kindLabel(k string) string {
	if l := kindLabels[k]; l != "" {
		return l
	}
	return k
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

// fmtScore escreve a nota com uma casa e vírgula; "—" sem valor.
func fmtScore(v *float64) string {
	if v == nil {
		return "—"
	}
	return strings.Replace(strconv.FormatFloat(round1(*v), 'f', 1, 64), ".", ",", 1)
}

func fmtRate(v *float64) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf("%d%%", int(*v+0.5))
}
