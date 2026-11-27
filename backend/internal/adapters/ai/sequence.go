package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const sequenceToolName = "emitir_sequencia_de_aulas"

// Sequence monta a sequência de aulas de uma unidade do plano anual (P1.2).
func (c *Claude) Sequence(ctx context.Context, in lessonplan.SequenceInput) (lessonplan.SequenceOutline, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	raw, err := c.callTool(ctx, planSequenceTask, sequenceUserPrompt(in), sequenceToolName,
		"Emite a sequência de aulas da unidade. Use sempre esta ferramenta.", sequenceInputSchema())
	if err != nil {
		return lessonplan.SequenceOutline{}, err
	}
	return parseSequence(raw)
}

func parseSequence(raw json.RawMessage) (lessonplan.SequenceOutline, error) {
	var out struct {
		Lessons []struct {
			Title      string    `json:"title"`
			Objectives []string  `json:"objectives"`
			Skills     []toolRef `json:"skills"`
			Summary    string    `json:"summary"`
		} `json:"lessons"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return lessonplan.SequenceOutline{}, lessonplan.AIInvalidOutput("resposta não é o esquema esperado", err)
	}
	seq := lessonplan.SequenceOutline{Lessons: make([]lessonplan.SequenceLesson, 0, len(out.Lessons))}
	for _, l := range out.Lessons {
		seq.Lessons = append(seq.Lessons, lessonplan.SequenceLesson{
			Title:      strings.TrimSpace(l.Title),
			Objectives: trimAll(l.Objectives),
			Skills:     refs(l.Skills),
			Summary:    strings.TrimSpace(l.Summary),
		})
	}
	return seq, nil
}

func sequenceUserPrompt(in lessonplan.SequenceInput) string {
	var b strings.Builder
	b.WriteString("Briefing da unidade:\n")
	fmt.Fprintf(&b, "- Disciplina: %s\n", in.Subject)
	fmt.Fprintf(&b, "- Ano/série: %s\n", in.Grade)
	if in.PeriodName != "" {
		fmt.Fprintf(&b, "- Período: %s\n", in.PeriodName)
	}
	fmt.Fprintf(&b, "- Número de aulas: %d\n", in.Lessons)
	fmt.Fprintf(&b, "- Duração de cada aula: %d minutos\n", in.DurationMinutes)
	fmt.Fprintf(&b, "- Idioma do material: %s\n", in.Language.Label())

	var unit strings.Builder
	fmt.Fprintf(&unit, "Unidade: %s\n", in.UnitTitle)
	if len(in.Contents) > 0 {
		unit.WriteString("Conteúdos:\n")
		for _, c := range in.Contents {
			fmt.Fprintf(&unit, "- %s\n", c)
		}
	}
	if len(in.Skills) > 0 {
		unit.WriteString("Habilidades BNCC da unidade:\n")
		for _, s := range in.Skills {
			fmt.Fprintf(&unit, "- %s: %s\n", s.Code, s.Description)
		}
	}
	if strings.TrimSpace(in.Methodology) != "" {
		fmt.Fprintf(&unit, "Metodologia indicada: %s\n", in.Methodology)
	}
	b.WriteString("\n")
	b.WriteString(quoteUser("unidade_do_plano_anual", strings.TrimSpace(unit.String())))
	return b.String()
}

// sequenceInputSchema é o esquema estrito da ferramenta da sequência.
func sequenceInputSchema() anthropic.ToolInputSchemaParam {
	ref := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"code":        map[string]any{"type": "string", "description": "Código BNCC oficial, ex.: EF05MA03"},
			"description": map[string]any{"type": "string"},
		},
		"required":             []string{"code", "description"},
		"additionalProperties": false,
	}
	lesson := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title":      map[string]any{"type": "string", "description": "Título curto da aula, sem numeração"},
			"objectives": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"skills":     map[string]any{"type": "array", "items": ref},
			"summary":    map[string]any{"type": "string", "description": "2 a 4 frases: o que acontece e como se liga às aulas vizinhas"},
		},
		"required":             []string{"title", "objectives", "skills", "summary"},
		"additionalProperties": false,
	}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"lessons": map[string]any{"type": "array", "items": lesson, "description": "Aulas na ordem em que serão dadas"},
		},
		Required:    []string{"lessons"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}
