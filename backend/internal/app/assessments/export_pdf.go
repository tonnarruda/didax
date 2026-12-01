package assessments

import (
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// renderAssessmentPDF monta a prova em PDF com as mesmas opções do HTML:
// cabeçalho, uma ou duas colunas, pontos, fonte BNCC e gabarito em página
// própria. Cada questão fica inteira numa coluna quando cabe.
func renderAssessmentPDF(value *assessment.Assessment, opts ExportOptions) ([]byte, error) {
	out, err := buildAssessmentPDF(value, opts).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF da prova", err)
	}
	return out, nil
}

func buildAssessmentPDF(value *assessment.Assessment, opts ExportOptions) *pdfdoc.Doc {
	d := pdfdoc.New(pdfdoc.Options{Title: value.Title})
	muted := pdfdoc.Ptr(pdfdoc.Hex("#64748b"))

	if opts.IncludeHeader {
		d.Add(pdfHeader(value, opts.HeaderVariant))
	}
	meta := strings.Join(nonEmpty(value.Subject, value.Grade), " · ")
	title := []pdfdoc.Item{pdfdoc.Para{Text: value.Title, Size: 16, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)}}
	if meta != "" {
		title = append(title, pdfdoc.Para{Text: meta, Size: 9.5, Color: muted, Before: 1})
	}
	d.Add(pdfdoc.Block{Items: title, Keep: true, After: 6})

	if opts.Layout == LayoutTwoColumn {
		d.Columns(2, 8)
	}
	for i, item := range value.Items {
		d.Add(pdfQuestion(i, item, opts, muted))
	}

	if opts.IncludeAnswerKey {
		d.Columns(1, 0)
		d.NewPage()
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
			pdfdoc.Para{Text: "Gabarito", Size: 13, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)},
			pdfdoc.Rule{Color: pdfdoc.Navy, Thickness: 0.6, Before: 1.5, After: 3},
		}})
		for i, item := range value.Items {
			d.Add(pdfdoc.Block{Keep: true, After: 1.5, Items: []pdfdoc.Item{
				pdfdoc.Para{Text: formatAnswer(item), Size: 10.5, Hang: fmt.Sprintf("%d.", i+1), HangW: 8},
			}})
		}
	}
	return d
}

func pdfHeader(value *assessment.Assessment, variant int) pdfdoc.Block {
	school := "Escola"
	if variant%3 == 1 {
		school = "Unidade escolar"
	} else if variant%3 == 2 {
		school = "Instituição de ensino"
	}
	line := func(s string) pdfdoc.Item { return pdfdoc.Para{Text: s, Size: 9.5, LineSpacing: 1.8} }
	grade := value.Grade
	if grade == "" {
		grade = "________"
	}
	return pdfdoc.Block{
		Keep: true, Pad: 4, After: 6,
		Fill: pdfdoc.Ptr(pdfdoc.Hex("#f8fafc")), Border: pdfdoc.Ptr(pdfdoc.Hex("#cbd5e1")),
		Items: []pdfdoc.Item{
			pdfdoc.Para{Text: school, Size: 10, Style: pdfdoc.Bold},
			line("Aluno(a): ______________________________________________"),
			line("Professor(a): ___________________________________________"),
			line("Ano escolar: " + grade + "        Turma: ________"),
			line("Data: ____ / ____ / ________"),
		},
	}
}

func pdfQuestion(i int, item assessment.AssessmentItem, opts ExportOptions, muted *pdfdoc.Color) pdfdoc.Block {
	items := []pdfdoc.Item{pdfdoc.Para{Text: item.Prompt, Size: 10.5, Hang: fmt.Sprintf("%d.", i+1), HangW: 7, HangColor: pdfdoc.Ptr(pdfdoc.Navy)}}
	if opts.IncludePoints {
		items = append(items, pdfdoc.Para{Text: fmt.Sprintf("(%g pts)", item.Points), Size: 8.5, Color: muted, Indent: 7})
	}
	if opts.IncludeSource && len(item.SkillCodes) > 0 {
		items = append(items, pdfdoc.Para{Text: "Fonte / BNCC: " + strings.Join(item.SkillCodes, ", "), Size: 8, Color: muted, Indent: 7, Before: 0.5})
	}
	switch item.Type {
	case question.TypeMCQ:
		for j, choice := range item.Choices {
			items = append(items, pdfdoc.Para{Text: choice, Size: 10, Indent: 9, Hang: string(rune('A'+j%26)) + ")", HangW: 6, Before: 1})
		}
	case question.TypeTrueFalse:
		items = append(items, pdfdoc.Para{Text: "(   ) Verdadeiro        (   ) Falso", Size: 10, Indent: 7, Before: 1.5})
	default:
		items = append(items, pdfdoc.Lines{Count: 3, Gap: 7})
	}
	return pdfdoc.Block{Items: items, Keep: true, After: 5}
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
