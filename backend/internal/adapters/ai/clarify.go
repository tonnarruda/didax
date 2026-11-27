package ai

import (
	"context"
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const clarifyToolName = "emitir_perguntas"

// Clarify pede à IA as perguntas que faltam no briefing (P2.1).
func (c *Claude) Clarify(ctx context.Context, in lessonplan.WizardInput) (lessonplan.ClarifyOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	raw, err := c.callTool(ctx, planClarifyTask, generateUserPrompt(in), clarifyToolName,
		"Emite as perguntas para o professor. Use sempre esta ferramenta.", clarifyInputSchema())
	if err != nil {
		return lessonplan.ClarifyOutput{}, err
	}
	var out struct {
		Questions []struct {
			Question string   `json:"question"`
			Options  []string `json:"options"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return lessonplan.ClarifyOutput{}, lessonplan.AIInvalidOutput("resposta não é o esquema esperado", err)
	}
	res := lessonplan.ClarifyOutput{}
	for _, q := range out.Questions {
		res.Questions = append(res.Questions, lessonplan.ClarifyQuestion{Question: q.Question, Options: q.Options})
	}
	return res.Clean(), nil
}

func clarifyInputSchema() anthropic.ToolInputSchemaParam {
	q := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"question": map[string]any{"type": "string"},
			"options":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"required":             []string{"question", "options"},
		"additionalProperties": false,
	}
	return anthropic.ToolInputSchemaParam{
		Properties:  map[string]any{"questions": map[string]any{"type": "array", "items": q, "description": "De 0 a 3 perguntas"}},
		Required:    []string{"questions"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}
