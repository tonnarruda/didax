package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Correção de uma discursiva para a turma inteira (PRD
// correcao-discursiva-por-questao, P3). A requisição tem a ordem fixa
// ferramentas → sistema → bloco da questão → respostas (RN-P3-18): sistema e
// bloco da questão levam cache_control, e o que varia (as respostas) fica
// depois da última marca. O bloco da questão é montado só com dados da
// questão, em JSON de chaves fixas, para sair byte a byte igual entre as
// partes da mesma questão (RN-P3-19).

const openBatchToolName = "emitir_correcao_aberta_lote"

// WithOpenBatchModel troca o modelo da correção por questão (teste do Haiku
// 5.5, pendência 18.5). Vazio mantém o do prompt. A nota da IA no cache vale
// só para o modelo que a deu (RN-P3-14).
func (c *Claude) WithOpenBatchModel(model string) *Claude {
	c.openBatchModel = strings.TrimSpace(model)
	return c
}

func (c *Claude) openBatchTask() taskPrompt {
	t := openGradeBatchTask
	if c.openBatchModel != "" {
		t.model = c.openBatchModel
	}
	return t
}

// OpenBatchVersion devolve o modelo e a versão do prompt: o hash do prompt de
// sistema, que muda sozinho quando o arquivo do prompt muda.
func (c *Claude) OpenBatchVersion() (string, string) {
	t := c.openBatchTask()
	model, _, _ := c.settingsFor(t)
	return string(model), promptVersion(t)
}

func promptVersion(t taskPrompt) string {
	h := sha256.Sum256([]byte(t.system))
	return t.name + "@" + hex.EncodeToString(h[:5])
}

// openBatchQuestionBlock é o bloco da questão, que vai no prefixo em cache.
func openBatchQuestionBlock(in ports.OpenBatchInput) (string, error) {
	b, err := json.Marshal(struct {
		Title   string  `json:"title"`
		Subject string  `json:"subject"`
		Grade   string  `json:"grade"`
		Prompt  string  `json:"prompt"`
		Answer  string  `json:"answer"`
		Points  float64 `json:"points"`
	}{in.Title, in.Subject, in.Grade, in.Question.Prompt, in.Question.Answer, in.Question.Points})
	if err != nil {
		return "", err
	}
	return quoteUser("bloco_da_questao", string(b)), nil
}

// openBatchMessages monta a mensagem: o bloco da questão com cache_control e,
// depois dele, as respostas numeradas.
func openBatchMessages(in ports.OpenBatchInput) ([]anthropic.MessageParam, error) {
	block, err := openBatchQuestionBlock(in)
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("bloco da questão inválido", err)
	}
	type answer struct {
		N        int    `json:"n"`
		Resposta string `json:"resposta"`
	}
	answers := make([]answer, 0, len(in.Answers))
	for _, a := range in.Answers {
		answers = append(answers, answer{a.Number, a.Text})
	}
	list, err := json.Marshal(answers)
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("respostas inválidas", err)
	}
	return []anthropic.MessageParam{anthropic.NewUserMessage(
		anthropic.ContentBlockParamUnion{OfText: &anthropic.TextBlockParam{Text: block, CacheControl: anthropic.NewCacheControlEphemeralParam()}},
		anthropic.NewTextBlock("Pontue cada resposta.\n"+quoteUser("respostas", string(list))),
	)}, nil
}

func (c *Claude) openBatchTool(task taskPrompt) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name:        openBatchToolName,
		Description: anthropic.String("Emite a pontuação de cada resposta da questão. Use sempre esta ferramenta."),
		Strict:      anthropic.Bool(!task.loose),
		InputSchema: orderedSchema(openBatchInputSchema()),
	}
}

// GradeOpenBatch corrige uma parte de uma questão na hora.
func (c *Claude) GradeOpenBatch(ctx context.Context, in ports.OpenBatchInput) (ports.OpenBatchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	model, version := c.OpenBatchVersion()
	if len(in.Answers) == 0 {
		return ports.OpenBatchResult{Grades: map[int]ports.OpenBatchGrade{}, Model: model, PromptVersion: version}, nil
	}
	task := c.openBatchTask()
	messages, err := openBatchMessages(in)
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	tool := c.openBatchTool(task)
	m, effort, maxTokens := c.settingsFor(task)
	msg, err := c.streamTurn(ctx, turn{
		model: m, effort: effort, maxTokens: maxTokens, system: task.system,
		messages: messages,
		tools:    []anthropic.ToolUnionParam{{OfTool: &tool}},
		choice:   forcedChoice(m, openBatchToolName),
	})
	if c.log != nil {
		c.log.InfoContext(ctx, "ia: chamada",
			slog.String("tarefa", task.name), slog.String("model", string(m)),
			slog.Int("respostas", len(in.Answers)),
			slog.Int64("tokens_saida", msg.Usage.OutputTokens),
			slog.Int64("cache_lido", msg.Usage.CacheReadInputTokens),
			slog.Int64("cache_gravado", msg.Usage.CacheCreationInputTokens),
			slog.Bool("ok", err == nil),
		)
	}
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	raw, err := toolInput(msg, openBatchToolName)
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	grades, err := parseOpenBatch(raw)
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	return ports.OpenBatchResult{Grades: grades, Model: model, PromptVersion: version}, nil
}

func toolInput(msg anthropic.Message, name string) (json.RawMessage, error) {
	for _, block := range msg.Content {
		if tu, ok := block.AsAny().(anthropic.ToolUseBlock); ok && tu.Name == name {
			return json.RawMessage(tu.JSON.Input.Raw()), nil
		}
	}
	return nil, lessonplan.AIInvalidOutput("o modelo não emitiu a saída estruturada", nil)
}

// parseOpenBatch lê as notas por número. A faixa (0..máxima) e a cobertura
// dos números enviados são conferidas no serviço, que refaz só os números
// com problema (RN-P3-05).
func parseOpenBatch(raw json.RawMessage) (map[int]ports.OpenBatchGrade, error) {
	var out struct {
		Notas []struct {
			N       int     `json:"n"`
			Points  float64 `json:"points"`
			Comment string  `json:"comment"`
		} `json:"notas"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, lessonplan.AIInvalidOutput("resposta da correção por questão inválida", err)
	}
	grades := make(map[int]ports.OpenBatchGrade, len(out.Notas))
	for _, n := range out.Notas {
		if _, dup := grades[n.N]; dup {
			// Número repetido: nenhuma das duas notas é confiável.
			grades[n.N] = ports.OpenBatchGrade{Points: -1}
			continue
		}
		grades[n.N] = ports.OpenBatchGrade{Points: n.Points, Comment: strings.Join(strings.Fields(n.Comment), " ")}
	}
	return grades, nil
}

func openBatchInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"pede": map[string]any{
				"type": "array", "items": map[string]any{"type": "string"},
				"description": "O que o ENUNCIADO pede, de 1 a 3 itens, tirados do enunciado (não do gabarito). Vale para todas as respostas.",
			},
			"notas": map[string]any{
				"type":        "array",
				"description": "Um registro para cada n recebido em <respostas>, nem mais nem menos.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"n":       map[string]any{"type": "integer"},
						"analise": map[string]any{"type": "string", "description": "Uma frase: se a resposta atende a cada item de pede, antes de pontuar"},
						"points":  map[string]any{"type": "number"},
						"comment": map[string]any{"type": "string"},
					},
					// A ordem vale (orderedSchema): análise antes dos pontos.
					"required":             []string{"n", "analise", "points", "comment"},
					"additionalProperties": false,
				},
			},
		},
		Required:    []string{"pede", "notas"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// ------------------------------------------------------- fila de lote (fase 2)

// SubmitOpenBatches envia as partes para a fila de lote da Anthropic (Message
// Batches, metade do preço). Cada parte é a mesma requisição da correção na
// hora, com o mesmo prefixo em cache.
func (c *Claude) SubmitOpenBatches(ctx context.Context, reqs []ports.OpenBatchRequest) (string, error) {
	if len(reqs) == 0 {
		return "", lessonplan.Invalid("nada para enviar à fila", lessonplan.FieldError{Field: "items", Reason: "empty"})
	}
	task := c.openBatchTask()
	tool := c.openBatchTool(task)
	m, effort, maxTokens := c.settingsFor(task)
	params := make([]anthropic.MessageBatchNewParamsRequest, 0, len(reqs))
	for _, r := range reqs {
		messages, err := openBatchMessages(r.Input)
		if err != nil {
			return "", err
		}
		params = append(params, anthropic.MessageBatchNewParamsRequest{
			CustomID: r.CustomID,
			Params: anthropic.MessageBatchNewParamsRequestParams{
				Model: m, MaxTokens: maxTokens,
				System:       []anthropic.TextBlockParam{{Text: task.system, CacheControl: anthropic.NewCacheControlEphemeralParam()}},
				Messages:     messages,
				Tools:        []anthropic.ToolUnionParam{{OfTool: &tool}},
				ToolChoice:   forcedChoice(m, openBatchToolName),
				OutputConfig: anthropic.OutputConfigParam{Effort: effort},
			},
		})
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	batch, err := c.client.Messages.Batches.New(ctx, anthropic.MessageBatchNewParams{Requests: params})
	if err != nil {
		return "", lessonplan.AIUnavailable(fmt.Errorf("fila de lote: %w", err))
	}
	return batch.ID, nil
}

// OpenBatchEnded diz se a fila terminou de processar o lote.
func (c *Claude) OpenBatchEnded(ctx context.Context, batchID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	batch, err := c.client.Messages.Batches.Get(ctx, batchID)
	if err != nil {
		return false, lessonplan.AIUnavailable(fmt.Errorf("fila de lote: %w", err))
	}
	return batch.ProcessingStatus == anthropic.MessageBatchProcessingStatusEnded, nil
}

// OpenBatchResults lê o resultado de cada parte do lote. Cada resposta com
// sucesso é registrada no uso com o desconto da fila (metade do preço).
func (c *Claude) OpenBatchResults(ctx context.Context, batchID string, inputs map[string]ports.OpenBatchInput) (map[string]ports.OpenBatchOutcome, error) {
	model, version := c.OpenBatchVersion()
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	stream := c.client.Messages.Batches.ResultsStreaming(ctx, batchID)
	out := make(map[string]ports.OpenBatchOutcome, len(inputs))
	for stream.Next() {
		res := stream.Current()
		if _, known := inputs[res.CustomID]; !known {
			continue
		}
		switch res.Result.Type {
		case "succeeded":
			msg := res.Result.Message
			c.recordBatchCall(ctx, string(msg.Model), msg.Usage)
			if msg.StopReason == anthropic.StopReasonRefusal || msg.StopReason == anthropic.StopReasonMaxTokens {
				out[res.CustomID] = ports.OpenBatchOutcome{Err: lessonplan.AIInvalidOutput("parte da fila sem resposta completa: "+string(msg.StopReason), nil)}
				continue
			}
			raw, err := toolInput(msg, openBatchToolName)
			if err != nil {
				out[res.CustomID] = ports.OpenBatchOutcome{Err: err}
				continue
			}
			grades, err := parseOpenBatch(raw)
			if err != nil {
				out[res.CustomID] = ports.OpenBatchOutcome{Err: err}
				continue
			}
			out[res.CustomID] = ports.OpenBatchOutcome{Result: ports.OpenBatchResult{Grades: grades, Model: model, PromptVersion: version}}
		default:
			// errored, canceled ou expired: a parte volta como falha e o
			// débito dela é devolvido (RN-P3-30).
			out[res.CustomID] = ports.OpenBatchOutcome{Err: lessonplan.AIUnavailable(fmt.Errorf("parte da fila: %s", res.Result.Type))}
		}
	}
	if err := stream.Err(); err != nil {
		return nil, lessonplan.AIUnavailable(fmt.Errorf("resultado da fila: %w", err))
	}
	return out, nil
}

// recordBatchCall registra uma resposta da fila com metade do preço.
func (c *Claude) recordBatchCall(ctx context.Context, model string, u anthropic.Usage) {
	if c.usage == nil {
		return
	}
	origin, marked := usage.OriginFrom(ctx)
	if !marked {
		origin.Feature = usage.FeatureUnknown
	}
	tokens := usage.Tokens{
		Input: u.InputTokens, Output: u.OutputTokens,
		CacheRead: u.CacheReadInputTokens, CacheWrite: u.CacheCreationInputTokens,
	}
	cost, priced := usage.CostMicroUSD(model, tokens)
	call := ports.AICall{
		TenantID: origin.TenantID, UserID: origin.UserID, Feature: origin.Feature, Model: model,
		OK: true, At: time.Now(), Tokens: tokens, CostMicroUSD: cost / 2, Priced: priced,
	}
	if err := c.usage.RecordAICall(context.WithoutCancel(ctx), call); err != nil && c.log != nil {
		c.log.WarnContext(ctx, "ia: contador de uso falhou", slog.String("error", err.Error()))
	}
}
