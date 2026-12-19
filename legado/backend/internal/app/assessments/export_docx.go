package assessments

import (
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/docx"
)

// renderAssessmentDOCX monta a prova em .docx com as mesmas opções do PDF:
// cabeçalho, uma ou duas colunas, pontos, fonte BNCC e gabarito em página
// própria. Cada questão fica inteira (keepNext/keepLines) quando cabe.
func renderAssessmentDOCX(value *assessment.Assessment, opts ExportOptions) ([]byte, error) {
	out, err := buildAssessmentDOCX(value, opts).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o DOCX da prova", err)
	}
	return out, nil
}

const (
	docxNavy  = "101738"
	docxMuted = "64748B"
)

func buildAssessmentDOCX(value *assessment.Assessment, opts ExportOptions) *docx.Doc {
	d := docx.New(value.Title)
	if opts.IncludeHeader {
		d.Box(docxHeader(value, opts.HeaderVariant), "F8FAFC", "CBD5E1")
	}
	d.Para(docx.P{Runs: []docx.Run{{Text: value.Title, Bold: true, Size: 16, Color: docxNavy}}, KeepNext: true})
	if meta := strings.Join(nonEmpty(value.Subject, value.Grade), " · "); meta != "" {
		d.Para(docx.P{Runs: []docx.Run{{Text: meta, Size: 9.5, Color: docxMuted}}, Before: 2})
	}
	d.Para(docx.P{After: 6})

	twoColumns := opts.Layout == LayoutTwoColumn
	if twoColumns {
		d.Section(2, false)
	}
	for i, item := range value.Items {
		paras, lines := docxQuestion(i, item, opts)
		for _, p := range paras {
			d.Para(p)
		}
		if lines > 0 {
			d.AnswerLines(lines)
			d.Para(docx.P{After: 6})
		}
	}

	if opts.IncludeAnswerKey {
		title := docx.P{Runs: []docx.Run{{Text: "Gabarito", Bold: true, Size: 13, Color: docxNavy}}, After: 6, KeepNext: true}
		if twoColumns {
			d.Section(1, true)
		} else {
			title.PageBreakBefore = true
		}
		d.Para(title)
		for i, item := range value.Items {
			d.Para(docx.P{Runs: []docx.Run{{Text: fmt.Sprintf("%d.\t", i+1), Bold: true}, {Text: formatAnswer(item)}}, Hanging: 8, After: 3})
		}
	}
	return d
}

func docxHeader(value *assessment.Assessment, variant int) []docx.P {
	school := "Escola"
	if variant%3 == 1 {
		school = "Unidade escolar"
	} else if variant%3 == 2 {
		school = "Instituição de ensino"
	}
	grade := value.Grade
	if grade == "" {
		grade = "________"
	}
	line := func(s string) docx.P { return docx.P{Runs: []docx.Run{{Text: s, Size: 10}}, After: 4} }
	return []docx.P{
		{Runs: []docx.Run{{Text: school, Bold: true, Size: 10.5}}, After: 4},
		line("Aluno(a): ______________________________________________"),
		line("Professor(a): ___________________________________________"),
		line("Ano escolar: " + grade + "        Turma: ________"),
		line("Data: ____ / ____ / ________"),
	}
}

// docxQuestion devolve os parágrafos de uma questão, presos uns aos outros
// para a questão não se partir entre páginas ou colunas, e quantas linhas de
// resposta vêm depois (questão aberta).
func docxQuestion(i int, item assessment.AssessmentItem, opts ExportOptions) ([]docx.P, int) {
	prompt := []docx.Run{{Text: fmt.Sprintf("%d.\t", i+1), Bold: true, Color: docxNavy, Size: 10.5}, {Text: item.Prompt, Size: 10.5}}
	if opts.IncludePoints {
		prompt = append(prompt, docx.Run{Text: "  (" + pointsText(item.Points) + ")", Size: 8.5, Color: docxMuted})
	}
	ps := []docx.P{{Runs: prompt, Hanging: 7}}
	lines := 0
	if opts.IncludeSource && len(item.SkillCodes) > 0 {
		ps = append(ps, docx.P{Runs: []docx.Run{{Text: "Habilidade BNCC: " + strings.Join(item.SkillCodes, ", "), Size: 8, Color: docxMuted}}, Indent: 7, Before: 1})
	}
	switch item.Type {
	case question.TypeMCQ:
		for j, choice := range item.Choices {
			ps = append(ps, docx.P{Runs: []docx.Run{{Text: string(rune('A'+j%26)) + ")\t", Size: 10}, {Text: choice, Size: 10}}, Indent: 9, Hanging: 6, Before: 2})
		}
	case question.TypeTrueFalse:
		ps = append(ps, docx.P{Runs: []docx.Run{{Text: "(   ) Verdadeiro        (   ) Falso", Size: 10}}, Indent: 7, Before: 3})
	default:
		lines = 3
	}
	for k := range ps {
		ps[k].KeepNext = k < len(ps)-1 || lines > 0
	}
	if lines == 0 {
		ps[len(ps)-1].After = 12
	}
	return ps, lines
}
