package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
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
func (c *Engine) WithOpenBatchModel(model string) *Engine {
	c.openBatchModel = strings.TrimSpace(model)
	return c
}

func (c *Engine) openBatchTask() taskPrompt {
	t := openGradeBatchTask
	if c.openBatchModel != "" {
		t.model = c.openBatchModel
	}
	return t
}

// OpenBatchVersion devolve o modelo e a versão do prompt: o hash do prompt de
// sistema, que muda sozinho quando o arquivo do prompt muda.
func (c *Engine) OpenBatchVersion() (string, string) {
	t := c.openBatchTask()
	model, _, _ := c.settingsFor(t)
	return model, promptVersion(t)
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
func openBatchMessages(in ports.OpenBatchInput) ([]llm.Message, error) {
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
	return []llm.Message{llm.User(
		llm.CachedText(block),
		llm.Text("Pontue cada resposta.\n"+quoteUser("respostas", string(list))),
	)}, nil
}

func (c *Engine) openBatchTool(task taskPrompt) llm.Tool {
	return llm.Tool{
		Name:        openBatchToolName,
		Description: "Emite a pontuação de cada resposta da questão. Use sempre esta ferramenta.",
		Strict:      !task.loose,
		Schema:      orderedSchema(openBatchInputSchema()),
	}
}

// openBatchRequest é a requisição de uma parte, igual na hora e na fila.
func (c *Engine) openBatchRequest(task taskPrompt, in ports.OpenBatchInput) (llm.Request, error) {
	messages, err := openBatchMessages(in)
	if err != nil {
		return llm.Request{}, err
	}
	m, effort, maxTokens := c.settingsFor(task)
	return llm.Request{
		Model: m, Effort: effort, MaxTokens: maxTokens, System: task.system,
		Messages: messages, Tools: []llm.Tool{c.openBatchTool(task)},
		Choice: llm.ChoiceForce, ChoiceTool: openBatchToolName,
	}, nil
}

// GradeOpenBatch corrige uma parte de uma questão na hora.
func (c *Engine) GradeOpenBatch(ctx context.Context, in ports.OpenBatchInput) (ports.OpenBatchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	model, version := c.OpenBatchVersion()
	if len(in.Answers) == 0 {
		return ports.OpenBatchResult{Grades: map[int]ports.OpenBatchGrade{}, Model: model, PromptVersion: version}, nil
	}
	task := c.openBatchTask()
	req, err := c.openBatchRequest(task, in)
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	resp, err := c.complete(ctx, task, req)
	if c.log != nil {
		c.log.InfoContext(ctx, "ia: chamada",
			slog.String("tarefa", task.name), slog.String("model", req.Model),
			slog.Int("respostas", len(in.Answers)),
			slog.Int64("tokens_saida", resp.Usage.Output),
			slog.Int64("cache_lido", resp.Usage.CacheRead),
			slog.Int64("cache_gravado", resp.Usage.CacheWrite),
			slog.Bool("ok", err == nil),
		)
	}
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	raw, err := toolInput(resp, openBatchToolName)
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	grades, err := parseOpenBatch(raw)
	if err != nil {
		return ports.OpenBatchResult{}, err
	}
	return ports.OpenBatchResult{Grades: grades, Model: model, PromptVersion: version}, nil
}

func toolInput(resp llm.Response, name string) (json.RawMessage, error) {
	if raw, ok := resp.Tool(name); ok {
		return raw, nil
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

func openBatchInputSchema() llm.Schema {
	return llm.Schema{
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

// batcher é o provedor da correção por questão, se ele tiver fila de lote.
func (c *Engine) batcher(task taskPrompt) (llm.Provider, llm.Batcher, error) {
	p, err := c.providerFor(task)
	if err != nil {
		return nil, nil, err
	}
	b, ok := p.(llm.Batcher)
	if !ok {
		return nil, nil, lessonplan.AIUnavailable(fmt.Errorf("o provedor %s não tem fila de lote", p.ID()))
	}
	return p, b, nil
}

// SubmitOpenBatches envia as partes para a fila de lote do provedor (na
// Anthropic, Message Batches, metade do preço). Cada parte é a mesma
// requisição da correção na hora, com o mesmo prefixo em cache.
func (c *Engine) SubmitOpenBatches(ctx context.Context, reqs []ports.OpenBatchRequest) (string, error) {
	if len(reqs) == 0 {
		return "", lessonplan.Invalid("nada para enviar à fila", lessonplan.FieldError{Field: "items", Reason: "empty"})
	}
	task := c.openBatchTask()
	_, b, err := c.batcher(task)
	if err != nil {
		return "", err
	}
	items := make([]llm.BatchItem, 0, len(reqs))
	for _, r := range reqs {
		req, err := c.openBatchRequest(task, r.Input)
		if err != nil {
			return "", err
		}
		items = append(items, llm.BatchItem{CustomID: r.CustomID, Request: req})
	}
	return b.SubmitBatch(ctx, items)
}

// OpenBatchEnded diz se a fila terminou de processar o lote.
func (c *Engine) OpenBatchEnded(ctx context.Context, batchID string) (bool, error) {
	_, b, err := c.batcher(c.openBatchTask())
	if err != nil {
		return false, err
	}
	return b.BatchEnded(ctx, batchID)
}

// OpenBatchResults lê o resultado de cada parte do lote. Cada resposta com
// sucesso é registrada no uso com o desconto da fila.
func (c *Engine) OpenBatchResults(ctx context.Context, batchID string, inputs map[string]ports.OpenBatchInput) (map[string]ports.OpenBatchOutcome, error) {
	model, version := c.OpenBatchVersion()
	p, b, err := c.batcher(c.openBatchTask())
	if err != nil {
		return nil, err
	}
	results, err := b.BatchResults(ctx, batchID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]ports.OpenBatchOutcome, len(inputs))
	for id, res := range results {
		if _, known := inputs[id]; !known {
			continue
		}
		if res.Response.Final {
			m := res.Response.Model
			if m == "" {
				m = model
			}
			c.record(ctx, p.ID(), m, res.Response.Usage, true, 0, b.BatchPriceFactor())
		}
		if res.Err != nil {
			// errored, canceled, expired, recusa ou truncamento: a parte volta
			// como falha e o débito dela é devolvido (RN-P3-30).
			out[id] = ports.OpenBatchOutcome{Err: res.Err}
			continue
		}
		raw, err := toolInput(res.Response, openBatchToolName)
		if err != nil {
			out[id] = ports.OpenBatchOutcome{Err: err}
			continue
		}
		grades, err := parseOpenBatch(raw)
		if err != nil {
			out[id] = ports.OpenBatchOutcome{Err: err}
			continue
		}
		out[id] = ports.OpenBatchOutcome{Result: ports.OpenBatchResult{Grades: grades, Model: model, PromptVersion: version}}
	}
	return out, nil
}
