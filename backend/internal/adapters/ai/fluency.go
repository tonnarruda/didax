package ai

import (
	"context"
	"encoding/json"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.FluencyMaterialAI = (*Claude)(nil)

func fluencyMaterialSchema() llm.Schema {
	return llm.Schema{
		Properties: map[string]any{
			"title":      strProp(),
			"body":       strProp(),
			"words":      strList(),
			"bncc_codes": strList(),
		},
		Required:    []string{"title", "body", "words", "bncc_codes"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// GenerateFluencyMaterial gera o rascunho de texto ou lista de palavras.
func (c *Engine) GenerateFluencyMaterial(ctx context.Context, in ports.FluencyMaterialInput) (ports.GeneratedFluencyMaterial, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	brief, err := json.Marshal(map[string]any{"grade": in.Grade, "kind": string(fluency.NormalizeKind(in.Kind))})
	if err != nil {
		return ports.GeneratedFluencyMaterial{}, lessonplan.AIInvalidOutput("briefing de fluência inválido", err)
	}
	payload, err := c.callTool(ctx, fluencyMaterialTask, quoteUser("dados_do_professor", string(brief)),
		"emitir_material", "Emite o texto ou a lista de palavras. Use sempre esta ferramenta.", fluencyMaterialSchema())
	if err != nil {
		return ports.GeneratedFluencyMaterial{}, err
	}
	var out struct {
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Words     []string `json:"words"`
		BNCCCodes []string `json:"bncc_codes"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return ports.GeneratedFluencyMaterial{}, lessonplan.AIInvalidOutput("material de fluência inválido", err)
	}
	return ports.GeneratedFluencyMaterial{Title: out.Title, Body: out.Body, Words: out.Words, BNCCCodes: out.BNCCCodes}, nil
}
