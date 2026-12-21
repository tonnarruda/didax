// Package anthropicllm é o provedor Anthropic do contrato llm (DIDAX-RF-001).
// Tudo o que é do protocolo da Anthropic fica aqui: streaming, strict tool use,
// cache de prompt, recusa e truncamento, e a fila de lote (Message Batches).
package anthropicllm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// ID é o identificador do provedor.
const ID = "anthropic"

// Options configura o provedor.
type Options struct {
	APIKey string
	// BaseURL sobrescreve o endpoint (mock local e httptest).
	BaseURL string
	// Timeout das chamadas da fila de lote (as demais usam o contexto).
	Timeout time.Duration
}

// Provider fala com a API de Mensagens da Anthropic.
type Provider struct {
	client  anthropic.Client
	timeout time.Duration
}

var (
	_ llm.Provider = (*Provider)(nil)
	_ llm.Batcher  = (*Provider)(nil)
)

// New monta o provedor.
func New(o Options) *Provider {
	opts := []option.RequestOption{option.WithAPIKey(o.APIKey)}
	if o.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(o.BaseURL))
	}
	t := o.Timeout
	if t <= 0 {
		t = 120 * time.Second
	}
	return &Provider{client: anthropic.NewClient(opts...), timeout: t}
}

// ID devolve "anthropic".
func (p *Provider) ID() string { return ID }

// RejectsForcedToolChoice indica os modelos em que tool_choice "tool" devolve
// 400. Neles a chamada usa "auto" com uma chamada só, e o prompt manda emitir
// pela ferramenta; se o modelo responder sem ela, a tarefa falha com
// "o modelo não emitiu a saída estruturada".
func RejectsForcedToolChoice(model string) bool {
	for _, p := range []string{
		"claude-opus-5-5", "claude-sonnet-5-5",
		"claude-fable-5-1", "claude-fable-5-2",
		"claude-mythos-5-1", "claude-mythos-5-2",
	} {
		if model == p || strings.HasPrefix(model, p+"-") || strings.HasPrefix(model, "anthropic."+p) {
			return true
		}
	}
	return false
}

// choice traduz a escolha de ferramenta. Na obrigação recusada pelo modelo,
// auto com uma chamada só: o Sonnet 5.5 chamava a ferramenta uma vez por
// critério da rubrica, em paralelo, e só a primeira era lida (QA IA-PROFESSOR A-42).
func choice(req llm.Request) anthropic.ToolChoiceUnionParam {
	if req.Choice == llm.ChoiceForce {
		if RejectsForcedToolChoice(req.Model) {
			return anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{DisableParallelToolUse: anthropic.Bool(true)}}
		}
		return anthropic.ToolChoiceUnionParam{OfTool: &anthropic.ToolChoiceToolParam{Name: req.ChoiceTool}}
	}
	return anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{}}
}

func tools(ts []llm.Tool) []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, 0, len(ts))
	for _, t := range ts {
		tp := anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			Strict:      anthropic.Bool(t.Strict),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: t.Schema.Properties, Required: t.Schema.Required, ExtraFields: t.Schema.ExtraFields,
			},
		}
		if t.EagerStreaming {
			tp.EagerInputStreaming = anthropic.Bool(true)
		}
		out = append(out, anthropic.ToolUnionParam{OfTool: &tp})
	}
	return out
}

// Block converte um pedaço neutro em bloco da Anthropic.
func Block(p llm.Part) anthropic.ContentBlockParamUnion {
	switch p.Kind {
	case llm.PartImage:
		return anthropic.NewImageBlockBase64(p.MediaType, p.Data)
	case llm.PartPDF:
		return anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: p.Data})
	default:
		if p.Cache {
			return anthropic.ContentBlockParamUnion{OfText: &anthropic.TextBlockParam{Text: p.Text, CacheControl: anthropic.NewCacheControlEphemeralParam()}}
		}
		return anthropic.NewTextBlock(p.Text)
	}
}

func messages(ms []llm.Message) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(ms))
	for _, m := range ms {
		if mp, ok := m.Continuation.(anthropic.MessageParam); ok {
			out = append(out, mp)
			continue
		}
		blocks := make([]anthropic.ContentBlockParamUnion, 0, len(m.Parts)+len(m.ToolResults))
		for _, p := range m.Parts {
			blocks = append(blocks, Block(p))
		}
		for _, r := range m.ToolResults {
			blocks = append(blocks, anthropic.NewToolResultBlock(r.CallID, r.Content, r.IsError))
		}
		if m.Role == llm.RoleAssistant {
			out = append(out, anthropic.NewAssistantMessage(blocks...))
		} else {
			out = append(out, anthropic.NewUserMessage(blocks...))
		}
	}
	return out
}

func params(req llm.Request) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: req.MaxTokens,
		// Cache de prompt (calibração de dez/2026): ferramentas e sistema são
		// iguais para todo professor; a partir da 2ª chamada da mesma tarefa
		// em 5 minutos, esse prefixo é cobrado a 10%. Abaixo do tamanho mínimo
		// de cache do modelo, a API ignora a marca sem erro.
		System:       []anthropic.TextBlockParam{{Text: req.System, CacheControl: anthropic.NewCacheControlEphemeralParam()}},
		Messages:     messages(req.Messages),
		Tools:        tools(req.Tools),
		ToolChoice:   choice(req),
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(req.Effort)},
	}
}

func stopReason(s anthropic.StopReason) llm.StopReason {
	switch s {
	case anthropic.StopReasonEndTurn, anthropic.StopReasonStopSequence:
		return llm.StopEnd
	case anthropic.StopReasonToolUse:
		return llm.StopToolUse
	case anthropic.StopReasonMaxTokens:
		return llm.StopMaxTokens
	case anthropic.StopReasonRefusal:
		return llm.StopRefusal
	case "":
		return ""
	default:
		return llm.StopOther
	}
}

// refusalErr leva a categoria da recusa na causa do erro, para o log.
func refusalErr(category string) error {
	if category == "" {
		category = "sem categoria"
	}
	return fmt.Errorf("%w: categoria %s", llm.ErrRefused, category)
}

// toResponse converte a mensagem da Anthropic.
func toResponse(msg anthropic.Message) llm.Response {
	r := llm.Response{
		Model: string(msg.Model), StopReason: stopReason(msg.StopReason), RawStopReason: string(msg.StopReason),
		Usage: llm.Usage{
			Input: msg.Usage.InputTokens, Output: msg.Usage.OutputTokens,
			CacheRead: msg.Usage.CacheReadInputTokens, CacheWrite: msg.Usage.CacheCreationInputTokens,
		},
		Final: msg.StopReason != "",
	}
	if r.StopReason == llm.StopRefusal {
		r.RefusalCategory = string(msg.StopDetails.Category)
	}
	var text strings.Builder
	for _, block := range msg.Content {
		switch b := block.AsAny().(type) {
		case anthropic.ToolUseBlock:
			r.ToolCalls = append(r.ToolCalls, llm.ToolCall{ID: b.ID, Name: b.Name, Input: json.RawMessage(b.JSON.Input.Raw())})
		case anthropic.TextBlock:
			text.WriteString(b.Text)
		}
	}
	r.Text = text.String()
	if len(msg.Content) > 0 {
		r.Continuation = msg.ToParam()
	}
	return r
}

// Complete faz uma requisição em streaming e devolve a resposta completa.
// Recusa e truncamento viram erro antes de o conteúdo ser lido.
func (p *Provider) Complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	var msg anthropic.Message
	// streamed conta os bytes de conteúdo recebidos: se o stream cair antes do
	// message_delta, é a base da estimativa da saída cobrada.
	streamed := 0
	stream := p.client.Messages.NewStreaming(ctx, params(req))

	// O SDK Go não tem GetFinalMessage: acumulamos os eventos. accErr guarda a
	// falha do SDK ao montar o JSON da ferramenta. Com o stream eager (sem
	// validação da API) um JSON quebrado falha no content_block_stop ou no
	// message_stop. O stream segue até o fim para o stop_reason chegar: JSON
	// cortado por max_tokens é truncamento (repetir o mesmo pedido corta de
	// novo), não JSON malformado.
	var accErr error
	started := false
	for stream.Next() {
		ev := stream.Current()
		if !started {
			// O primeiro evento (message_start) chega depois do prefill: o
			// prefixo marcado para cache já pode ser lido por outra chamada.
			started = true
			lessonplan.ReportStreamStart(ctx)
		}
		if accErr != nil {
			// Depois da falha só o message_delta importa: stop_reason e uso final.
			if _, ok := ev.AsAny().(anthropic.MessageDeltaEvent); ok {
				_ = msg.Accumulate(ev)
			}
			continue
		}
		if aerr := msg.Accumulate(ev); aerr != nil {
			accErr = aerr
			continue
		}
		if d, ok := ev.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			switch dd := d.Delta.AsAny().(type) {
			case anthropic.InputJSONDelta:
				streamed += len(dd.PartialJSON)
				if req.OnToolJSON != nil {
					req.OnToolJSON(dd.PartialJSON)
				}
			case anthropic.TextDelta:
				streamed += len(dd.Text)
			case anthropic.ThinkingDelta:
				streamed += len(dd.Thinking)
			}
		}
	}
	resp := toResponse(msg)
	if !resp.Final {
		resp.StreamedBytes = streamed
	}
	if resp.Model == "" {
		resp.Model = req.Model
	}
	if err := stream.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return resp, lessonplan.AIUnavailable(fmt.Errorf("tempo esgotado: %w", err))
		}
		return resp, lessonplan.AIUnavailable(err)
	}
	// Uma recusa dos classificadores volta como HTTP 200 com stop_reason
	// "refusal": é preciso checar antes de ler o conteúdo.
	switch resp.StopReason {
	case llm.StopRefusal:
		return resp, lessonplan.AIInvalidOutput("a solicitação foi recusada pelo provedor", refusalErr(resp.RefusalCategory))
	case llm.StopMaxTokens:
		return resp, lessonplan.AIInvalidOutput("a resposta foi truncada por limite de tokens", llm.ErrTruncated)
	}
	if accErr != nil {
		// Saída inválida do modelo, não indisponibilidade.
		return resp, lessonplan.AIInvalidOutput("a IA emitiu dados malformados", fmt.Errorf("acumular stream: %w: %w", llm.ErrMalformedToolJSON, accErr))
	}
	return resp, nil
}

// SubmitBatch envia os itens para a fila de lote (Message Batches, metade do preço).
func (p *Provider) SubmitBatch(ctx context.Context, items []llm.BatchItem) (string, error) {
	reqs := make([]anthropic.MessageBatchNewParamsRequest, 0, len(items))
	for _, it := range items {
		mp := params(it.Request)
		reqs = append(reqs, anthropic.MessageBatchNewParamsRequest{
			CustomID: it.CustomID,
			Params: anthropic.MessageBatchNewParamsRequestParams{
				Model: mp.Model, MaxTokens: mp.MaxTokens, System: mp.System, Messages: mp.Messages,
				Tools: mp.Tools, ToolChoice: mp.ToolChoice, OutputConfig: mp.OutputConfig,
			},
		})
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	batch, err := p.client.Messages.Batches.New(ctx, anthropic.MessageBatchNewParams{Requests: reqs})
	if err != nil {
		return "", lessonplan.AIUnavailable(fmt.Errorf("fila de lote: %w", err))
	}
	return batch.ID, nil
}

// BatchEnded diz se a fila terminou de processar o lote.
func (p *Provider) BatchEnded(ctx context.Context, batchID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	batch, err := p.client.Messages.Batches.Get(ctx, batchID)
	if err != nil {
		return false, lessonplan.AIUnavailable(fmt.Errorf("fila de lote: %w", err))
	}
	return batch.ProcessingStatus == anthropic.MessageBatchProcessingStatusEnded, nil
}

// BatchResults lê o resultado de cada item do lote.
func (p *Provider) BatchResults(ctx context.Context, batchID string) (map[string]llm.BatchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	stream := p.client.Messages.Batches.ResultsStreaming(ctx, batchID)
	out := map[string]llm.BatchResult{}
	for stream.Next() {
		res := stream.Current()
		switch res.Result.Type {
		case "succeeded":
			resp := toResponse(res.Result.Message)
			var err error
			switch resp.StopReason {
			case llm.StopRefusal, llm.StopMaxTokens:
				err = lessonplan.AIInvalidOutput("parte da fila sem resposta completa: "+resp.RawStopReason, nil)
			}
			out[res.CustomID] = llm.BatchResult{Response: resp, Err: err}
		default:
			// errored, canceled ou expired: a parte volta como falha.
			out[res.CustomID] = llm.BatchResult{Err: lessonplan.AIUnavailable(fmt.Errorf("parte da fila: %s", res.Result.Type))}
		}
	}
	if err := stream.Err(); err != nil {
		return nil, lessonplan.AIUnavailable(fmt.Errorf("resultado da fila: %w", err))
	}
	return out, nil
}

// BatchPriceFactor: a fila da Anthropic cobra metade do preço.
func (p *Provider) BatchPriceFactor() float64 { return 0.5 }
