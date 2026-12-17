package assessments

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// renderAssessmentPDF monta a prova em PDF com as mesmas opções do HTML:
// cabeçalho, uma ou duas colunas, pontos, habilidade BNCC e gabarito em
// página própria. Cada questão fica inteira numa coluna quando cabe.
func renderAssessmentPDF(value *assessment.Assessment, opts ExportOptions) ([]byte, error) {
	out, err := buildAssessmentPDF(value, opts).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF da prova", err)
	}
	return out, nil
}

// RenderBookletExamPDF é a prova de um aluno dentro do caderno com QR
// (scans.SheetsWithExam): cabeçalho com escola, aluno e turma já impressos,
// instruções de onde responder e as questões na ordem do aluno.
func RenderBookletExamPDF(value *assessment.Assessment, opts ExportOptions) ([]byte, error) {
	opts.Booklet = true
	return renderAssessmentPDF(value, opts)
}

var (
	pdfMuted = pdfdoc.Ptr(pdfdoc.Hex("#59617d"))
	pdfNavy  = pdfdoc.Ptr(pdfdoc.Navy)
)

func buildAssessmentPDF(value *assessment.Assessment, opts ExportOptions) *pdfdoc.Doc {
	footer := value.Title
	if opts.StudentName != "" {
		footer += " · " + opts.StudentName
	}
	d := pdfdoc.New(pdfdoc.Options{Title: footer})
	order := examOrder(value, opts.Order)

	if opts.IncludeHeader {
		d.Add(pdfHeader(value, opts))
	}

	meta := nonEmpty(value.Subject, value.Grade, questionCount(len(value.Items)))
	if opts.IncludePoints {
		meta = append(meta, pointsText(totalPoints(value)))
	}
	d.Add(pdfdoc.Block{Keep: true, After: 4, Items: []pdfdoc.Item{
		pdfdoc.Para{Text: value.Title, Size: 15, Style: pdfdoc.Bold, Color: pdfNavy},
		pdfdoc.Para{Text: strings.Join(meta, " · "), Size: 9.5, Color: pdfMuted, Before: 1},
		pdfdoc.Rule{Color: pdfdoc.Navy, Thickness: 0.5, Before: 3},
	}})

	if opts.Booklet {
		d.Add(pdfInstructions(value, opts))
	}

	if opts.Layout == LayoutTwoColumn {
		d.Columns(2, 8)
	}
	for pos, idx := range order {
		d.Add(pdfQuestion(pos+1, value.Items[idx], opts))
	}

	if opts.IncludeAnswerKey {
		d.Columns(1, 0)
		d.NewPage()
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
			pdfdoc.Para{Text: "Gabarito", Size: 13, Style: pdfdoc.Bold, Color: pdfNavy},
			pdfdoc.Rule{Color: pdfdoc.Navy, Thickness: 0.6, Before: 1.5, After: 3},
		}})
		for pos, idx := range order {
			d.Add(pdfdoc.Block{Keep: true, After: 1.5, Items: []pdfdoc.Item{
				pdfdoc.Para{Text: formatAnswer(value.Items[idx]), Size: 10.5, Hang: fmt.Sprintf("%d.", pos+1), HangW: 8},
			}})
		}
	}
	return d
}

// examOrder é a ordem em que as questões saem: a do aluno (prova
// embaralhada), quando é uma permutação válida; senão a ordem da prova.
func examOrder(value *assessment.Assessment, order []int) []int {
	n := len(value.Items)
	plain := make([]int, n)
	for i := range plain {
		plain[i] = i
	}
	if len(order) != n {
		return plain
	}
	seen := make([]bool, n)
	for _, i := range order {
		if i < 0 || i >= n || seen[i] {
			return plain
		}
		seen[i] = true
	}
	return order
}

// pdfHeader é o quadro de identificação. No caderno, escola, aluno e turma
// já vêm impressos; na prova sem identificação, ficam as linhas para
// preencher. Sem fundo cinza: imprime limpo em qualquer impressora.
func pdfHeader(value *assessment.Assessment, opts ExportOptions) pdfdoc.Block {
	blank := func(s, fallback string) string {
		if strings.TrimSpace(s) == "" {
			return fallback
		}
		return s
	}
	line := func(s string) pdfdoc.Item { return pdfdoc.Para{Text: s, Size: 9.5, LineSpacing: 1.9} }
	school := blank(opts.SchoolName, "Escola: ________________________________________________")
	items := []pdfdoc.Item{
		pdfdoc.Para{Text: school, Size: 10, Style: pdfdoc.Bold, Color: pdfNavy},
		line("Aluno(a): " + blank(opts.StudentName, "______________________________________") +
			"        Turma: " + blank(opts.ClassName, "__________")),
		line("Professor(a): ________________________        Data: ____/____/________        Nota: ________"),
	}
	return pdfdoc.Block{Keep: true, Pad: 4, After: 5, Border: pdfdoc.Ptr(pdfdoc.Line), Items: items}
}

// pdfInstructions diz ao aluno onde responder: no caderno, as objetivas vão
// na folha de bolhas e as discursivas nos quadros da última página. Sem isso
// o aluno respondia no corpo da prova, que a correção não lê.
func pdfInstructions(value *assessment.Assessment, opts ExportOptions) pdfdoc.Block {
	hasObjective, hasOpen := false, false
	for _, it := range value.Items {
		if it.Type == question.TypeMCQ || it.Type == question.TypeTrueFalse {
			hasObjective = true
		} else {
			hasOpen = true
		}
	}
	var parts []string
	if hasObjective {
		parts = append(parts, "Marque as respostas das questões objetivas na folha de respostas com QR, pintando uma bolha por questão com caneta azul ou preta.")
	}
	if hasOpen {
		parts = append(parts, "Responda as discursivas nos quadros da página Respostas discursivas, no fim do caderno.")
	}
	if len(examOrder(value, opts.Order)) > 1 && isShuffled(opts.Order) {
		parts = append(parts, "A ordem das questões deste caderno é só sua: confira o número de cada questão ao responder.")
	}
	return pdfdoc.Block{Keep: true, Pad: 3, After: 6, Bar: pdfdoc.Ptr(pdfdoc.Violet), Fill: pdfdoc.Ptr(pdfdoc.Soft), Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Como responder", Size: 9.5, Style: pdfdoc.Bold, Color: pdfNavy},
		pdfdoc.Para{Text: strings.Join(parts, " "), Size: 9, Before: 0.5},
	}}
}

func isShuffled(order []int) bool {
	for i, v := range order {
		if v != i {
			return true
		}
	}
	return false
}

func pdfQuestion(number int, item assessment.AssessmentItem, opts ExportOptions) pdfdoc.Block {
	items := []pdfdoc.Item{pdfdoc.Para{
		Text: item.Prompt, Size: 10.5, Hang: fmt.Sprintf("%d.", number), HangW: 7,
		Style: pdfdoc.Regular, HangColor: pdfNavy,
	}}
	var notes []string
	if opts.IncludePoints {
		notes = append(notes, pointsText(item.Points))
	}
	if opts.IncludeSource && len(item.SkillCodes) > 0 {
		notes = append(notes, "Habilidade BNCC: "+strings.Join(item.SkillCodes, ", "))
	}
	if len(notes) > 0 {
		items = append(items, pdfdoc.Para{Text: strings.Join(notes, " · "), Size: 8.5, Color: pdfMuted, Indent: 7, Before: 0.5})
	}
	switch item.Type {
	case question.TypeMCQ:
		for j, choice := range item.Choices {
			items = append(items, pdfdoc.Para{Text: choice, Size: 10, Indent: 7, Hang: "(" + string(rune('A'+j%26)) + ")", HangW: 8, Before: 1.2})
		}
	case question.TypeTrueFalse:
		items = append(items, pdfdoc.Para{Text: "(    ) Verdadeiro          (    ) Falso", Size: 10, Indent: 7, Before: 1.5})
	default:
		if opts.Booklet {
			items = append(items, pdfdoc.Para{
				Text: fmt.Sprintf("Responda no quadro da questão %d, na página Respostas discursivas.", number),
				Size: 9, Color: pdfMuted, Indent: 7, Before: 1.5,
			})
		} else {
			items = append(items, pdfdoc.Lines{Count: 5, Gap: 7})
		}
	}
	return pdfdoc.Block{Items: items, Keep: true, After: 6}
}

// pointsText: "1 ponto", "1,5 pontos" (vírgula decimal, como a escola escreve).
func pointsText(v float64) string {
	s := strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
	if v == 1 {
		return s + " ponto"
	}
	return s + " pontos"
}

func questionCount(n int) string {
	if n == 1 {
		return "1 questão"
	}
	return fmt.Sprintf("%d questões", n)
}

func totalPoints(value *assessment.Assessment) float64 {
	var sum float64
	for _, it := range value.Items {
		sum += it.Points
	}
	return sum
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
