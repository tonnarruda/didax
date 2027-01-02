package analytics

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// ExecutivePDF é o relatório executivo (F4-05): o mesmo ManagementResult da
// tela, em seções. extra são seções de outros módulos (efeito das
// intervenções). Gerar entra no histórico da escola.
func (s *Service) ExecutivePDF(ctx context.Context, actor lessonplan.Actor, period string, extra ...ExecutiveSection) (*Export, error) {
	res, err := s.Management(ctx, actor, period)
	if err != nil {
		return nil, err
	}
	body, err := RenderExecutivePDF(res, extra...).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o relatório executivo", err)
	}
	s.recordExecutive(ctx, actor, res, res.classIDs)
	return &Export{Filename: "relatorio-executivo-" + strings.ReplaceAll(res.Period.ID, "/", "-") + ".pdf",
		ContentType: "application/pdf", Body: body}, nil
}

// ExecutiveSection é uma seção que outro módulo põe no relatório: uma frase e
// uma tabela com a primeira coluna de texto e as demais de número.
type ExecutiveSection struct {
	Title, Lead, Empty string
	Columns            []string
	Rows               [][]string
}

// ExecutiveTables são as tabelas do relatório executivo, célula por célula.
// O teste compara com o que o PDF desenhou.
type ExecutiveTables struct {
	Summary []SummaryItem
	Risks   [][]string
	Skills  [][]string
	Hyp     [][]string
	Trends  [][]string
}

// BuildExecutive monta as tabelas a partir do resultado.
func BuildExecutive(res *ManagementResult) ExecutiveTables {
	var t ExecutiveTables
	prev := "—"
	if res.Previous != nil {
		prev = res.Previous.Name
	}
	t.Summary = []SummaryItem{
		{Label: "Média · " + res.Period.Name, Value: fmtScore(res.Summary.Average), Base: withGrade(res.Summary.Students), SmallSample: isSmall(res.Summary.Students)},
		{Label: "Média · " + prev, Value: fmtScore(res.Summary.PreviousAverage)},
		{Label: "Diferença", Value: res.Summary.Delta},
		{Label: LabelBelowMin, Value: fmt.Sprintf("%d de %d", res.Summary.Attention, res.Summary.Students), Base: "média abaixo de " + fmtScore(&res.MinGrade)},
		{Label: "Turmas com alerta", Value: fmt.Sprintf("%d de %d", res.Summary.ClassesAtRisk, res.Summary.Classes)},
		{Label: "Habilidades em dificuldade", Value: strconv.Itoa(res.Summary.CriticalSkills)},
	}
	for _, r := range res.Risks {
		for _, sg := range r.Signals {
			ev := []string{}
			for _, e := range sg.Evidence {
				ev = append(ev, e.Label+": "+e.Value)
			}
			text := sg.Text
			if sg.Caveat != "" {
				text += " Cuidado: " + sg.Caveat
			}
			t.Risks = append(t.Risks, []string{r.ClassName, levelLabel(r.Level), text, strings.Join(ev, "; "), sg.Suggestion})
		}
	}
	skill := func(cs CriticalSkill) []string {
		// As mesmas turmas da tela, com o acerto de cada uma: na hipótese a
		// turma também está em hipótese (achado no teste: o PDF listava só as
		// turmas em dificuldade e mostrava "—" onde a tela mostrava a turma).
		names := []string{}
		for _, c := range cs.Classes {
			names = append(names, c.ClassName+" ("+pct(c.Percent)+")")
		}
		classes := strings.Join(names, ", ")
		if classes == "" {
			classes = "—"
		}
		small := ""
		if isSmall(cs.Students) {
			small = " · amostra pequena"
		}
		return []string{cs.SkillCode, pct(cs.Percent), fmt.Sprintf("%d questões · %d avaliações · %d alunos", cs.Questions, cs.Assessments, cs.Students) + small,
			strconv.Itoa(cs.StudentsInDifficulty), classes, confidenceLabel(cs.Confidence)}
	}
	for _, cs := range res.CriticalSkills {
		t.Skills = append(t.Skills, skill(cs))
	}
	for _, cs := range res.HypothesisSkills {
		t.Hyp = append(t.Hyp, skill(cs))
	}
	for _, tr := range res.Trends {
		if tr.Direction == TrendNone {
			continue
		}
		cav := []string{}
		if tr.UnequalAssessments {
			cav = append(cav, "avaliações diferentes")
		}
		if tr.SmallSample {
			cav = append(cav, "amostra pequena")
		}
		c := strings.Join(cav, "; ")
		if c == "" {
			c = "—"
		}
		var before, after *float64
		if n := len(tr.Points); n >= 2 {
			before, after = tr.Points[n-2].Average, tr.Points[n-1].Average
		}
		t.Trends = append(t.Trends, []string{tr.Section, tr.Label, fmtScore(before), fmtScore(after), fmtDelta(before, after), directionLabel(tr.Direction), c})
	}
	return t
}

// RenderExecutivePDF desenha o relatório executivo.
func RenderExecutivePDF(res *ManagementResult, extra ...ExecutiveSection) *pdfdoc.Doc {
	t := BuildExecutive(res)
	d := pdfdoc.New(pdfdoc.Options{Title: "Relatório executivo · Didax", Landscape: true})
	sub := res.Period.Name + " de " + strconv.Itoa(res.Year)
	if res.Previous != nil {
		sub += ", comparado com o " + strings.ToLower(res.Previous.Name)
	}
	sub += " · atualizado em " + fmtTime(res.UpdatedAt)
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Relatório executivo", Size: 18, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)},
		pdfdoc.Para{Text: sub, Size: 9.5, Color: pdfdoc.Ptr(pdfdoc.Muted), Before: 1},
		pdfdoc.Rule{Color: pdfdoc.Violet, Thickness: 0.8, Before: 3, After: 4},
	}})
	var summary []string
	for _, it := range t.Summary {
		summary = append(summary, summaryText(it))
	}
	d.Add(pdfdoc.Block{After: 4, Items: []pdfdoc.Item{pdfdoc.Para{Text: strings.Join(summary, "   ·   "), Size: 10, Style: pdfdoc.SemiBold}}})

	section := func(title, empty string, cols []pdfdoc.TableColumn, rows [][]string) {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{Before: 5, Text: title, Size: 12.5, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)}}})
		if len(rows) == 0 {
			d.Add(pdfdoc.Block{After: 2, Items: []pdfdoc.Item{pdfdoc.Para{Text: empty, Size: 9.5, Color: pdfdoc.Ptr(pdfdoc.Muted)}}})
			return
		}
		d.Add(pdfdoc.Block{After: 4, Items: []pdfdoc.Item{pdfdoc.Table{Columns: cols, Rows: rows, Wrap: true}}})
	}
	section("Alertas de risco pedagógico", "Nenhuma turma com alerta neste período.", []pdfdoc.TableColumn{
		{Label: "Turma", Weight: 1}, {Label: "Nível", Weight: 0.8}, {Label: "Alerta", Weight: 3}, {Label: "Evidência", Weight: 3}, {Label: "Sugestão", Weight: 2.6},
	}, t.Risks)
	skillCols := []pdfdoc.TableColumn{
		{Label: "Habilidade", Weight: 1.1}, {Label: "Acerto", Weight: 0.8, Right: true}, {Label: "Evidência", Weight: 2.6},
		{Label: "Alunos em dificuldade", Weight: 1.2, Right: true}, {Label: "Turmas", Weight: 2.4}, {Label: "Confiança", Weight: 0.9},
	}
	section("Habilidades críticas (dificuldade identificada)", "Nenhuma habilidade com dificuldade identificada no ano.", skillCols, t.Skills)
	section("Hipóteses de dificuldade (ainda não é conclusão)", "Nenhuma hipótese de dificuldade no ano.", skillCols, t.Hyp)
	section("Tendências", "Sem período anterior com nota para comparar.", []pdfdoc.TableColumn{
		{Label: "Recorte", Weight: 1}, {Label: "Grupo", Weight: 2.2}, {Label: "Antes", Weight: 0.8, Right: true}, {Label: "Agora", Weight: 0.8, Right: true},
		{Label: "Diferença", Weight: 0.9, Right: true}, {Label: "Tendência", Weight: 0.9}, {Label: "Cuidado", Weight: 2},
	}, t.Trends)
	for _, x := range extra {
		cols := []pdfdoc.TableColumn{}
		for i, label := range x.Columns {
			cols = append(cols, pdfdoc.TableColumn{Label: label, Weight: 1.2, Right: i > 0})
		}
		section(x.Title, x.Empty, cols, x.Rows)
		if x.Lead != "" {
			d.Add(pdfdoc.Block{After: 2, Items: []pdfdoc.Item{pdfdoc.Para{Text: x.Lead, Size: 9.5}}})
		}
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{Before: 4, Text: ManagementNote, Size: 8.5, Color: pdfdoc.Ptr(pdfdoc.Muted)}}})
	return d
}

func levelLabel(l string) string {
	if l == RiskHigh {
		return "Alto"
	}
	return "Moderado"
}

func directionLabel(d string) string {
	switch d {
	case TrendUp:
		return "Alta"
	case TrendDown:
		return "Queda"
	case TrendStable:
		return "Estável"
	}
	return "—"
}
