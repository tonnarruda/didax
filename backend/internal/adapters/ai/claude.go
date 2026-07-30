package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Claude implementa ports.PlanAI sobre a API da Anthropic.
//
// A saída estruturada usa **strict tool use**: uma ferramenta cujo input_schema é
// o esquema do plano, com strict: true e tool_choice forçado. O tool_use.input
// chega validado contra o esquema, o que dispensa extrair JSON de dentro de prosa
// e tratar variações de formatação (plan.md D5).
type Claude struct {
	client    anthropic.Client
	model     anthropic.Model
	timeout   time.Duration
	effort    anthropic.OutputConfigEffort
	maxTokens int64
}

// ClaudeOptions configura o adaptador.
type ClaudeOptions struct {
	APIKey string
	// Model é o ID do modelo. Vazio usa claude-sonnet-5.
	Model string
	// Timeout limita cada chamada. Zero usa 120s.
	Timeout time.Duration
	// Effort controla o esforço de raciocínio (low|medium|high|…). Vazio usa medium.
	Effort string
	// MaxTokens limita a saída. Zero usa 8192.
	MaxTokens int
}

// NewClaude monta o adaptador.
func NewClaude(opts ClaudeOptions) *Claude {
	model := opts.Model
	if model == "" {
		model = "claude-sonnet-5"
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	effort := anthropic.OutputConfigEffort(strings.ToLower(strings.TrimSpace(opts.Effort)))
	if effort == "" {
		effort = anthropic.OutputConfigEffortMedium
	}
	maxTokens := int64(opts.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = 8192
	}
	return &Claude{
		client:    anthropic.NewClient(option.WithAPIKey(opts.APIKey)),
		model:     anthropic.Model(model),
		timeout:   timeout,
		effort:    effort,
		maxTokens: maxTokens,
	}
}

const toolName = "emitir_plano_de_aula"

// Generate produz um plano a partir do wizard — FR-02.
func (c *Claude) Generate(ctx context.Context, in lessonplan.WizardInput) (lessonplan.Generated, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	payload, err := c.call(ctx, generateSystemPrompt, generateUserPrompt(in))
	if err != nil {
		return lessonplan.Generated{}, err
	}

	var out toolPayload
	if err := json.Unmarshal(payload, &out); err != nil {
		return lessonplan.Generated{}, lessonplan.AIInvalidOutput("resposta não é o esquema esperado", err)
	}
	return lessonplan.Generated{
		Title:   strings.TrimSpace(out.Title),
		Content: out.toContent(),
	}, nil
}

// Transform reescreve ou acrescenta conteúdo — FR-31, FR-32.
func (c *Claude) Transform(ctx context.Context, in lessonplan.TransformInput) (lessonplan.Transformed, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	payload, err := c.call(ctx, transformSystemPrompt, transformUserPrompt(in))
	if err != nil {
		return lessonplan.Transformed{}, err
	}

	var out toolPayload
	if err := json.Unmarshal(payload, &out); err != nil {
		return lessonplan.Transformed{}, lessonplan.AIInvalidOutput("resposta não é o esquema esperado", err)
	}
	return lessonplan.Transformed{
		Content: out.toContent(),
		Summary: strings.TrimSpace(out.Summary),
	}, nil
}

// call faz a requisição e devolve o input bruto da chamada de ferramenta.
func (c *Claude) call(ctx context.Context, system, user string) (json.RawMessage, error) {
	tool := anthropic.ToolParam{
		Name:        toolName,
		Description: anthropic.String("Emite o plano de aula estruturado. Use sempre esta ferramenta."),
		Strict:      anthropic.Bool(true),
		InputSchema: planInputSchema(),
	}

	stream := c.client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:        c.model,
		MaxTokens:    c.maxTokens,
		System:       []anthropic.TextBlockParam{{Text: system}},
		Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(user))},
		Tools:        []anthropic.ToolUnionParam{{OfTool: &tool}},
		ToolChoice:   anthropic.ToolChoiceUnionParam{OfTool: &anthropic.ToolChoiceToolParam{Name: toolName}},
		OutputConfig: anthropic.OutputConfigParam{Effort: c.effort},
	})

	// O SDK Go não tem GetFinalMessage: acumulamos os eventos.
	var msg anthropic.Message
	for stream.Next() {
		if err := msg.Accumulate(stream.Current()); err != nil {
			return nil, lessonplan.AIUnavailable(fmt.Errorf("acumular stream: %w", err))
		}
	}
	if err := stream.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, lessonplan.AIUnavailable(fmt.Errorf("tempo esgotado: %w", err))
		}
		return nil, lessonplan.AIUnavailable(err)
	}

	// Uma recusa dos classificadores volta como HTTP 200 com stop_reason
	// "refusal": é preciso checar antes de ler o conteúdo.
	if msg.StopReason == anthropic.StopReasonRefusal {
		return nil, lessonplan.AIInvalidOutput("a solicitação foi recusada pelo provedor", nil)
	}
	if msg.StopReason == anthropic.StopReasonMaxTokens {
		return nil, lessonplan.AIInvalidOutput("a resposta foi truncada por limite de tokens", nil)
	}

	for _, block := range msg.Content {
		if tu, ok := block.AsAny().(anthropic.ToolUseBlock); ok && tu.Name == toolName {
			return json.RawMessage(tu.JSON.Input.Raw()), nil
		}
	}
	return nil, lessonplan.AIInvalidOutput("o modelo não emitiu o plano estruturado", nil)
}

// ------------------------------------------------------------------ esquema --

// planInputSchema é o esquema do plano. additionalProperties: false é exigido por
// strict tool use e vai em ExtraFields, porque o tipo do SDK não tem esse campo.
func planInputSchema() anthropic.ToolInputSchemaParam {
	refSchema := map[string]any{
		"type": "array",
		"items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"code":        map[string]any{"type": "string", "description": "Código BNCC, ex.: EF09MA05"},
				"description": map[string]any{"type": "string"},
			},
			"required":             []string{"code", "description"},
			"additionalProperties": false,
		},
	}
	stringList := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}

	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":        map[string]any{"type": "string", "description": "Título do plano de aula"},
			"summary":      map[string]any{"type": "string", "description": "Resumo em uma frase do que foi produzido ou alterado"},
			"objectives":   stringList,
			"competencies": refSchema,
			"skills":       refSchema,
			"syllabus":     map[string]any{"type": "string"},
			"methodology":  map[string]any{"type": "string"},
			"stages": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name":             map[string]any{"type": "string"},
						"duration_minutes": map[string]any{"type": "integer"},
						"description":      map[string]any{"type": "string"},
					},
					"required":             []string{"name", "duration_minutes", "description"},
					"additionalProperties": false,
				},
			},
			"resources":  stringList,
			"assessment": stringList,
			"activities": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title":            map[string]any{"type": "string"},
						"description":      map[string]any{"type": "string"},
						"duration_minutes": map[string]any{"type": "integer"},
					},
					"required":             []string{"title", "description", "duration_minutes"},
					"additionalProperties": false,
				},
			},
			"homework": map[string]any{"type": "string"},
			"notes":    map[string]any{"type": "string"},
		},
		Required: []string{
			"title", "summary", "objectives", "competencies", "skills",
			"syllabus", "methodology", "stages", "resources", "assessment",
			"activities", "homework", "notes",
		},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

type toolRef struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type toolStage struct {
	Name            string `json:"name"`
	DurationMinutes int    `json:"duration_minutes"`
	Description     string `json:"description"`
}

type toolActivity struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
}

type toolPayload struct {
	Title        string         `json:"title"`
	Summary      string         `json:"summary"`
	Objectives   []string       `json:"objectives"`
	Competencies []toolRef      `json:"competencies"`
	Skills       []toolRef      `json:"skills"`
	Syllabus     string         `json:"syllabus"`
	Methodology  string         `json:"methodology"`
	Stages       []toolStage    `json:"stages"`
	Resources    []string       `json:"resources"`
	Assessment   []string       `json:"assessment"`
	Activities   []toolActivity `json:"activities"`
	Homework     string         `json:"homework"`
	Notes        string         `json:"notes"`
}

func (p toolPayload) toContent() lessonplan.Content {
	c := lessonplan.Content{
		Objectives:  trimAll(p.Objectives),
		Syllabus:    strings.TrimSpace(p.Syllabus),
		Methodology: strings.TrimSpace(p.Methodology),
		Resources:   trimAll(p.Resources),
		Assessment:  trimAll(p.Assessment),
		Homework:    strings.TrimSpace(p.Homework),
		Notes:       strings.TrimSpace(p.Notes),
	}
	for _, r := range p.Competencies {
		if code := strings.TrimSpace(r.Code); code != "" {
			c.Competencies = append(c.Competencies, lessonplan.BNCCRef{
				Code: code, Description: strings.TrimSpace(r.Description),
			})
		}
	}
	for _, r := range p.Skills {
		if code := strings.TrimSpace(r.Code); code != "" {
			c.Skills = append(c.Skills, lessonplan.BNCCRef{
				Code: code, Description: strings.TrimSpace(r.Description),
			})
		}
	}
	for _, s := range p.Stages {
		if name := strings.TrimSpace(s.Name); name != "" {
			c.Stages = append(c.Stages, lessonplan.Stage{
				Name: name, DurationMinutes: s.DurationMinutes,
				Description: strings.TrimSpace(s.Description),
			})
		}
	}
	for _, a := range p.Activities {
		if title := strings.TrimSpace(a.Title); title != "" {
			c.Activities = append(c.Activities, lessonplan.Activity{
				Title: title, Description: strings.TrimSpace(a.Description),
				DurationMinutes: a.DurationMinutes,
			})
		}
	}
	return c
}

// trimAll apara e descarta itens vazios: o esquema exige a lista, e uma entrada
// em branco viraria erro de validação no domínio.
func trimAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
