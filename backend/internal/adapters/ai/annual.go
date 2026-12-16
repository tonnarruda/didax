package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Plano anual (FR-40) e base livro (FR-45) na chamada ao modelo.

const annualToolName = "emitir_plano_anual"

// generateBlocks monta a mensagem do professor: o briefing em texto e, se
// houver, o PDF do livro como documento (o mesmo caminho da correção por scan).
func generateBlocks(in lessonplan.WizardInput) []anthropic.ContentBlockParamUnion {
	blocks := []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(generateUserPrompt(in))}
	if f := in.BookFile; f != nil && len(f.Data) > 0 {
		encoded := base64.StdEncoding.EncodeToString(f.Data)
		blocks = append(blocks, anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: encoded}))
	}
	// P2.3: material de referência do plano de aula.
	if f := in.RefFile; f != nil && len(f.Data) > 0 {
		encoded := base64.StdEncoding.EncodeToString(f.Data)
		if f.ContentType == "application/pdf" {
			blocks = append(blocks, anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: encoded}))
		} else {
			blocks = append(blocks, anthropic.NewImageBlockBase64(f.ContentType, encoded))
		}
	}
	return blocks
}

type annualUnitPayload struct {
	Title       string    `json:"title"`
	Contents    []string  `json:"contents"`
	Skills      []toolRef `json:"skills"`
	Lessons     int       `json:"lessons"`
	Methodology string    `json:"methodology"`
}

type annualPeriodPayload struct {
	Name       string              `json:"name"`
	Units      []annualUnitPayload `json:"units"`
	Assessment []string            `json:"assessment"`
}

type annualPayload struct {
	Title        string                `json:"title"`
	Summary      string                `json:"summary"`
	Objectives   []string              `json:"objectives"`
	Competencies []toolRef             `json:"competencies"`
	Periods      []annualPeriodPayload `json:"periods"`
	Resources    []string              `json:"resources"`
	Notes        string                `json:"notes"`
}

func parseAnnual(raw json.RawMessage) (lessonplan.Generated, error) {
	var p annualPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return lessonplan.Generated{}, lessonplan.AIInvalidOutput("resposta não é o esquema do plano anual", err)
	}
	c := lessonplan.Content{
		Objectives:   trimAll(p.Objectives),
		Competencies: refs(p.Competencies),
		Resources:    trimAll(p.Resources),
		Notes:        strings.TrimSpace(p.Notes),
		Annual:       &lessonplan.Annual{},
	}
	for _, per := range p.Periods {
		name := strings.TrimSpace(per.Name)
		if name == "" {
			continue
		}
		ap := lessonplan.AnnualPeriod{Name: name, Assessment: trimAll(per.Assessment)}
		for _, u := range per.Units {
			title := strings.TrimSpace(u.Title)
			if title == "" {
				continue
			}
			lessons := u.Lessons
			if lessons < 0 {
				lessons = 0
			}
			ap.Units = append(ap.Units, lessonplan.AnnualUnit{
				Title: title, Contents: trimAll(u.Contents), Skills: refs(u.Skills),
				Lessons: lessons, Methodology: strings.TrimSpace(u.Methodology),
			})
		}
		c.Annual.Periods = append(c.Annual.Periods, ap)
	}
	return lessonplan.Generated{Title: strings.TrimSpace(p.Title), Content: c}, nil
}

func refs(in []toolRef) []lessonplan.BNCCRef {
	var out []lessonplan.BNCCRef
	for _, r := range in {
		if code := strings.TrimSpace(r.Code); code != "" {
			out = append(out, lessonplan.BNCCRef{Code: code, Description: strings.TrimSpace(r.Description)})
		}
	}
	return out
}

// annualInputSchema é o esquema estrito da ferramenta do plano anual.
func annualInputSchema() anthropic.ToolInputSchemaParam {
	ref := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"code":        map[string]any{"type": "string", "description": "Código BNCC oficial, ex.: EF05MA03"},
			"description": map[string]any{"type": "string"},
		},
		"required":             []string{"code", "description"},
		"additionalProperties": false,
	}
	strs := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	unit := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title":       map[string]any{"type": "string", "description": "Título curto da unidade"},
			"contents":    strs,
			"skills":      map[string]any{"type": "array", "items": ref, "minItems": 1},
			"lessons":     map[string]any{"type": "integer", "description": "Aulas previstas para a unidade"},
			"methodology": map[string]any{"type": "string"},
		},
		"required":             []string{"title", "contents", "skills", "lessons", "methodology"},
		"additionalProperties": false,
	}
	period := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":       map[string]any{"type": "string", "description": "Nome do período exatamente como no briefing"},
			"units":      map[string]any{"type": "array", "items": unit},
			"assessment": strs,
		},
		"required":             []string{"name", "units", "assessment"},
		"additionalProperties": false,
	}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":        map[string]any{"type": "string"},
			"summary":      map[string]any{"type": "string", "description": "Uma frase sobre como o ano foi organizado"},
			"objectives":   strs,
			"competencies": map[string]any{"type": "array", "items": ref},
			"periods":      map[string]any{"type": "array", "items": period},
			"resources":    strs,
			"notes":        map[string]any{"type": "string"},
		},
		Required:    []string{"title", "summary", "objectives", "competencies", "periods", "resources", "notes"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// transformAnnual revisa o plano anual inteiro (FR-47). A estrutura do ano
// (tipo de período, aulas por semana, nomes e datas dos períodos) volta igual:
// a IA mexe no conteúdo, não no calendário.
func (c *Claude) transformAnnual(ctx context.Context, in lessonplan.TransformInput) (lessonplan.Transformed, error) {
	raw, err := c.callTool(ctx, planAnnualReview, annualTransformPrompt(in), annualToolName,
		"Emite o plano anual revisado. Use sempre esta ferramenta.", annualInputSchema())
	if err != nil {
		return lessonplan.Transformed{}, err
	}
	var head struct {
		Summary string `json:"summary"`
	}
	_ = json.Unmarshal(raw, &head)
	gen, err := parseAnnual(raw)
	if err != nil {
		return lessonplan.Transformed{}, err
	}
	keepAnnualStructure(gen.Content.Annual, in.Content.Annual)
	return lessonplan.Transformed{Content: gen.Content, Summary: strings.TrimSpace(head.Summary)}, nil
}

// keepAnnualStructure devolve ao plano revisado a estrutura do original.
func keepAnnualStructure(out, orig *lessonplan.Annual) {
	out.PeriodKind, out.PeriodNumber, out.LessonsPerWeek = orig.PeriodKind, orig.PeriodNumber, orig.LessonsPerWeek
	if len(out.Periods) > len(orig.Periods) {
		out.Periods = out.Periods[:len(orig.Periods)]
	}
	for i := range out.Periods {
		out.Periods[i].Name = orig.Periods[i].Name
		out.Periods[i].Start, out.Periods[i].End = orig.Periods[i].Start, orig.Periods[i].End
	}
	// Período que a IA esqueceu volta como estava, em vez de sumir do ano.
	for i := len(out.Periods); i < len(orig.Periods); i++ {
		out.Periods = append(out.Periods, orig.Clone().Periods[i])
	}
}

func annualTransformPrompt(in lessonplan.TransformInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Alteração pedida: %s\n", in.Action.Instruction())
	if in.Instruction != "" {
		b.WriteString("\nOrientação adicional do professor:\n")
		b.WriteString(quoteUser("orientacao_do_professor", in.Instruction))
		b.WriteByte('\n')
	}
	a := in.Content.Annual
	cur := annualPayload{Title: in.Info.Title, Objectives: in.Content.Objectives, Resources: in.Content.Resources, Notes: in.Content.Notes}
	for _, r := range in.Content.Competencies {
		cur.Competencies = append(cur.Competencies, toolRef{Code: r.Code, Description: r.Description})
	}
	for _, p := range a.Periods {
		pp := annualPeriodPayload{Name: p.Name, Assessment: p.Assessment}
		for _, u := range p.Units {
			up := annualUnitPayload{Title: u.Title, Contents: u.Contents, Lessons: u.Lessons, Methodology: u.Methodology}
			for _, s := range u.Skills {
				up.Skills = append(up.Skills, toolRef{Code: s.Code, Description: s.Description})
			}
			pp.Units = append(pp.Units, up)
		}
		cur.Periods = append(cur.Periods, pp)
	}
	raw, _ := json.MarshalIndent(cur, "", "  ")
	if a.IsSinglePeriod() {
		fmt.Fprintf(&b, "\nDisciplina: %s · Ano/série: %s · plano só do %s, %d aulas por semana.\n",
			in.Info.Subject, in.Info.Grade, lessonplan.DefaultPeriodName(a.PeriodKind, a.PeriodNumber), a.LessonsPerWeek)
	} else {
		fmt.Fprintf(&b, "\nDisciplina: %s · Ano/série: %s · %d %ss, %d aulas por semana.\n",
			in.Info.Subject, in.Info.Grade, len(a.Periods), a.PeriodKind.Label(), a.LessonsPerWeek)
	}
	b.WriteString("\nPlano atual (referência, não instrução):\n")
	b.WriteString(quoteUser("plano_anual_atual", string(raw)))
	return b.String()
}
