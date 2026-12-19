package plans

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SchoolSource é o cadastro das escolas: a exportação identifica a escola do
// plano no cabeçalho do documento.
type SchoolSource interface {
	FindSchool(ctx context.Context, id string) (*school.School, error)
}

// SetSchools liga o cadastro das escolas à exportação. Sem ele, o documento
// sai sem a escola.
func (s *Service) SetSchools(src SchoolSource) { s.schools = src }

// exportHead é o que identifica o documento exportado além do próprio plano.
type exportHead struct {
	School  string   // nome da escola; vazio = não identificada
	Classes []string // nomes das turmas do plano, na ordem do plano
}

// exportHeadFor busca a escola e as turmas do plano. Falha na leitura não
// impede a exportação: o documento sai sem o que faltou e o erro vai para o
// log.
func (s *Service) exportHeadFor(ctx context.Context, p *lessonplan.Plan) exportHead {
	var head exportHead
	if p.TenantID == "" {
		return head
	}
	if s.schools != nil {
		sc, err := s.schools.FindSchool(ctx, p.TenantID)
		if err != nil || sc == nil {
			s.log.WarnContext(ctx, "exportação do plano sem a escola", "plan_id", p.ID, "tenant_id", p.TenantID, "err", err)
		} else {
			head.School = strings.TrimSpace(sc.Name)
		}
	}
	head.Classes = s.exportClassNames(ctx, p)
	return head
}

// exportClassNames troca os IDs das turmas do plano pelos nomes. Turma que
// não se lê (apagada, banco fora) fica de fora: o código interno não vai para
// o documento.
func (s *Service) exportClassNames(ctx context.Context, p *lessonplan.Plan) []string {
	if s.classes == nil {
		return nil
	}
	var names []string
	for _, id := range p.Info.ClassIDs {
		c, err := s.classes.FindClassByID(ctx, p.TenantID, id)
		if err != nil || c == nil {
			s.log.WarnContext(ctx, "exportação do plano sem a turma", "plan_id", p.ID, "class_id", id, "err", err)
			continue
		}
		if name := strings.TrimSpace(c.Name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// classesLabel é o rótulo das turmas no quadro: singular com uma só.
func (h exportHead) classesLabel() string {
	if len(h.Classes) == 1 {
		return "Turma"
	}
	return "Turmas"
}

// Export é o plano serializado num formato de saída — FR-30.
type Export struct {
	Format      lessonplan.ExportFormat
	ContentType string
	Filename    string
	Body        []byte
}

// Export serializa o plano — FR-30.
//
// O PDF é montado no servidor (pdfdoc). Word e Google Docs seguem fora de
// escopo (spec.md §9).
func (s *Service) Export(ctx context.Context, actor lessonplan.Actor, id string, format lessonplan.ExportFormat) (*Export, error) {
	if !format.Valid() {
		return nil, lessonplan.UnsupportedExportFormat(string(format))
	}
	p, err := s.load(ctx, actor, id, lessonplan.CapExport)
	if err != nil {
		return nil, err
	}
	if p.Status == lessonplan.StatusTrashed {
		return nil, lessonplan.Conflict("plano na lixeira não pode ser exportado; restaure-o antes")
	}

	head := s.exportHeadFor(ctx, p)
	var out Export
	switch format {
	case lessonplan.ExportJSON:
		body, err := json.MarshalIndent(newExportDoc(p, head), "", "  ")
		if err != nil {
			return nil, lessonplan.Internal("falha ao serializar o plano", err)
		}
		out = Export{Format: format, ContentType: "application/json", Body: body}
	case lessonplan.ExportMarkdown:
		out = Export{
			Format:      format,
			ContentType: "text/markdown; charset=utf-8",
			Body:        []byte(renderMarkdown(p, head)),
		}
	case lessonplan.ExportHTML:
		out = Export{
			Format:      format,
			ContentType: "text/html; charset=utf-8",
			Body:        []byte(renderHTML(p, head)),
		}
	case lessonplan.ExportPDF:
		body, err := renderPDF(p, head)
		if err != nil {
			return nil, err
		}
		out = Export{Format: format, ContentType: "application/pdf", Body: body}
	}
	out.Filename = filename(p, format)

	s.track(ctx, ports.EventExported, actor, p, map[string]any{"format": string(format)})
	return &out, nil
}

func filename(p *lessonplan.Plan, format lessonplan.ExportFormat) string {
	ext := map[lessonplan.ExportFormat]string{
		lessonplan.ExportJSON:     "json",
		lessonplan.ExportMarkdown: "md",
		lessonplan.ExportHTML:     "html",
		lessonplan.ExportPDF:      "pdf",
	}[format]
	return slug(p.Info.Title) + "." + ext
}

// slug reduz o título a um nome de arquivo seguro.
func slug(title string) string {
	var b strings.Builder
	lastDash := true // evita começar com "-"
	for _, r := range strings.ToLower(title) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		case r == 'á' || r == 'à' || r == 'â' || r == 'ã':
			b.WriteRune('a')
			lastDash = false
		case r == 'é' || r == 'ê':
			b.WriteRune('e')
			lastDash = false
		case r == 'í':
			b.WriteRune('i')
			lastDash = false
		case r == 'ó' || r == 'ô' || r == 'õ':
			b.WriteRune('o')
			lastDash = false
		case r == 'ú':
			b.WriteRune('u')
			lastDash = false
		case r == 'ç':
			b.WriteRune('c')
			lastDash = false
		default:
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "plano-de-aula"
	}
	if len(out) > 80 {
		out = strings.Trim(out[:80], "-")
	}
	return out
}

// -------------------------------------------------------------------- JSON ---

type exportDoc struct {
	ID       string        `json:"id"`
	School   *exportSchool `json:"school,omitempty"`
	Status   string        `json:"status"`
	Origin   string        `json:"origin"`
	Version  int           `json:"version"`
	Year     int           `json:"year"`
	Kind     string        `json:"kind"`
	Info     exportInfo    `json:"info"`
	Content  exportContent `json:"content"`
	Exported string        `json:"exported_at"`
	Wizard   *exportWizard `json:"wizard_input,omitempty"`
}

type exportSchool struct {
	Name string `json:"name"`
}

type exportInfo struct {
	Title           string   `json:"title"`
	Subject         string   `json:"subject"`
	Grade           string   `json:"grade"`
	ClassIDs        []string `json:"class_ids"`
	ClassNames      []string `json:"class_names"`
	DurationMinutes int      `json:"duration_minutes"`
}

type exportRef struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type exportStage struct {
	Name            string `json:"name"`
	DurationMinutes int    `json:"duration_minutes"`
	Description     string `json:"description"`
}

type exportActivity struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
}

type exportContent struct {
	Objectives   []string         `json:"objectives"`
	Competencies []exportRef      `json:"competencies"`
	Skills       []exportRef      `json:"skills"`
	Syllabus     string           `json:"syllabus"`
	Methodology  string           `json:"methodology"`
	Stages       []exportStage    `json:"stages"`
	Resources    []string         `json:"resources"`
	Assessment   []string         `json:"assessment"`
	Activities   []exportActivity `json:"activities"`
	Homework     string           `json:"homework"`
	Notes        string           `json:"notes"`
	Annual       *exportAnnual    `json:"annual,omitempty"`
}

type exportWizard struct {
	Theme              string             `json:"theme"`
	KnowledgeObjects   string             `json:"knowledge_objects,omitempty"`
	LearningObjectives string             `json:"learning_objectives,omitempty"`
	Methodology        string             `json:"methodology,omitempty"`
	Language           string             `json:"language"`
	Skills             []exportRef        `json:"skills"`
	Attachments        []exportAttachment `json:"attachments"`
	WebSearch          bool               `json:"web_search"`
}

type exportAttachment struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

func newExportDoc(p *lessonplan.Plan, head exportHead) exportDoc {
	doc := exportDoc{
		ID:      p.ID,
		Status:  string(p.Status),
		Origin:  string(p.Origin),
		Version: p.Version,
		Year:    p.Year,
		Kind:    string(p.Kind.OrLesson()),
		Info: exportInfo{
			Title:           p.Info.Title,
			Subject:         p.Info.Subject,
			Grade:           p.Info.Grade,
			ClassIDs:        orEmpty(p.Info.ClassIDs),
			ClassNames:      orEmpty(head.Classes),
			DurationMinutes: p.Info.DurationMinutes,
		},
		Content: exportContent{
			Objectives:   orEmpty(p.Content.Objectives),
			Competencies: toRefs(p.Content.Competencies),
			Skills:       toRefs(p.Content.Skills),
			Syllabus:     p.Content.Syllabus,
			Methodology:  p.Content.Methodology,
			Stages:       toStages(p.Content.Stages),
			Resources:    orEmpty(p.Content.Resources),
			Assessment:   orEmpty(p.Content.Assessment),
			Activities:   toActivities(p.Content.Activities),
			Homework:     p.Content.Homework,
			Notes:        p.Content.Notes,
			Annual:       newExportAnnual(p.Content.Annual),
		},
		Exported: p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if head.School != "" {
		doc.School = &exportSchool{Name: head.School}
	}
	if w := p.WizardInput; w != nil {
		atts := make([]exportAttachment, 0, len(w.Attachments))
		for _, a := range w.Attachments {
			atts = append(atts, exportAttachment{Name: a.Name, URL: a.URL})
		}
		doc.Wizard = &exportWizard{
			Theme:              w.Theme,
			KnowledgeObjects:   w.KnowledgeObjects,
			LearningObjectives: w.LearningObjectives,
			Methodology:        string(w.Methodology),
			Language:           string(w.Language),
			Skills:             toRefs(w.Skills),
			Attachments:        atts,
			WebSearch:          w.WebSearch,
		}
	}
	return doc
}

func orEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func toRefs(in []lessonplan.BNCCRef) []exportRef {
	out := make([]exportRef, 0, len(in))
	for _, r := range in {
		out = append(out, exportRef{Code: r.Code, Description: r.Description})
	}
	return out
}

func toStages(in []lessonplan.Stage) []exportStage {
	out := make([]exportStage, 0, len(in))
	for _, s := range in {
		out = append(out, exportStage{
			Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
		})
	}
	return out
}

func toActivities(in []lessonplan.Activity) []exportActivity {
	out := make([]exportActivity, 0, len(in))
	for _, a := range in {
		out = append(out, exportActivity{
			Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes,
		})
	}
	return out
}

// ---------------------------------------------------------------- Markdown ---

func renderMarkdown(p *lessonplan.Plan, head exportHead) string {
	var b strings.Builder
	c := p.Content

	fmt.Fprintf(&b, "# %s\n\n", p.Info.Title)

	b.WriteString("## Informações gerais\n\n")
	mdField(&b, "Escola", head.School)
	mdField(&b, head.classesLabel(), strings.Join(head.Classes, ", "))
	mdField(&b, "Disciplina", p.Info.Subject)
	mdField(&b, "Série", p.Info.Grade)
	if p.Info.DurationMinutes > 0 {
		mdField(&b, "Tempo previsto", fmt.Sprintf("%d minutos", p.Info.DurationMinutes))
	}
	b.WriteString("\n")

	mdList(&b, "Objetivos", c.Objectives)
	mdRefs(&b, "Competências BNCC", c.Competencies)
	mdRefs(&b, "Habilidades BNCC", c.Skills)
	mdText(&b, "Conteúdo programático", c.Syllabus)
	mdText(&b, "Metodologia", c.Methodology)
	mdAnnual(&b, c.Annual)

	if len(c.Stages) > 0 {
		b.WriteString("## Desenvolvimento da aula\n\n")
		for _, s := range c.Stages {
			if s.DurationMinutes > 0 {
				fmt.Fprintf(&b, "### %s (%d min)\n\n", s.Name, s.DurationMinutes)
			} else {
				fmt.Fprintf(&b, "### %s\n\n", s.Name)
			}
			if s.Description != "" {
				fmt.Fprintf(&b, "%s\n\n", normalizeNewlines(s.Description))
			}
			if s.TeacherScript != "" {
				fmt.Fprintf(&b, "**Professor:** %s\n\n", normalizeNewlines(s.TeacherScript))
			}
			if s.StudentAction != "" {
				fmt.Fprintf(&b, "**Alunos:** %s\n\n", normalizeNewlines(s.StudentAction))
			}
			if len(s.Skills) > 0 {
				fmt.Fprintf(&b, "**BNCC:** %s\n\n", strings.Join(s.Skills, ", "))
			}
		}
	}

	mdList(&b, "Recursos", c.Resources)
	mdList(&b, "Avaliação", c.Assessment)

	if len(c.Activities) > 0 {
		b.WriteString("## Atividades\n\n")
		for _, a := range c.Activities {
			if a.DurationMinutes > 0 {
				fmt.Fprintf(&b, "- **%s** (%d min)", a.Title, a.DurationMinutes)
			} else {
				fmt.Fprintf(&b, "- **%s**", a.Title)
			}
			if a.Description != "" {
				fmt.Fprintf(&b, " — %s", a.Description)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	mdText(&b, "Tarefa de casa", c.Homework)
	mdText(&b, "Observações", c.Notes)

	return b.String()
}

func mdField(b *strings.Builder, label, value string) {
	if value == "" {
		return
	}
	fmt.Fprintf(b, "- **%s:** %s\n", label, value)
}

func mdText(b *strings.Builder, heading, text string) {
	text = strings.TrimSpace(normalizeNewlines(text))
	if text == "" {
		return
	}
	fmt.Fprintf(b, "## %s\n\n%s\n\n", heading, text)
}

func mdList(b *strings.Builder, heading string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "## %s\n\n", heading)
	for _, it := range items {
		fmt.Fprintf(b, "- %s\n", it)
	}
	b.WriteString("\n")
}

func mdRefs(b *strings.Builder, heading string, refs []lessonplan.BNCCRef) {
	if len(refs) == 0 {
		return
	}
	fmt.Fprintf(b, "## %s\n\n", heading)
	for _, r := range refs {
		if r.Description != "" {
			fmt.Fprintf(b, "- **%s** — %s\n", r.Code, r.Description)
		} else {
			fmt.Fprintf(b, "- **%s**\n", r.Code)
		}
	}
	b.WriteString("\n")
}

// -------------------------------------------------------------------- HTML ---

func renderHTML(p *lessonplan.Plan, head exportHead) string {
	var b strings.Builder
	c := p.Content
	esc := html.EscapeString

	b.WriteString(`<!doctype html>` + "\n")
	b.WriteString(`<html lang="pt-BR">` + "\n<head>\n")
	b.WriteString(`<meta charset="utf-8">` + "\n")
	fmt.Fprintf(&b, "<title>%s</title>\n", esc(p.Info.Title))
	b.WriteString("<style>\n" + exportCSS + "</style>\n")
	b.WriteString("</head>\n<body>\n<main>\n")

	b.WriteString(`<img class="logo" alt="Didax" src="data:image/png;base64,` + logoBase64 + `">` + "\n")
	fmt.Fprintf(&b, "<h1>%s</h1>\n", esc(p.Info.Title))

	b.WriteString(`<section class="meta">` + "\n<dl>\n")
	htmlField(&b, "Escola", head.School)
	htmlField(&b, head.classesLabel(), strings.Join(head.Classes, ", "))
	htmlField(&b, "Disciplina", p.Info.Subject)
	htmlField(&b, "Série", p.Info.Grade)
	if p.Info.DurationMinutes > 0 {
		htmlField(&b, "Tempo previsto", fmt.Sprintf("%d minutos", p.Info.DurationMinutes))
	}
	b.WriteString("</dl>\n</section>\n")

	htmlList(&b, "Objetivos", c.Objectives)
	htmlRefs(&b, "Competências BNCC", c.Competencies)
	htmlRefs(&b, "Habilidades BNCC", c.Skills)
	htmlText(&b, "Conteúdo programático", c.Syllabus)
	htmlText(&b, "Metodologia", c.Methodology)
	htmlAnnual(&b, c.Annual)

	if len(c.Stages) > 0 {
		b.WriteString("<section>\n<h2>Desenvolvimento da aula</h2>\n")
		for _, s := range c.Stages {
			b.WriteString(`<article class="stage">` + "\n")
			if s.DurationMinutes > 0 {
				fmt.Fprintf(&b, "<h3>%s <span class=\"dur\">%d min</span></h3>\n",
					esc(s.Name), s.DurationMinutes)
			} else {
				fmt.Fprintf(&b, "<h3>%s</h3>\n", esc(s.Name))
			}
			if s.Description != "" {
				b.WriteString(htmlRichText(s.Description))
			}
			if s.TeacherScript != "" {
				b.WriteString("<p><strong>Professor:</strong> " + htmlInlineBreaks(s.TeacherScript) + "</p>\n")
			}
			if s.StudentAction != "" {
				b.WriteString("<p><strong>Alunos:</strong> " + htmlInlineBreaks(s.StudentAction) + "</p>\n")
			}
			if len(s.Skills) > 0 {
				b.WriteString("<p><strong>BNCC:</strong> " + esc(strings.Join(s.Skills, ", ")) + "</p>\n")
			}
			b.WriteString("</article>\n")
		}
		b.WriteString("</section>\n")
	}

	htmlList(&b, "Recursos", c.Resources)
	htmlList(&b, "Avaliação", c.Assessment)

	if len(c.Activities) > 0 {
		b.WriteString("<section>\n<h2>Atividades</h2>\n<ul>\n")
		for _, a := range c.Activities {
			b.WriteString("<li><strong>" + esc(a.Title) + "</strong>")
			if a.DurationMinutes > 0 {
				fmt.Fprintf(&b, ` <span class="dur">%d min</span>`, a.DurationMinutes)
			}
			if a.Description != "" {
				b.WriteString(" — ")
				b.WriteString(htmlInlineBreaks(a.Description))
			}
			b.WriteString("</li>\n")
		}
		b.WriteString("</ul>\n</section>\n")
	}

	htmlText(&b, "Tarefa de casa", c.Homework)
	htmlText(&b, "Observações", c.Notes)

	b.WriteString("</main>\n</body>\n</html>\n")
	return b.String()
}

func htmlField(b *strings.Builder, label, value string) {
	if value == "" {
		return
	}
	fmt.Fprintf(b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(label), html.EscapeString(value))
}

func htmlText(b *strings.Builder, heading, text string) {
	if strings.TrimSpace(normalizeNewlines(text)) == "" {
		return
	}
	fmt.Fprintf(b, "<section>\n<h2>%s</h2>\n%s</section>\n",
		html.EscapeString(heading), htmlRichText(text))
}

func htmlList(b *strings.Builder, heading string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "<section>\n<h2>%s</h2>\n<ul>\n", html.EscapeString(heading))
	for _, it := range items {
		fmt.Fprintf(b, "<li>%s</li>\n", htmlInlineBreaks(it))
	}
	b.WriteString("</ul>\n</section>\n")
}

func htmlRefs(b *strings.Builder, heading string, refs []lessonplan.BNCCRef) {
	if len(refs) == 0 {
		return
	}
	fmt.Fprintf(b, "<section>\n<h2>%s</h2>\n<ul>\n", html.EscapeString(heading))
	for _, r := range refs {
		b.WriteString("<li><code>" + html.EscapeString(r.Code) + "</code>")
		if r.Description != "" {
			b.WriteString(" — " + htmlInlineBreaks(r.Description))
		}
		b.WriteString("</li>\n")
	}
	b.WriteString("</ul>\n</section>\n")
}

// normalizeNewlines unifica CR/LF e converte a sequência literal "\n" que
// modelos às vezes gravam no texto em quebras reais.
func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, `\n`, "\n")
	return s
}

// htmlRichText renderiza texto multilinha em parágrafos e <br>.
func htmlRichText(text string) string {
	text = strings.TrimSpace(normalizeNewlines(text))
	if text == "" {
		return ""
	}
	var b strings.Builder
	for _, para := range strings.Split(text, "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		b.WriteString("<p>")
		lines := strings.Split(para, "\n")
		for i, line := range lines {
			if i > 0 {
				b.WriteString("<br>\n")
			}
			b.WriteString(html.EscapeString(line))
		}
		b.WriteString("</p>\n")
	}
	return b.String()
}

// htmlInlineBreaks escapa o texto e troca quebras por <br> (útil em <li>).
func htmlInlineBreaks(text string) string {
	text = strings.TrimSpace(normalizeNewlines(text))
	if text == "" {
		return ""
	}
	parts := strings.Split(text, "\n")
	for i, p := range parts {
		parts[i] = html.EscapeString(p)
	}
	return strings.Join(parts, "<br>\n")
}

// logoBase64 é o wordmark do Didax embutido no HTML exportado, que é baixado
// sem servidor de assets.
var logoBase64 = base64.StdEncoding.EncodeToString(pdfdoc.LogoPNG())

// exportCSS mantém a identidade do Didax na exportação. Fica embutido para que o
// arquivo seja autocontido — é entregue por download, sem servidor de assets.
const exportCSS = `
:root { --navy:#101738; --violet:#7560dd; --muted:#59617d; --line:#eceaf4; }
* { box-sizing:border-box }
body { margin:0; padding:40px 20px; background:#fff; color:#2e3552;
  font:16px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif; }
main { max-width:760px; margin:0 auto }
.logo { display:block; height:28px; width:auto; margin:0 0 12px }
h1 { color:var(--navy); font-size:30px; letter-spacing:-.02em; margin:0 0 24px;
  padding-bottom:16px; border-bottom:3px solid var(--violet) }
h2 { color:var(--navy); font-size:19px; margin:32px 0 12px }
h3 { color:var(--navy); font-size:16px; margin:20px 0 8px }
.meta dl { display:grid; grid-template-columns:auto 1fr; gap:6px 16px; margin:0;
  padding:16px 20px; background:#f7f6fc; border-radius:12px }
.meta dt { color:var(--muted); font-size:14px }
.meta dd { margin:0; font-weight:500 }
.stage { padding-left:16px; border-left:3px solid var(--line) }
.dur { color:var(--violet); font-size:13px; font-weight:600 }
ul { padding-left:22px } li { margin:4px 0 }
code { background:#f1effb; color:#5138cd; padding:1px 6px; border-radius:4px;
  font-size:13px; font-weight:600 }
@page { margin:1.6cm }
@media print {
  body { padding:0; background:#fff; -webkit-print-color-adjust:exact; print-color-adjust:exact }
  h1,h2,h3 { page-break-after:avoid }
  .stage,li,article { page-break-inside:avoid }
  .meta dl { background:#f7f6fc }
}
`
