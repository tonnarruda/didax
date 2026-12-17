package assessments

import (
	"context"
	"fmt"
	"html"
	"strings"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/docx"
)

// Formatos de exportação da prova.
const (
	ExportHTML ExportFormat = "html"
	ExportDOCX ExportFormat = "docx"
	ExportPDF  ExportFormat = "pdf"
)

// Layouts disponíveis na modal de exportação.
const (
	LayoutOneColumn Layout = "one_column"
	LayoutTwoColumn Layout = "two_column"
)

// ExportFormat identifica o formato do arquivo exportado.
type ExportFormat string

// Layout identifica o arranjo visual da prova.
type Layout string

// ExportOptions configura a exportação da prova.
type ExportOptions struct {
	Format           ExportFormat
	IncludeHeader    bool
	HeaderVariant    int
	Layout           Layout
	IncludePoints    bool
	IncludeSource    bool
	IncludeAnswerKey bool
	// Caderno do aluno (prova junto da folha de respostas com QR): o
	// cabeçalho sai preenchido, a prova diz onde responder e a discursiva
	// aponta para o quadro da página de respostas. Vazio = prova sem
	// identificação.
	Booklet     bool
	SchoolName  string
	StudentName string
	ClassName   string
	// Order é a ordem das questões deste aluno (prova embaralhada): índices
	// da prova. nil ou inválida = ordem da prova.
	Order []int
}

// Export contém o arquivo gerado.
type Export struct {
	Filename, ContentType string
	Body                  []byte
}

// Export gera a prova em HTML, PDF ou .docx.
func (s *Service) Export(ctx context.Context, actor lessonplan.Actor, id string, opts ExportOptions) (*Export, error) {
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return nil, lessonplan.Forbidden("alunos não podem exportar a prova")
	}
	if opts.Layout == "" {
		opts.Layout = LayoutOneColumn
	}
	if opts.Layout != LayoutOneColumn && opts.Layout != LayoutTwoColumn {
		return nil, lessonplan.Invalid("layout inválido", lessonplan.FieldError{Field: "layout", Reason: "invalid"})
	}
	if opts.Format == ExportPDF {
		body, err := renderAssessmentPDF(value, opts)
		if err != nil {
			return nil, err
		}
		return &Export{Filename: slug(value.Title) + ".pdf", ContentType: "application/pdf", Body: body}, nil
	}
	body := renderAssessmentHTML(value, opts)
	switch opts.Format {
	case ExportHTML, "":
		return &Export{
			Filename:    slug(value.Title) + ".html",
			ContentType: "text/html; charset=utf-8",
			Body:        []byte(body),
		}, nil
	case ExportDOCX:
		body, err := renderAssessmentDOCX(value, opts)
		if err != nil {
			return nil, err
		}
		return &Export{Filename: slug(value.Title) + ".docx", ContentType: docx.ContentType, Body: body}, nil
	default:
		return nil, lessonplan.UnsupportedExportFormat(string(opts.Format))
	}
}

func renderAssessmentHTML(value *assessment.Assessment, opts ExportOptions) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"pt-BR\"><head><meta charset=\"utf-8\">")
	fmt.Fprintf(&b, "<title>%s</title>", html.EscapeString(value.Title))
	b.WriteString("<style>\n")
	b.WriteString(assessmentExportCSS)
	b.WriteString("\n</style></head><body>")
	fmt.Fprintf(&b, `<div class="exam layout-%s">`, layoutClass(opts.Layout))

	if opts.IncludeHeader {
		b.WriteString(renderHeader(value, opts.HeaderVariant))
	}

	fmt.Fprintf(&b, `<header class="exam__title"><h1>%s</h1>`, html.EscapeString(value.Title))
	fmt.Fprintf(&b, `<p class="exam__meta">%s · %s</p></header>`,
		html.EscapeString(value.Subject), html.EscapeString(value.Grade))

	b.WriteString(`<ol class="exam__questions">`)
	for i, item := range value.Items {
		b.WriteString(`<li class="exam__q">`)
		fmt.Fprintf(&b, `<div class="exam__prompt"><span class="exam__n">%d.</span> %s`,
			i+1, html.EscapeString(item.Prompt))
		if opts.IncludePoints {
			fmt.Fprintf(&b, ` <span class="exam__points">(%s)</span>`, html.EscapeString(pointsText(item.Points)))
		}
		b.WriteString(`</div>`)
		if opts.IncludeSource && len(item.SkillCodes) > 0 {
			fmt.Fprintf(&b, `<p class="exam__source">Habilidade BNCC: %s</p>`,
				html.EscapeString(strings.Join(item.SkillCodes, ", ")))
		}
		switch item.Type {
		case question.TypeMCQ:
			b.WriteString(`<ol class="exam__choices" type="A">`)
			for _, choice := range item.Choices {
				fmt.Fprintf(&b, `<li>%s</li>`, html.EscapeString(choice))
			}
			b.WriteString(`</ol>`)
		case question.TypeTrueFalse:
			b.WriteString(`<p class="exam__tf">( ) Verdadeiro &nbsp;&nbsp; ( ) Falso</p>`)
		default:
			b.WriteString(`<div class="exam__lines"><div></div><div></div><div></div></div>`)
		}
		b.WriteString(`</li>`)
	}
	b.WriteString(`</ol>`)

	if opts.IncludeAnswerKey {
		b.WriteString(`<section class="exam__key"><h2>Gabarito</h2><ol>`)
		for i, item := range value.Items {
			fmt.Fprintf(&b, `<li><strong>%d.</strong> %s</li>`,
				i+1, html.EscapeString(formatAnswer(item)))
		}
		b.WriteString(`</ol></section>`)
	}

	b.WriteString(`</div></body></html>`)
	return b.String()
}

func renderHeader(value *assessment.Assessment, variant int) string {
	school := "Escola"
	if variant%3 == 1 {
		school = "Unidade escolar"
	} else if variant%3 == 2 {
		school = "Instituição de ensino"
	}
	return fmt.Sprintf(`<section class="exam__header">
  <div class="exam__header-fields">
    <p class="exam__school">%s</p>
    <p>Aluno(a): ________________________________</p>
    <p>Professor(a): ______________________________</p>
    <p>Ano escolar: %s &nbsp;&nbsp; Turma: ________</p>
    <p>Data: ____ / ____ / ________</p>
  </div>
  <div class="exam__header-art" aria-hidden="true">📚</div>
</section>`, html.EscapeString(school), html.EscapeString(value.Grade))
}

func formatAnswer(item assessment.AssessmentItem) string {
	switch item.Type {
	case question.TypeTrueFalse:
		if item.Answer == "true" {
			return "Verdadeiro"
		}
		if item.Answer == "false" {
			return "Falso"
		}
	}
	return item.Answer
}

func layoutClass(layout Layout) string {
	if layout == LayoutTwoColumn {
		return "two-column"
	}
	return "one-column"
}

func slug(title string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		// O nome vai no Content-Disposition: só ASCII, senão o navegador lê
		// os bytes como Latin-1 e o acento chega estragado ("fraÃ§Ãµes").
		if base, ok := unaccent[r]; ok {
			r = base
		}
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "prova"
	}
	return out
}

var unaccent = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'é': 'e', 'ê': 'e', 'è': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ò': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c', 'ñ': 'n',
}

const assessmentExportCSS = `
@import url("https://fonts.googleapis.com/css2?family=Manrope:wght@400;500;600;700&display=swap");
@page { margin: 18mm; }
body { font-family: "Manrope", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; color: #111; margin: 0; }
.exam { max-width: 900px; margin: 0 auto; }
.exam__header {
  display: flex; justify-content: space-between; gap: 16px;
  border: 1px solid #cbd5e1; border-radius: 8px; padding: 14px 16px; margin-bottom: 18px;
  background: #f8fafc;
}
.exam__header-fields { flex: 1; font-size: 13px; line-height: 1.7; }
.exam__school { font-weight: 700; margin: 0 0 6px; }
.exam__header-art { font-size: 42px; align-self: center; }
.exam__title h1 { margin: 0 0 4px; font-size: 22px; }
.exam__meta { margin: 0 0 18px; color: #475569; font-size: 13px; }
.exam__questions { padding-left: 0; list-style: none; counter-reset: none; }
.exam__q { margin: 0 0 18px; page-break-inside: avoid; }
.exam__prompt { font-size: 14px; line-height: 1.45; }
.exam__n { font-weight: 700; margin-right: 4px; }
.exam__points { color: #64748b; font-size: 12px; }
.exam__source { margin: 4px 0 0; font-size: 11px; color: #64748b; }
.exam__choices { margin: 8px 0 0 1.2em; }
.exam__choices li { margin: 3px 0; }
.exam__tf { margin: 8px 0 0; font-size: 13px; }
.exam__lines div { border-bottom: 1px solid #94a3b8; height: 22px; margin-top: 6px; }
.exam__key { margin-top: 28px; border-top: 2px solid #0f172a; padding-top: 12px; page-break-before: always; }
.exam__key h2 { margin: 0 0 8px; font-size: 16px; }
.layout-two-column .exam__questions {
  column-count: 2; column-gap: 28px;
}
@media print {
  .exam__header { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
}
`

// FileSlug é o nome de arquivo em ASCII de um título ("Frações 6º" →
// "fracoes-6"), o mesmo das exportações da prova. Usado também pelo PDF do
// quiz ao vivo (SPEC-020 QZ-09).
func FileSlug(title string) string { return slug(title) }
