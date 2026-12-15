package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Config é a configuração do adaptador: os padrões das tarefas que não fixam o
// próprio modelo, esforço ou limite (SPEC-004 §4.4).
type Config struct {
	APIKey    string
	Model     string
	Effort    string
	MaxTokens int
	Timeout   time.Duration
	// BaseURL vazia = API real; local e testes apontam para o mock (NF-11).
	BaseURL string
}

// Claude é o Generator real. A URL base vem do SDK (ANTHROPIC_BASE_URL, AR-12)
// ou de option.WithBaseURL nos testes.
type Claude struct {
	client anthropic.Client
	cfg    Config
}

var _ Generator = (*Claude)(nil)

// NewClaude cria o adaptador. opts acrescenta opções do SDK (URL base nos testes).
func NewClaude(cfg Config, opts ...option.RequestOption) *Claude {
	all := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		all = append(all, option.WithBaseURL(cfg.BaseURL))
	}
	all = append(all, opts...)
	return &Claude{client: anthropic.NewClient(all...), cfg: cfg}
}

// noForcedToolChoice são os modelos que recusam tool_choice forçado (400): com
// eles a escolha é "auto" e a descrição da ferramenta pede que seja usada (main
// fazia o mesmo recuo).
var noForcedToolChoice = map[string]bool{
	"claude-opus-5-5": true, "claude-sonnet-5-5": true, "claude-fable-5-1": true, "claude-fable-5-2": true,
	"claude-mythos-5-1": true, "claude-mythos-5-2": true,
}

// Generate gera um plano de aula ou anual (FR-68).
func (c *Claude) Generate(ctx context.Context, m prompts.Message, kind domain.Kind, progress Progress) (domain.Generated, Call, error) {
	name, schema := toolPlan, planSchema()
	if kind == domain.KindAnnual {
		name, schema = toolAnnual, annualSchema()
	}
	raw, call, err := c.call(ctx, m, name, schema, progress)
	if err != nil {
		return domain.Generated{}, call, err
	}
	g := domain.Generated{}
	if kind == domain.KindAnnual {
		g.Title, _, g.Content, g.Annual, err = decodeAnnual(raw)
	} else {
		g.Title, _, g.Content, err = decodePlan(raw)
	}
	if err != nil {
		call.OK, call.ErrorKind = false, "invalid_json"
		return domain.Generated{}, call, invalidJSON(err)
	}
	return g, call, nil
}

// Clarify devolve as perguntas do esclarecimento, já limpas (FR-66).
func (c *Claude) Clarify(ctx context.Context, m prompts.Message) ([]domain.ClarifyQuestion, Call, error) {
	raw, call, err := c.call(ctx, m, toolClarify, clarifySchema(), nil)
	if err != nil {
		return nil, call, err
	}
	qs, err := decodeQuestions(raw)
	if err != nil {
		call.OK, call.ErrorKind = false, "invalid_json"
		return nil, call, invalidJSON(err)
	}
	return qs, call, nil
}

// Transform devolve a revisão do plano (FR-71..FR-73). As guardas ficam no domínio.
func (c *Claude) Transform(ctx context.Context, m prompts.Message, kind domain.Kind) (domain.Transformed, Call, error) {
	name, schema := toolPlan, planSchema()
	if kind == domain.KindAnnual {
		name, schema = toolAnnual, annualSchema()
	}
	raw, call, err := c.call(ctx, m, name, schema, nil)
	if err != nil {
		return domain.Transformed{}, call, err
	}
	var out domain.Transformed
	if kind == domain.KindAnnual {
		_, out.Summary, out.Content, out.Annual, err = decodeAnnual(raw)
	} else {
		_, out.Summary, out.Content, err = decodePlan(raw)
	}
	if err != nil {
		call.OK, call.ErrorKind = false, "invalid_json"
		return domain.Transformed{}, call, invalidJSON(err)
	}
	return out, call, nil
}

func invalidJSON(cause error) error {
	return domain.InvalidOutput(errs.Wrap(errs.Invalid, "saída da IA não é o JSON pedido", cause))
}

// call faz uma chamada com streaming e devolve o input da ferramenta. O Call
// sai sempre preenchido, com o custo do que foi consumido, mesmo na falha.
func (c *Claude) call(ctx context.Context, m prompts.Message, toolName string, schema anthropic.ToolInputSchemaParam, progress Progress) (json.RawMessage, Call, error) {
	task := m.Task.Defaults(c.cfg.Model, c.cfg.Effort, c.cfg.MaxTokens)
	call := Call{Model: task.Model}
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()

	blocks := make([]anthropic.ContentBlockParamUnion, 0, len(m.Blocks))
	for _, b := range m.Blocks {
		blocks = append(blocks, toSDK(b))
	}
	tool := anthropic.ToolParam{
		Name: toolName, Description: anthropic.String("Emite o resultado. Use sempre esta ferramenta."),
		InputSchema: schema, Strict: anthropic.Bool(true),
	}
	params := anthropic.MessageNewParams{
		Model:        anthropic.Model(task.Model),
		MaxTokens:    int64(task.MaxTokens),
		System:       []anthropic.TextBlockParam{{Text: task.System}},
		Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(blocks...)},
		Tools:        []anthropic.ToolUnionParam{{OfTool: &tool}},
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(task.Effort)},
	}
	if noForcedToolChoice[task.Model] {
		params.ToolChoice = anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{}}
	} else {
		params.ToolChoice = anthropic.ToolChoiceParamOfTool(toolName)
	}

	stream := c.client.Messages.NewStreaming(ctx, params)
	msg := anthropic.Message{}
	var received bytes.Buffer
	scanner := newKeyScanner(func(key string) {
		if progress != nil {
			progress(key)
		}
	})
	for stream.Next() {
		ev := stream.Current()
		_ = msg.Accumulate(ev)
		if d, ok := ev.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			switch delta := d.Delta.AsAny().(type) {
			case anthropic.InputJSONDelta:
				received.WriteString(delta.PartialJSON)
				scanner.Write(delta.PartialJSON)
			case anthropic.TextDelta:
				received.WriteString(delta.Text)
			}
		}
	}
	streamErr := stream.Err()
	call.Duration = time.Since(start)
	call.InputTokens = msg.Usage.InputTokens
	call.OutputTokens = msg.Usage.OutputTokens
	call.CacheReadTokens = msg.Usage.CacheReadInputTokens
	call.CacheWriteTokens = msg.Usage.CacheCreationInputTokens
	if streamErr != nil && call.OutputTokens == 0 && received.Len() > 0 {
		// Cortada no meio: a saída é estimada a 3 bytes por token (main).
		call.OutputTokens, call.Partial = int64(received.Len()/3), true
	}
	call.CostMicroUSD, call.Priced = Cost(call.Model, call.InputTokens, call.OutputTokens, call.CacheReadTokens, call.CacheWriteTokens)

	if streamErr != nil {
		call.ErrorKind = errorKind(ctx, streamErr)
		slog.WarnContext(ctx, "chamada à IA falhou", "model", call.Model, "kind", call.ErrorKind, "err", streamErr)
		return nil, call, errs.Wrap(errs.Unavailable, domain.MsgUnavailable, streamErr)
	}
	switch msg.StopReason {
	case anthropic.StopReasonRefusal:
		call.ErrorKind = "refusal"
		return nil, call, domain.InvalidOutput(errs.NewInvalid("stop_reason", "refusal"))
	case anthropic.StopReasonMaxTokens:
		call.ErrorKind = "max_tokens"
		return nil, call, domain.InvalidOutput(errs.NewInvalid("stop_reason", "max_tokens"))
	}
	for _, b := range msg.Content {
		if tu, ok := b.AsAny().(anthropic.ToolUseBlock); ok && tu.Name == toolName {
			call.OK = true
			return tu.Input, call, nil
		}
	}
	call.ErrorKind = "no_tool_use"
	return nil, call, domain.InvalidOutput(errs.NewInvalid("content", "no_tool_use"))
}

func errorKind(ctx context.Context, err error) string {
	var apiErr *anthropic.Error
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.As(err, &apiErr):
		return fmt.Sprintf("http_%d", apiErr.StatusCode)
	}
	return "network"
}

func toSDK(b prompts.Block) anthropic.ContentBlockParamUnion {
	switch b.Type {
	case prompts.BlockDocument:
		return anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: base64.StdEncoding.EncodeToString(b.Data)})
	case prompts.BlockImage:
		return anthropic.NewImageBlockBase64(b.MediaType, base64.StdEncoding.EncodeToString(b.Data))
	}
	return anthropic.NewTextBlock(b.Text)
}
