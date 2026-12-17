package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Transcrição da página de respostas discursivas do caderno (PRD
// correcao-unificada, RN-U05): a foto alinhada da página inteira, uma chamada
// por página, no modelo de visão barato. A nota vem depois, da correção por
// questão.

const handwritingToolName = "emitir_transcricao_discursiva"

// TranscribeAnswers transcreve os quadros da página.
func (c *Claude) TranscribeAnswers(ctx context.Context, in ports.HandwritingInput) ([]ports.HandwritingAnswer, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if len(in.Questions) == 0 {
		return nil, nil
	}
	type box struct {
		Quadro    int    `json:"quadro"`
		ItemIndex int    `json:"item_index"`
		Enunciado string `json:"enunciado"`
	}
	boxes := make([]box, 0, len(in.Questions))
	for _, q := range in.Questions {
		boxes = append(boxes, box{q.Box, q.ItemIndex, q.Prompt})
	}
	list, err := json.Marshal(boxes)
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("quadros inválidos", err)
	}
	ct := in.ContentType
	if ct == "" {
		ct = "image/jpeg"
	}
	blocks := []anthropic.ContentBlockParamUnion{
		anthropic.NewTextBlock("Transcreva o que o aluno escreveu em cada quadro.\n" + quoteUser("quadros", string(list))),
		anthropic.NewImageBlockBase64(ct, base64.StdEncoding.EncodeToString(in.Image)),
	}
	payload, err := c.callToolBlocks(ctx, handwritingTask, blocks, handwritingToolName,
		"Emite a transcrição de cada quadro. Use sempre esta ferramenta.", handwritingInputSchema())
	if err != nil {
		return nil, err
	}
	var out struct {
		Respostas []struct {
			ItemIndex int    `json:"item_index"`
			Situacao  string `json:"situacao"`
			Texto     string `json:"texto"`
		} `json:"respostas"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return nil, lessonplan.AIInvalidOutput("transcrição inválida", err)
	}
	asked := map[int]bool{}
	for _, q := range in.Questions {
		asked[q.ItemIndex] = true
	}
	res := make([]ports.HandwritingAnswer, 0, len(out.Respostas))
	for _, r := range out.Respostas {
		if !asked[r.ItemIndex] {
			continue
		}
		state := r.Situacao
		if state != ports.HandwritingRead && state != ports.HandwritingBlank {
			state = ports.HandwritingIllegible
		}
		res = append(res, ports.HandwritingAnswer{ItemIndex: r.ItemIndex, Text: r.Texto, State: state})
	}
	return res, nil
}

func handwritingInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"respostas": map[string]any{
				"type":        "array",
				"description": "Um registro para cada quadro recebido.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"item_index": map[string]any{"type": "integer"},
						"situacao":   map[string]any{"type": "string", "enum": []string{"lida", "em_branco", "ilegivel"}},
						"texto":      map[string]any{"type": "string"},
					},
					"required":             []string{"item_index", "situacao", "texto"},
					"additionalProperties": false,
				},
			},
		},
		Required:    []string{"respostas"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}
