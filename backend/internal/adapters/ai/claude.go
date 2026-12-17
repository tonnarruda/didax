package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"golang.org/x/sync/errgroup"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Claude implementa ports.PlanAI sobre a API da Anthropic.
//
// A saída estruturada usa **strict tool use**: uma ferramenta cujo input_schema é
// o esquema do plano, com strict: true e tool_choice forçado (ou auto, nos
// modelos que rejeitam tool_choice forçado; ver rejectsForcedToolChoice). O tool_use.input
// chega validado contra o esquema, o que dispensa extrair JSON de dentro de prosa
// e tratar variações de formatação (plan.md D5).
type Claude struct {
	client    anthropic.Client
	model     anthropic.Model
	timeout   time.Duration
	effort    anthropic.OutputConfigEffort
	maxTokens int64
	usage     ports.AIUsageRecorder
	log       *slog.Logger
	bncc      ports.BNCCSearcher // consulta do chat ao catálogo; nil desliga
	debugDir  string             // AI_DEBUG_DIR: grava as chamadas do Letramento; vazio desliga
	// openBatchModel troca o modelo da correção por questão (P3); vazio usa o do prompt.
	openBatchModel string
}

// SetUsageRecorder liga a contagem de chamadas ao modelo por escola,
// funcionalidade e modelo (painel do backoffice, BO-15).
func (c *Claude) SetUsageRecorder(rec ports.AIUsageRecorder, log *slog.Logger) *Claude {
	c.usage, c.log = rec, log
	return c
}

// recordCall registra uma chamada ao modelo com os tokens consumidos e o custo
// estimado. A escola, o usuário e a funcionalidade vêm do contexto marcado
// pela rota HTTP. Falha aqui não derruba a geração: é medição, não cota.
func (c *Claude) recordCall(ctx context.Context, model string, u anthropic.Usage, ok bool, cutBytes int) {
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
	// Stream cortado antes do message_delta final: a API cobra a saída já
	// gerada, mas o uso que chegou só tem a do message_start. Estima pelo que
	// foi recebido para o saldo não ficar abaixo do real.
	partial := false
	if est := estimateOutputTokens(cutBytes); est > tokens.Output {
		tokens.Output, partial = est, true
	}
	cost, priced := usage.CostMicroUSD(model, tokens)
	if !priced && c.log != nil {
		c.log.WarnContext(ctx, "ia: modelo sem preço na tabela; custo não somado", slog.String("model", model))
	}
	call := ports.AICall{
		TenantID: origin.TenantID, UserID: origin.UserID, Feature: origin.Feature, Model: model,
		OK: ok, At: time.Now(), Tokens: tokens, CostMicroUSD: cost, Priced: priced, Partial: partial,
	}
	// WithoutCancel: a chamada pode ter falhado justamente por tempo esgotado.
	if err := c.usage.RecordAICall(context.WithoutCancel(ctx), call); err != nil && c.log != nil {
		c.log.WarnContext(ctx, "ia: contador de uso falhou", slog.String("error", err.Error()))
	}
}

// bytesPerOutputToken é a média conservadora de bytes por token de saída
// (JSON em português, UTF-8). Menor que a média real: na dúvida, o saldo
// estimado fica abaixo do real, nunca acima.
const bytesPerOutputToken = 3

// estimateOutputTokens converte os bytes recebidos no stream em tokens de saída.
func estimateOutputTokens(streamedBytes int) int64 {
	return int64((streamedBytes + bytesPerOutputToken - 1) / bytesPerOutputToken)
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
	// BaseURL sobrescreve o endpoint da Anthropic (testes com httptest).
	BaseURL string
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
	clientOpts := []option.RequestOption{option.WithAPIKey(opts.APIKey)}
	if opts.BaseURL != "" {
		clientOpts = append(clientOpts, option.WithBaseURL(opts.BaseURL))
	}
	return &Claude{
		client:    anthropic.NewClient(clientOpts...),
		model:     anthropic.Model(model),
		timeout:   timeout,
		effort:    effort,
		maxTokens: maxTokens,
	}
}

const toolName = "emitir_plano_de_aula"

// settingsFor aplica o cabeçalho do prompt sobre os valores globais.
func (c *Claude) settingsFor(task taskPrompt) (anthropic.Model, anthropic.OutputConfigEffort, int64) {
	model, effort, maxTokens := c.model, c.effort, c.maxTokens
	if task.model != "" {
		model = anthropic.Model(task.model)
	}
	if task.effort != "" {
		effort = anthropic.OutputConfigEffort(task.effort)
	}
	if task.maxTokens > 0 {
		maxTokens = int64(task.maxTokens)
	}
	return model, effort, maxTokens
}

// Generate produz um plano a partir do wizard — FR-02.
func (c *Claude) Generate(ctx context.Context, in lessonplan.WizardInput) (lessonplan.Generated, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	blocks := c.withBNCCScope(in, generateBlocks(in))
	if in.IsAnnual() {
		raw, err := c.callToolBlocks(ctx, planAnnualTask, blocks, annualToolName,
			"Emite o plano anual estruturado. Use sempre esta ferramenta.", annualInputSchema())
		if err != nil {
			return lessonplan.Generated{}, err
		}
		gen, err := parseAnnual(raw)
		if err == nil && invalidThemeTitle(gen.Title) {
			return lessonplan.Generated{}, errInvalidTheme()
		}
		if err == nil {
			// A estrutura do ano é a pedida, não a que o modelo escolher.
			gen.Content.Annual.PeriodKind = in.PeriodKind
			gen.Content.Annual.PeriodNumber = in.PeriodNumber
			gen.Content.Annual.LessonsPerWeek = in.LessonsPerWeek
		}
		return gen, err
	}

	payload, err := c.callToolBlocks(ctx, planGenerateTask, blocks, toolName,
		"Emite o plano de aula estruturado. Use sempre esta ferramenta.", planGenerateInputSchema())
	if err != nil {
		return lessonplan.Generated{}, err
	}

	var out toolPayload
	if err := json.Unmarshal(payload, &out); err != nil {
		return lessonplan.Generated{}, lessonplan.AIInvalidOutput("resposta não é o esquema esperado", err)
	}
	if invalidThemeTitle(out.Title) {
		return lessonplan.Generated{}, errInvalidTheme()
	}
	return lessonplan.Generated{
		Title:   strings.TrimSpace(out.Title),
		Content: out.toContent(),
	}, nil
}

// invalidThemeMarker é o título que o prompt manda emitir quando o assunto não
// é um tema de aula (uma instrução, um comando, texto sem conteúdo). Antes, a
// IA gerava um plano oco, com "Pendente: informe o recorte" nos campos, e
// cobrava 7 créditos (QA IA-PROFESSOR A-44, TC-27).
const invalidThemeMarker = "TEMA_INVALIDO"

func invalidThemeTitle(title string) bool {
	return strings.EqualFold(strings.TrimSpace(title), invalidThemeMarker)
}

// errInvalidTheme é erro de validação, não de saída da IA: não tem nova
// tentativa (o mesmo assunto daria o mesmo resultado) e a resposta de erro
// devolve o crédito.
func errInvalidTheme() error {
	return lessonplan.Invalid("O assunto informado não é um tema de aula: escreva o conteúdo que a aula vai trabalhar (por exemplo, frações equivalentes)",
		lessonplan.FieldError{Field: "theme", Reason: "not_a_topic"})
}

// Transform reescreve ou acrescenta conteúdo — FR-31, FR-32.
func (c *Claude) Transform(ctx context.Context, in lessonplan.TransformInput) (lessonplan.Transformed, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if in.Content.Annual != nil {
		return c.transformAnnual(ctx, in)
	}

	// Alvo numa seção: a IA devolve só ela, com esquema e limite de saída do
	// tamanho dela; o resto do plano vai só como contexto (QA IA-PROFESSOR
	// A-16). Plano inteiro: esquema completo e o limite do prompt.
	task, schema := planTransformTask, planInputSchema()
	if field, ok := sectionJSONField(in.Section); ok {
		schema = sectionSchema(field)
		task.maxTokens = sectionMaxTokens(in.Section)
	}
	payload, err := c.callTool(ctx, task, transformUserPrompt(in), toolName,
		"Emite o plano de aula estruturado. Use sempre esta ferramenta.", schema)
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
func (c *Claude) call(ctx context.Context, task taskPrompt, user string) (json.RawMessage, error) {
	return c.callTool(ctx, task, user, toolName, "Emite o plano de aula estruturado. Use sempre esta ferramenta.", planInputSchema())
}

func (c *Claude) callTool(ctx context.Context, task taskPrompt, user, name, description string, schema anthropic.ToolInputSchemaParam) (json.RawMessage, error) {
	return c.callToolBlocks(ctx, task, []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(user)}, name, description, schema)
}

func (c *Claude) callToolBlocks(ctx context.Context, task taskPrompt, blocks []anthropic.ContentBlockParamUnion, name, description string, schema anthropic.ToolInputSchemaParam) (out json.RawMessage, err error) {
	tool := anthropic.ToolParam{
		Name:        name,
		Description: anthropic.String(description),
		Strict:      anthropic.Bool(!task.loose),
		InputSchema: orderedSchema(schema),
	}
	if name == questionsToolName || name == quizToolName {
		// Sem isto a API segura o parâmetro "items" inteiro e manda todas as
		// questões de uma vez no fim: o progresso por questão pularia de 0 a N.
		// Com o stream eager a API não valida a entrada; parseQuestionsPayload
		// (json.Unmarshal estrito), validateGeneratedQuestions e a checagem de
		// max_tokens/recusa do streamTurn cobrem isso.
		tool.EagerInputStreaming = anthropic.Bool(true)
	}

	model, effort, maxTokens := c.settingsFor(task)
	msg, err := c.streamTurn(ctx, turn{
		model: model, effort: effort, maxTokens: maxTokens, system: task.system,
		messages: []anthropic.MessageParam{anthropic.NewUserMessage(blocks...)},
		tools:    []anthropic.ToolUnionParam{{OfTool: &tool}},
		choice:   forcedChoice(model, name),
	})
	if c.log != nil {
		// Uma linha por chamada: qual modelo respondeu, como parou e quanto
		// escreveu. Sem conteúdo do professor.
		c.log.InfoContext(ctx, "ia: chamada",
			slog.String("tarefa", task.name),
			slog.String("model", string(model)),
			slog.Bool("strict", !task.loose),
			slog.String("stop_reason", string(msg.StopReason)),
			slog.Int64("tokens_saida", msg.Usage.OutputTokens),
			slog.Bool("ok", err == nil),
		)
	}
	c.dumpCall(ctx, task, model, name, blocks, msg, err)
	if err != nil {
		return nil, err
	}

	for _, block := range msg.Content {
		if tu, ok := block.AsAny().(anthropic.ToolUseBlock); ok && tu.Name == name {
			return json.RawMessage(tu.JSON.Input.Raw()), nil
		}
	}
	return nil, lessonplan.AIInvalidOutput("o modelo não emitiu a saída estruturada", nil)
}

// turn é uma requisição ao modelo: uma ida e volta da conversa.
type turn struct {
	model     anthropic.Model
	effort    anthropic.OutputConfigEffort
	maxTokens int64
	system    string
	messages  []anthropic.MessageParam
	tools     []anthropic.ToolUnionParam
	choice    anthropic.ToolChoiceUnionParam
}

// forcedChoice obriga a ferramenta name, ou deixa auto nos modelos que
// rejeitam tool_choice forçado. No auto, uma chamada só: o Sonnet 5.5
// chamava a ferramenta uma vez por critério da rubrica, em paralelo, e só a
// primeira era lida ("faltou o critério estrutura"; 6 de 6 com esforço high,
// QA IA-PROFESSOR A-42).
func forcedChoice(model anthropic.Model, name string) anthropic.ToolChoiceUnionParam {
	if rejectsForcedToolChoice(string(model)) {
		return anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{DisableParallelToolUse: anthropic.Bool(true)}}
	}
	return anthropic.ToolChoiceUnionParam{OfTool: &anthropic.ToolChoiceToolParam{Name: name}}
}

// streamTurn faz uma requisição em streaming, registra o uso e devolve a
// mensagem completa. Recusa e truncamento viram erro antes de o conteúdo ser lido.
func (c *Claude) streamTurn(ctx context.Context, t turn) (msg anthropic.Message, err error) {
	// msg é retorno nomeado antes do defer: uma chamada que falha no meio do
	// stream já consumiu tokens (o message_start traz a entrada) e é cobrada.
	// streamed conta os bytes de conteúdo recebidos: se o stream cair antes do
	// message_delta, é a base da estimativa da saída cobrada.
	streamed := 0
	defer func() {
		// Com stop_reason o message_delta chegou e o uso é o final: nada a estimar.
		cut := 0
		if msg.StopReason == "" {
			cut = streamed
		}
		c.recordCall(ctx, string(t.model), msg.Usage, err == nil, cut)
	}()

	stream := c.client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     t.model,
		MaxTokens: t.maxTokens,
		// Cache de prompt (calibração de dez/2026): ferramentas e sistema são
		// iguais para todo professor; a partir da 2ª chamada da mesma tarefa
		// em 5 minutos, esse prefixo é cobrado a 10%. Abaixo do tamanho mínimo
		// de cache do modelo, a API ignora a marca sem erro.
		System:       []anthropic.TextBlockParam{{Text: t.system, CacheControl: anthropic.NewCacheControlEphemeralParam()}},
		Messages:     t.messages,
		Tools:        t.tools,
		ToolChoice:   t.choice,
		OutputConfig: anthropic.OutputConfigParam{Effort: t.effort},
	})

	// O SDK Go não tem GetFinalMessage: acumulamos os eventos. No caminho,
	// cada seção nova do JSON da ferramenta vira um aviso de progresso (P2.4).
	// Nas questões, a abertura de "items" avisa 0 (a 1ª questão está sendo
	// escrita) e cada item fechado avisa o total até ali.
	scan := keyScanner{
		onKey: func(key string) {
			lessonplan.ReportProgress(ctx, key)
			if key == "items" {
				lessonplan.ReportItems(ctx, 0)
			}
		},
		onItem: func(key string, done int) {
			if key == "items" {
				lessonplan.ReportItems(ctx, done)
			}
		},
	}
	// accErr guarda a falha do SDK ao montar o JSON da ferramenta. Com o
	// stream eager (sem validação da API) um JSON quebrado falha no
	// content_block_stop ou no message_stop. O stream segue até o fim para o
	// stop_reason chegar: JSON cortado por max_tokens é truncamento (repetir
	// o mesmo pedido corta de novo), não JSON malformado.
	var accErr error
	for stream.Next() {
		ev := stream.Current()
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
				scan.feed(dd.PartialJSON)
			case anthropic.TextDelta:
				streamed += len(dd.Text)
			case anthropic.ThinkingDelta:
				streamed += len(dd.Thinking)
			}
		}
	}
	if err = stream.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return msg, lessonplan.AIUnavailable(fmt.Errorf("tempo esgotado: %w", err))
		}
		return msg, lessonplan.AIUnavailable(err)
	}

	// Uma recusa dos classificadores volta como HTTP 200 com stop_reason
	// "refusal": é preciso checar antes de ler o conteúdo.
	if msg.StopReason == anthropic.StopReasonRefusal {
		return msg, lessonplan.AIInvalidOutput("a solicitação foi recusada pelo provedor", nil)
	}
	if msg.StopReason == anthropic.StopReasonMaxTokens {
		return msg, lessonplan.AIInvalidOutput("a resposta foi truncada por limite de tokens", errTruncated)
	}
	if accErr != nil {
		// Saída inválida do modelo, não indisponibilidade.
		return msg, lessonplan.AIInvalidOutput("a IA emitiu dados malformados", fmt.Errorf("acumular stream: %w: %w", errMalformedToolJSON, accErr))
	}
	return msg, nil
}

// ------------------------------------------------------------------ esquema --

// planInputSchema é o esquema do plano. additionalProperties: false é exigido por
// strict tool use e vai em ExtraFields, porque o tipo do SDK não tem esse campo.
func planInputSchema() anthropic.ToolInputSchemaParam { return planSchema(false) }

// planGenerateInputSchema é o esquema da geração: exige ao menos um objetivo,
// uma competência, uma habilidade e uma etapa. A transformação usa
// planInputSchema, sem mínimo, porque um plano feito à mão pode não ter BNCC e
// a IA não deve inventá-la para simplificar um texto.
func planGenerateInputSchema() anthropic.ToolInputSchemaParam { return planSchema(true) }

func planSchema(generation bool) anthropic.ToolInputSchemaParam {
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
	// O domínio recusa plano sem objetivo, competência, habilidade ou etapa
	// (lessonplan.Generated.Validate): com minItems a gramática do strict já
	// impede o esqueleto vazio (QA IA-PROFESSOR A-01).
	atLeastOne := func(schema map[string]any) map[string]any {
		if !generation {
			return schema
		}
		cp := make(map[string]any, len(schema)+1)
		for k, v := range schema {
			cp[k] = v
		}
		cp["minItems"] = 1
		return cp
	}

	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":        map[string]any{"type": "string", "description": "Título do plano de aula"},
			"summary":      map[string]any{"type": "string", "description": "Resumo em uma frase do que foi produzido ou alterado"},
			"objectives":   atLeastOne(stringList),
			"competencies": atLeastOne(refSchema),
			"skills":       atLeastOne(refSchema),
			"syllabus":     map[string]any{"type": "string"},
			"methodology":  map[string]any{"type": "string"},
			"stages": atLeastOne(map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name":             map[string]any{"type": "string"},
						"duration_minutes": map[string]any{"type": "integer"},
						"description":      map[string]any{"type": "string", "description": "O que acontece na etapa, em 1 a 3 frases"},
						"teacher_script":   map[string]any{"type": "string", "description": "O que o professor diz ou pergunta, com as falas entre aspas"},
						"student_action":   map[string]any{"type": "string", "description": "O que os alunos fazem nesta etapa"},
						"skills":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Códigos BNCC trabalhados nesta etapa, entre os do plano"},
					},
					"required":             []string{"name", "duration_minutes", "description", "teacher_script", "student_action", "skills"},
					"additionalProperties": false,
				},
			}),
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
	Name            string   `json:"name"`
	DurationMinutes int      `json:"duration_minutes"`
	Description     string   `json:"description"`
	TeacherScript   string   `json:"teacher_script"`
	StudentAction   string   `json:"student_action"`
	Skills          []string `json:"skills"`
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
				Description:   strings.TrimSpace(s.Description),
				TeacherScript: strings.TrimSpace(s.TeacherScript),
				StudentAction: strings.TrimSpace(s.StudentAction),
				Skills:        trimAll(s.Skills),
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

// errMalformedToolJSON marca o JSON da ferramenta que o SDK não conseguiu
// montar no fim do stream (só acontece com o stream eager).
var errMalformedToolJSON = errors.New("json da ferramenta malformado")

// errTruncated marca a resposta cortada por max_tokens. Não ganha nova
// tentativa: o mesmo pedido seria cortado de novo.
var errTruncated = errors.New("stop_reason max_tokens")

// questionsToolName é a ferramenta das questões, a única com stream eager.
const questionsToolName = "emitir_questoes"

// questionsBatchSize é o máximo de questões por chamada à IA. Um pedido
// maior vira lotes em paralelo: 50 questões numa chamada só passam dos 8192
// tokens de saída do prompt (truncamento visto em produção em 2026-12-08) e
// dos 120 s de AI_TIMEOUT. Dez cabem com folga nos dois, já com a nova
// tentativa do lote.
const questionsBatchSize = 10

// GenerateQuestions produz questões estruturadas a partir de um briefing.
// Até questionsBatchSize vai numa chamada; acima disso, em lotes paralelos
// que dividem a quantidade e a distribuição por tipo.
func (c *Claude) GenerateQuestions(ctx context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	items, err := c.generateQuestionsAll(ctx, in)
	if err != nil {
		return nil, err
	}
	if items, err = c.replaceOffDifficulty(ctx, in, items); err != nil {
		return nil, err
	}
	if items, err = c.replaceDuplicates(ctx, in, items); err != nil {
		return nil, err
	}
	// A posição do gabarito é do servidor: a IA tende a pôr a correta em A.
	question.BalanceAnswers(items, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	return items, nil
}

// generateQuestionsAll faz a chamada única ou os lotes paralelos.
func (c *Claude) generateQuestionsAll(ctx context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	batches := splitQuestionBatches(in, questionsBatchSize)
	if len(batches) == 1 {
		return c.generateQuestionsBatch(ctx, in, "")
	}
	results := make([][]question.Input, len(batches))
	g, gctx := errgroup.WithContext(ctx)
	ctxs := lessonplan.SplitItemProgress(gctx, len(batches))
	for i, batch := range batches {
		g.Go(func() error {
			// O contexto de cada lote herda o cancelamento do errgroup: o
			// primeiro lote que falha derruba os outros, sem gastar mais.
			items, err := c.generateQuestionsBatch(ctxs[i], batch, batchNote(i, len(batches), in.Count))
			results[i] = items
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	out := make([]question.Input, 0, in.Count)
	for _, items := range results {
		out = append(out, items...)
	}
	return out, nil
}

// replaceOffDifficulty troca as questões que, mesmo depois da nova tentativa,
// saíram com dificuldade fora da pedida: uma chamada pede só essas, nas
// dificuldades pedidas. Antes a geração aceitava e só registrava no log; a
// recuperação "começar mais fácil" (fáceis e médias) saía com uma difícil
// (QA IA-PROFESSOR A-35). Se a troca falhar, fica a geração como veio: a
// questão aparece com a dificuldade no cartão e o professor decide.
func (c *Claude) replaceOffDifficulty(ctx context.Context, in ports.QuestionGeneration, items []question.Input) ([]question.Input, error) {
	off := in.OutsideDifficulties(items)
	if len(off) == 0 {
		return items, nil
	}
	if c.log != nil {
		c.log.InfoContext(ctx, "ia: questões fora da dificuldade, pedindo troca", slog.Int("fora", len(off)))
	}
	req := replacementRequest(in, items, off)
	req.Difficulty, req.Difficulties = "", in.ResolvedDifficulties()
	quiet := lessonplan.WithItemProgress(lessonplan.WithProgress(ctx, nil), nil)
	repl, err := c.generateQuestionsBatch(quiet, req, offDifficultyNote(len(off)))
	if err != nil || len(repl) != len(off) || len(in.OutsideDifficulties(repl)) > 0 {
		if c.log != nil {
			c.log.WarnContext(ctx, "ia: troca por dificuldade não resolveu; questões ficam como vieram", slog.Int("fora", len(off)))
		}
		return items, nil
	}
	for k, idx := range off {
		items[idx] = repl[k]
	}
	return items, nil
}

func offDifficultyNote(n int) string {
	return "\n\nEste pedido substitui " + itoa(n) + " questão(ões) que saíram num nível de dificuldade que o professor não pediu. " +
		"Use só as dificuldades pedidas e escreva questões novas, sem repetir os enunciados de `Avoid`."
}

// maxDuplicateRounds limita as chamadas de troca de questões repetidas.
const maxDuplicateRounds = 2

// replaceDuplicates troca as questões que repetem outra desta geração ou uma
// do banco do professor (question.DuplicateIndexes): uma chamada pede só as
// que faltam, com o mesmo tipo e dificuldade, e a lista do que não repetir.
// Sem resolver em maxDuplicateRounds, devolve erro em vez de gravar questão
// repetida (QA IA-PROFESSOR A-20).
func (c *Claude) replaceDuplicates(ctx context.Context, in ports.QuestionGeneration, items []question.Input) ([]question.Input, error) {
	// As trocas não mexem na barra de progresso: as questões já contaram.
	quiet := lessonplan.WithItemProgress(lessonplan.WithProgress(ctx, nil), nil)
	for round := 0; round < maxDuplicateRounds; round++ {
		dups := question.DuplicateIndexes(items, in.Avoid)
		if len(dups) == 0 {
			return items, nil
		}
		if c.log != nil {
			c.log.InfoContext(ctx, "ia: questões repetidas, pedindo troca", slog.Int("repetidas", len(dups)), slog.Int("rodada", round+1))
		}
		repl, err := c.generateQuestionsBatch(quiet, replacementRequest(in, items, dups), duplicateNote(len(dups)))
		if err != nil {
			return nil, err
		}
		if len(repl) != len(dups) {
			return nil, lessonplan.AIInvalidOutput("troca de questões repetidas com quantidade divergente", nil)
		}
		for k, idx := range dups {
			items[idx] = repl[k]
		}
	}
	if len(question.DuplicateIndexes(items, in.Avoid)) > 0 {
		return nil, lessonplan.AIInvalidOutput("a IA repetiu questões", nil)
	}
	return items, nil
}

// replacementRequest é o pedido das questões que substituem as repetidas:
// mesmo briefing, só a quantidade, os tipos e as dificuldades delas, e Avoid
// com o banco mais tudo o que fica desta geração.
func replacementRequest(in ports.QuestionGeneration, items []question.Input, dups []int) ports.QuestionGeneration {
	req := in
	req.Count = len(dups)
	req.Plans = nil
	isDup := map[int]bool{}
	types := map[question.Type]int{}
	var order []question.Type
	diffs := map[question.Difficulty]bool{}
	req.Difficulties = nil
	for _, i := range dups {
		isDup[i] = true
		if types[items[i].Type] == 0 {
			order = append(order, items[i].Type)
		}
		types[items[i].Type]++
		if d := items[i].Difficulty; d != "" && !diffs[d] {
			diffs[d] = true
			req.Difficulties = append(req.Difficulties, d)
		}
	}
	req.Types = nil
	for _, t := range order {
		req.Types = append(req.Types, ports.QuestionTypeCount{Type: t, Count: types[t]})
	}
	if len(req.Difficulties) == 1 {
		req.Difficulty, req.Difficulties = req.Difficulties[0], nil
	}
	req.Avoid = append([]string(nil), in.Avoid...)
	for i, it := range items {
		if !isDup[i] {
			req.Avoid = append(req.Avoid, it.Prompt)
		}
	}
	return req
}

func duplicateNote(n int) string {
	return "\n\nEste pedido substitui " + itoa(n) + " questão(ões) que saíram repetidas. Escreva questões novas, " +
		"com outro cenário, outros personagens e outra situação: nenhuma pode repetir nem parafrasear os enunciados de `Avoid`."
}

// batchNote orienta um lote a não repetir os outros, gerados em paralelo com
// o mesmo briefing: cada lote fica com uma faixa do tema.
func batchNote(i, n, total int) string {
	return "\n\nEste pedido é o lote " + itoa(i+1) + " de " + itoa(n) + " de um pedido de " + itoa(total) +
		" questões; os outros lotes são gerados em paralelo com o mesmo briefing. Para não repetir questões, " +
		"divida o tema em " + itoa(n) + " partes, da mais básica à mais avançada, e faça as questões deste lote " +
		"sobre a parte " + itoa(i+1) + ", com contextos e números próprios."
}

// splitQuestionBatches divide o briefing em lotes de até size questões, com
// tamanhos próximos (23 → 8, 8, 7). A distribuição por tipo é intercalada
// antes do corte, para cada lote levar a mesma proporção de tipos do pedido.
func splitQuestionBatches(in ports.QuestionGeneration, size int) []ports.QuestionGeneration {
	if in.Count <= size {
		return []ports.QuestionGeneration{in}
	}
	n := (in.Count + size - 1) / size
	seq := interleaveTypes(in.Types, in.Count)
	out := make([]ports.QuestionGeneration, 0, n)
	start := 0
	for i := range n {
		end := start + in.Count/n
		if i < in.Count%n {
			end++
		}
		batch := in
		batch.Count = end - start
		batch.Plans = batchPlans(in.Plans, i, n)
		batch.Types = nil
		if seq != nil {
			counts := map[question.Type]int{}
			for _, t := range seq[start:end] {
				counts[t]++
			}
			for _, t := range in.Types {
				if counts[t.Type] > 0 {
					batch.Types = append(batch.Types, ports.QuestionTypeCount{Type: t.Type, Count: counts[t.Type]})
					counts[t.Type] = 0
				}
			}
		}
		out = append(out, batch)
		start = end
	}
	return out
}

// batchPlans reparte os planos de aula entre os lotes paralelos, para que
// "ao menos uma questão por plano" valha na prova inteira: com mais planos
// que lotes, cada lote fica com os planos i, i+n, i+2n…; com menos, todos os
// lotes recebem todos (cada lote é pequeno demais para dividir).
func batchPlans(plans []ports.PlanBrief, i, n int) []ports.PlanBrief {
	if len(plans) < n {
		return plans
	}
	var out []ports.PlanBrief
	for j := i; j < len(plans); j += n {
		out = append(out, plans[j])
	}
	return out
}

// interleaveTypes espalha os tipos pedidos numa sequência de total posições,
// cada tipo na sua proporção ao longo da sequência (mcq=40 open=10 vira um
// open a cada cinco). Sem distribuição (ou soma diferente de total) devolve nil.
func interleaveTypes(types []ports.QuestionTypeCount, total int) []question.Type {
	sum := 0
	for _, t := range types {
		sum += t.Count
	}
	if len(types) == 0 || sum != total {
		return nil
	}
	used := make([]int, len(types))
	seq := make([]question.Type, 0, total)
	for k := range total {
		best, bestGap := -1, 0.0
		for j, t := range types {
			if used[j] >= t.Count {
				continue
			}
			gap := float64((k+1)*t.Count)/float64(total) - float64(used[j])
			if best < 0 || gap > bestGap {
				best, bestGap = j, gap
			}
		}
		used[best]++
		seq = append(seq, types[best].Type)
	}
	return seq
}

// generateQuestionsBatch faz uma chamada de questões, com uma nova tentativa
// para saída fora do pedido. note vai ao fim da mensagem do professor nas duas
// tentativas (orientação do lote; vazio numa chamada única).
func (c *Claude) generateQuestionsBatch(ctx context.Context, in ports.QuestionGeneration, note string) ([]question.Input, error) {
	user, err := json.Marshal(in)
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("briefing de questões inválido", err)
	}
	payload, err := c.callTool(
		ctx,
		questionsTask,
		quoteUser("dados_do_professor", string(user))+note,
		questionsToolName,
		"Emite as questões estruturadas. Use sempre esta ferramenta.",
		questionsInputSchema(),
	)
	// JSON inválido na 1ª emissão (possível com o stream eager: o SDK falha
	// ao montar o bloco, ou o Unmarshal falha) segue para a nova tentativa,
	// como quantidade ou formato errado. Recusa, truncamento e rede param aqui.
	var items []question.Input
	verr := err
	if err != nil && !errors.Is(err, errMalformedToolJSON) {
		return nil, err
	}
	if err == nil {
		items, verr = parseQuestionsPayload(payload, in)
	}
	if verr == nil {
		verr = validateGeneratedQuestions(items, in.Count)
	}
	missing := in.MissingSkills(items)
	diffIssue := ""
	if len(items) == in.Count {
		diffIssue = in.DifficultyMismatch(items)
	}
	if verr == nil && len(missing) > 0 {
		verr = lessonplan.AIInvalidOutput("questões sem habilidade BNCC da lista", nil)
	}
	if verr == nil && diffIssue != "" {
		verr = lessonplan.AIInvalidOutput("dificuldades fora do pedido", nil)
	}
	if verr == nil {
		return items, nil
	}
	c.logQuestionsOff(ctx, 1, in, items, len(payload), verr)

	// Uma nova tentativa costuma resolver formatos inválidos (letra vs texto, V/F
	// em português). Ela diz o que veio errado: quantidade e distribuição.
	retryUser := quoteUser("dados_do_professor", string(user)) + note + "\n\nCorrija a emissão anterior. Regras rígidas:\n" +
		"- A emissão anterior trouxe " + itoa(len(items)) + " itens; devolva exatamente " + itoa(in.Count) + " itens, todos dentro de `items`.\n" +
		typesRule(in.Types) +
		"- true_false: answer deve ser exatamente \"true\" ou \"false\".\n" +
		"- mcq: answer deve ser o texto EXATO de uma das choices (nunca só a letra A/B/C/D).\n" +
		"- difficulty: easy, medium ou hard." +
		difficultyRule(in, diffIssue) +
		skillsRule(missing)
	lessonplan.ReportRetry(ctx)
	payload, err = c.callTool(
		ctx,
		questionsTask,
		retryUser,
		questionsToolName,
		"Emite as questões estruturadas. Use sempre esta ferramenta.",
		questionsInputSchema(),
	)
	if err != nil {
		return nil, err
	}
	items, err = parseQuestionsPayload(payload, in)
	if err != nil {
		return nil, err
	}
	// A segunda resposta também é conferida. Quantidade errada para aqui, com
	// log; formato de item segue para o serviço, que saneia e valida cada um.
	if verr := validateGeneratedQuestions(items, in.Count); verr != nil {
		c.logQuestionsOff(ctx, 2, in, items, len(payload), verr)
		if len(items) != in.Count {
			return nil, verr
		}
	}
	// Ainda sem habilidade depois da segunda tentativa: a prova sai assim
	// mesmo (refazer de novo custaria outra geração inteira) e a questão
	// aparece como "sem habilidade BNCC" para o professor completar.
	if still := in.MissingSkills(items); len(still) > 0 {
		c.logQuestionsOff(ctx, 2, in, items, len(payload),
			lessonplan.AIInvalidOutput("questões sem habilidade BNCC da lista", nil))
	}
	// Dificuldade ainda fora do pedido: mesma decisão, a prova sai e o
	// professor ajusta a dificuldade no cartão da questão.
	if len(items) == in.Count {
		if issue := in.DifficultyMismatch(items); issue != "" {
			c.logQuestionsOff(ctx, 2, in, items, len(payload),
				lessonplan.AIInvalidOutput("dificuldades fora do pedido: "+issue, nil))
		}
	}
	return items, nil
}

// difficultyRule repete a distribuição de dificuldade pedida e o que veio
// errado, quando veio.
func difficultyRule(in ports.QuestionGeneration, issue string) string {
	if issue == "" {
		return ""
	}
	want := in.ResolvedDifficulties()
	names := make([]string, 0, len(want))
	for _, d := range want {
		names = append(names, string(d))
	}
	return "\n- difficulty: use só " + strings.Join(names, ", ") + " e distribua as questões entre elas, " +
		"com ao menos uma de cada. Na emissão anterior: " + issue + "."
}

// skillsRule pede de novo a habilidade BNCC nas questões que vieram sem um
// código da lista oficial (AllowedSkills ou SkillCodes do professor).
func skillsRule(missing []int) string {
	if len(missing) == 0 {
		return ""
	}
	nums := make([]string, 0, len(missing))
	for _, n := range missing {
		nums = append(nums, itoa(n))
	}
	return "\n- skill_codes: toda questão precisa de ao menos um código copiado de `AllowedSkills` " +
		"(de `SkillCodes`, quando vier preenchido), o que a questão de fato avalia. Faltou nas questões " + strings.Join(nums, ", ") + "."
}

// typesRule repete a distribuição por tipo pedida, quando houver.
func typesRule(types []ports.QuestionTypeCount) string {
	if len(types) == 0 {
		return ""
	}
	return "- Distribuição exigida por tipo: " + typesSummary(types) + ".\n"
}

// typesSummary resume a distribuição por tipo: "mcq=5 open=3 true_false=2".
func typesSummary(types []ports.QuestionTypeCount) string {
	parts := make([]string, 0, len(types))
	for _, t := range types {
		parts = append(parts, string(t.Type)+"="+itoa(t.Count))
	}
	return strings.Join(parts, " ")
}

// logQuestionsOff registra uma emissão de questões fora do pedido. Sem o
// conteúdo (enunciados e tema são do professor): só quantidades, tipos e tamanho,
// o bastante para saber se o modelo devolveu menos itens, outra distribuição
// ou itens em formato inválido.
func (c *Claude) logQuestionsOff(ctx context.Context, attempt int, in ports.QuestionGeneration, items []question.Input, payloadBytes int, verr error) {
	if c.log == nil {
		return
	}
	got := map[question.Type]int{}
	for _, item := range items {
		got[item.Type]++
	}
	gotTypes := make([]ports.QuestionTypeCount, 0, len(got))
	for _, t := range []question.Type{question.TypeMCQ, question.TypeOpen, question.TypeTrueFalse} {
		if got[t] > 0 {
			gotTypes = append(gotTypes, ports.QuestionTypeCount{Type: t, Count: got[t]})
		}
	}
	c.log.WarnContext(ctx, "ia: questões fora do pedido",
		slog.Int("tentativa", attempt),
		slog.Int("pedidas", in.Count),
		slog.Int("recebidas", len(items)),
		slog.String("tipos_pedidos", typesSummary(in.Types)),
		slog.String("tipos_recebidos", typesSummary(gotTypes)),
		slog.Int("bytes_resposta", payloadBytes),
		slog.Int("tema_chars", len([]rune(in.Theme))),
		slog.String("motivo", verr.Error()),
	)
}

func parseQuestionsPayload(payload json.RawMessage, in ports.QuestionGeneration) ([]question.Input, error) {
	var out struct {
		Items []struct {
			Prompt     string              `json:"prompt"`
			Type       question.Type       `json:"type"`
			Choices    []string            `json:"choices"`
			Answer     string              `json:"answer"`
			Difficulty question.Difficulty `json:"difficulty"`
			Subject    string              `json:"subject"`
			Grade      string              `json:"grade"`
			SkillCodes []string            `json:"skill_codes"`
			Tags       []string            `json:"tags"`
		} `json:"items"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return nil, lessonplan.AIInvalidOutput("resposta de questões inválida", err)
	}
	defaults := question.Input{
		Subject: in.Subject, Grade: in.Grade, Difficulty: in.ResolvedDifficulties()[0],
	}
	items := make([]question.Input, 0, len(out.Items))
	for _, item := range out.Items {
		raw := question.Input{
			Prompt: strings.TrimSpace(item.Prompt), Type: item.Type, Choices: trimAll(item.Choices),
			Answer: strings.TrimSpace(item.Answer), Difficulty: item.Difficulty,
			Subject: strings.TrimSpace(item.Subject), Grade: strings.TrimSpace(item.Grade),
			SkillCodes: trimAll(item.SkillCodes), Tags: trimAll(item.Tags),
		}
		items = append(items, question.SanitizeAI(raw, defaults))
	}
	return trimSurplus(items, in), nil
}

// trimSurplus aproveita a resposta que veio com questões a mais: com a lista
// Avoid no contexto, a IA às vezes escreve uma a mais, e a resposta inteira
// era recusada (QA IA-PROFESSOR A-20). Tira primeiro as repetidas (entre si
// ou do Avoid), depois as que passam da quantidade pedida por tipo, por fim o
// excesso do fim. Com menos questões que o pedido, nada muda: a validação
// recusa e pede de novo.
func trimSurplus(items []question.Input, in ports.QuestionGeneration) []question.Input {
	if in.Count <= 0 || len(items) <= in.Count {
		return items
	}
	drop := map[int]bool{}
	surplus := len(items) - in.Count
	dups := question.DuplicateIndexes(items, in.Avoid)
	for k := len(dups) - 1; k >= 0 && surplus > 0; k-- {
		drop[dups[k]] = true
		surplus--
	}
	if surplus > 0 && len(in.Types) > 0 {
		want := map[question.Type]int{}
		for _, t := range in.Types {
			want[t.Type] += t.Count
		}
		have := map[question.Type]int{}
		for i, it := range items {
			if !drop[i] {
				have[it.Type]++
			}
		}
		for i := len(items) - 1; i >= 0 && surplus > 0; i-- {
			if !drop[i] && have[items[i].Type] > want[items[i].Type] {
				drop[i] = true
				have[items[i].Type]--
				surplus--
			}
		}
	}
	out := make([]question.Input, 0, in.Count)
	for i, it := range items {
		if !drop[i] && len(out) < in.Count {
			out = append(out, it)
		}
	}
	return out
}

func validateGeneratedQuestions(items []question.Input, count int) error {
	if len(items) != count {
		return lessonplan.AIInvalidOutput("quantidade de questões divergente", nil)
	}
	for _, item := range items {
		if err := question.ValidateInput(item); err != nil {
			return err
		}
	}
	return nil
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// GenerateMaterials produz um material didático estruturado.
func (c *Claude) GenerateMaterials(ctx context.Context, in ports.MaterialGeneration) (material.Input, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	user, err := json.Marshal(in)
	if err != nil {
		return material.Input{}, lessonplan.AIInvalidOutput("briefing de material inválido", err)
	}
	payload, err := c.callTool(
		ctx,
		materialsTask,
		quoteUser("dados_do_professor", string(user)),
		"emitir_material",
		"Emite o material didático estruturado. Use sempre esta ferramenta.",
		materialInputSchema(),
	)
	if err != nil {
		return material.Input{}, err
	}
	var out struct {
		Title   string        `json:"title"`
		Type    material.Type `json:"type"`
		Subject string        `json:"subject"`
		Grade   string        `json:"grade"`
		Outline []string      `json:"outline"`
		Body    string        `json:"body"`
		Slides  []struct {
			Layout  material.Layout `json:"layout"`
			Kicker  string          `json:"kicker"`
			Title   string          `json:"title"`
			Bullets []string        `json:"bullets"`
			Items   []struct {
				Label string `json:"label"`
				Text  string `json:"text"`
			} `json:"items"`
			Quote  string `json:"quote"`
			Source string `json:"source"`
			Answer int    `json:"answer"`
			Notes  string `json:"notes"`
		} `json:"slides"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return material.Input{}, lessonplan.AIInvalidOutput("resposta de material inválida", err)
	}
	result := material.Input{
		Title: strings.TrimSpace(out.Title), Type: out.Type, Subject: strings.TrimSpace(out.Subject),
		Grade: strings.TrimSpace(out.Grade), Outline: trimAll(out.Outline), Body: strings.TrimSpace(out.Body),
	}
	// Só material de slides guarda a lista (MAT-S1); o body vem dela no domínio.
	if out.Type == material.TypeSlides {
		for _, s := range out.Slides {
			slide := material.Slide{Layout: s.Layout, Kicker: s.Kicker, Title: s.Title, Bullets: s.Bullets, Quote: s.Quote, Source: s.Source, Answer: s.Answer, Notes: s.Notes}
			for _, item := range s.Items {
				slide.Items = append(slide.Items, material.SlideItem{Label: item.Label, Text: item.Text})
			}
			result.Slides = append(result.Slides, slide)
		}
		if len(result.Slides) == 0 {
			return material.Input{}, lessonplan.AIInvalidOutput("material de slides sem slides", nil)
		}
	}
	if body, ok := c.reviewAnswerKey(ctx, result.Body); ok {
		result.Body = body
	}
	return result, nil
}

// answerKeyMarker abre o gabarito no body da folha de atividades (materiais.md).
const answerKeyMarker = "GABARITO DO PROFESSOR"

// answerKeyRe acha o marcador sem diferenciar maiúsculas; aceita "GABARITO"
// sozinho em início de linha (a IA às vezes escreve "GABARITO (para o
// professor)").
var answerKeyRe = regexp.MustCompile(`(?im)^[\s\-–—=*#]*gabarito( do professor)?`)

// reviewAnswerKey confere o gabarito da folha numa 2ª chamada: a IA resolve
// cada atividade de novo, sem olhar o gabarito, e devolve o gabarito certo,
// que substitui o original. A 1ª chamada deixou resposta errada com remendo no
// texto e conclusão contraditória (QA IA-PROFESSOR A-23). Sem gabarito no
// body, ou se a revisão falhar, o material segue como veio: a revisão melhora,
// não bloqueia (o professor é cobrado uma vez, pela rota).
func (c *Claude) reviewAnswerKey(ctx context.Context, body string) (string, bool) {
	loc := answerKeyRe.FindStringIndex(body)
	if loc == nil {
		return "", false
	}
	activities := strings.TrimSpace(body[:loc[0]])
	key := strings.TrimSpace(body[loc[1]:])
	// Sobra da linha do marcador (ex.: " (não entregar aos alunos)") fica fora.
	if nl := strings.IndexByte(key, '\n'); nl >= 0 && nl < 80 && !strings.ContainsAny(key[:nl], "0123456789") {
		key = strings.TrimSpace(key[nl+1:])
	}
	if activities == "" || key == "" {
		return "", false
	}
	user := quoteUser("atividades", activities) + "\n\n" + quoteUser("gabarito", key)
	payload, err := c.callTool(ctx, answerKeyTask, user, "revisar_gabarito",
		"Devolve o gabarito revisado. Use sempre esta ferramenta.", answerKeyInputSchema())
	if err != nil {
		if c.log != nil {
			c.log.WarnContext(ctx, "ia: revisão do gabarito falhou; material segue como veio", slog.String("error", err.Error()))
		}
		return "", false
	}
	var out struct {
		Gabarito  string   `json:"gabarito"`
		Correcoes []string `json:"correcoes"`
	}
	if err := json.Unmarshal(payload, &out); err != nil || strings.TrimSpace(out.Gabarito) == "" {
		return "", false
	}
	if c.log != nil {
		c.log.InfoContext(ctx, "ia: gabarito revisado", slog.Int("correcoes", len(out.Correcoes)),
			slog.String("itens", strings.Join(out.Correcoes, " | ")))
	}
	return activities + "\n\n" + answerKeyMarker + "\n" + strings.TrimSpace(out.Gabarito), true
}

func answerKeyInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"gabarito":  map[string]any{"type": "string", "description": "Gabarito completo e certo, uma linha por atividade"},
			"correcoes": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Uma frase por item corrigido"},
		},
		Required:    []string{"gabarito", "correcoes"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// SuggestFeedback produz uma sugestão estruturada de feedback.
func (c *Claude) SuggestFeedback(ctx context.Context, in ports.FeedbackInput) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	user, err := json.Marshal(feedbackBriefing(in))
	if err != nil {
		return "", lessonplan.AIInvalidOutput("dados de feedback inválidos", err)
	}
	payload, err := c.callTool(
		ctx,
		feedbackTask,
		quoteUser("dados_do_professor", string(user)),
		"emitir_feedback",
		"Emite a sugestão de feedback. Use sempre esta ferramenta.",
		feedbackInputSchema(),
	)
	if err != nil {
		return "", err
	}
	var out struct {
		Feedback string `json:"feedback"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return "", lessonplan.AIInvalidOutput("resposta de feedback inválida", err)
	}
	if out.Feedback = strings.TrimSpace(out.Feedback); out.Feedback == "" {
		return "", lessonplan.AIInvalidOutput("feedback vazio", nil)
	}
	return out.Feedback, nil
}

// Chat responde como o Tuco, o mesmo assistente dos planos.
func (c *Claude) Chat(ctx context.Context, in ports.ChatInput) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	user, err := json.Marshal(in.Messages)
	if err != nil {
		return "", lessonplan.AIInvalidOutput("histórico de conversa inválido", err)
	}
	prompt := quoteUser("mensagem_do_usuario", string(user))
	if strings.TrimSpace(in.PlanContext) != "" {
		// P3.4: o plano aberto vem antes da conversa, como material.
		prompt = quoteUser("plano_aberto", in.PlanContext) + "\n\n" + prompt
	}
	if c.bncc != nil {
		return c.chatWithLookup(ctx, prompt)
	}
	payload, err := c.callTool(
		ctx,
		chatTask,
		prompt,
		"emitir_chat_tuco",
		"Emite a resposta do Tuco. Use sempre esta ferramenta.",
		chatInputSchema(),
	)
	if err != nil {
		return "", err
	}
	var out struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return "", lessonplan.AIInvalidOutput("resposta de chat inválida", err)
	}
	if out.Content = strings.TrimSpace(out.Content); out.Content == "" {
		return "", lessonplan.AIInvalidOutput("resposta vazia", nil)
	}
	return out.Content, nil
}

// GradeFromScan lê as respostas de um scan (foto/PDF) e pontua as questões
// abertas. A nota é calculada pelo serviço (correction.ScoreItems).
func (c *Claude) GradeFromScan(ctx context.Context, in ports.ScanGradeInput) (ports.ScanGradeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if len(in.Data) == 0 {
		return ports.ScanGradeResult{}, lessonplan.Invalid("arquivo de scan vazio", lessonplan.FieldError{Field: "file", Reason: "required"})
	}
	// A leitura só lê (calibração de dez/2026): sem gabarito nem pesos no
	// briefing, para não induzir a leitura e não pagar por tokens que ela não
	// usa. As discursivas são corrigidas por texto (GradeOpenAnswers).
	type readItem struct {
		Prompt  string
		Type    string
		Choices []string `json:",omitempty"`
	}
	items := make([]readItem, 0, len(in.Items))
	for _, it := range in.Items {
		items = append(items, readItem{Prompt: it.Prompt, Type: it.Type, Choices: it.Choices})
	}
	briefing, err := json.Marshal(struct {
		StudentName string     `json:"student_name"`
		Title       string     `json:"title"`
		Subject     string     `json:"subject"`
		Grade       string     `json:"grade"`
		Items       []readItem `json:"items"`
	}{in.StudentName, in.Title, in.Subject, in.Grade, items})
	if err != nil {
		return ports.ScanGradeResult{}, lessonplan.AIInvalidOutput("briefing de scan inválido", err)
	}

	blocks := []anthropic.ContentBlockParamUnion{
		anthropic.NewTextBlock(scanGradeUserPrompt(string(briefing))),
	}
	encoded := base64.StdEncoding.EncodeToString(in.Data)
	ct := strings.ToLower(strings.TrimSpace(in.ContentType))
	switch {
	case ct == "application/pdf" || strings.HasSuffix(strings.ToLower(in.Filename), ".pdf"):
		blocks = append(blocks, anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: encoded}))
	case strings.HasPrefix(ct, "image/"):
		blocks = append(blocks, anthropic.NewImageBlockBase64(ct, encoded))
	default:
		return ports.ScanGradeResult{}, lessonplan.Invalid("tipo de arquivo não suportado", lessonplan.FieldError{Field: "content_type", Reason: "invalid"})
	}

	payload, err := c.callToolBlocks(
		ctx, scanGradeTask, blocks,
		"emitir_correcao_scan",
		"Emite a correção estruturada do scan. Use sempre esta ferramenta.",
		scanGradeInputSchema(),
	)
	if err != nil {
		return ports.ScanGradeResult{}, err
	}
	var out struct {
		Answers []struct {
			ItemIndex int    `json:"item_index"`
			Text      string `json:"text"`
		} `json:"answers"`
		OpenPoints []struct {
			ItemIndex int     `json:"item_index"`
			Points    float64 `json:"points"`
		} `json:"open_points"`
		Feedback string `json:"feedback"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return ports.ScanGradeResult{}, lessonplan.AIInvalidOutput("resposta de correção por scan inválida", err)
	}
	answers := make([]correction.Answer, 0, len(out.Answers))
	for _, a := range out.Answers {
		answers = append(answers, correction.Answer{ItemIndex: a.ItemIndex, Text: strings.TrimSpace(a.Text)})
	}
	// Só os pontos das abertas vêm da IA; o serviço limita cada um ao peso
	// da questão e calcula a nota (correction.ScoreItems).
	open := make(map[int]float64, len(out.OpenPoints))
	for _, p := range out.OpenPoints {
		if p.Points < 0 {
			return ports.ScanGradeResult{}, lessonplan.AIInvalidOutput("pontuação negativa em questão aberta", nil)
		}
		open[p.ItemIndex] = p.Points
	}
	return ports.ScanGradeResult{Answers: answers, OpenPoints: open, Feedback: strings.TrimSpace(out.Feedback)}, nil
}

// GradeOpenAnswers pontua as discursivas respondidas online. A nota é
// calculada pelo serviço (correction.ScoreWithOpen).
func (c *Claude) GradeOpenAnswers(ctx context.Context, in ports.OpenGradeInput) (ports.OpenGradeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if len(in.Items) == 0 {
		return ports.OpenGradeResult{OpenPoints: map[int]float64{}}, nil
	}
	type item struct {
		ItemIndex     int     `json:"item_index"`
		Prompt        string  `json:"prompt"`
		Answer        string  `json:"answer"`
		Points        float64 `json:"points"`
		StudentAnswer string  `json:"student_answer"`
	}
	items := make([]item, 0, len(in.Items))
	for _, it := range in.Items {
		items = append(items, item{it.ItemIndex, it.Prompt, it.Answer, it.Points, it.StudentAnswer})
	}
	briefing, err := json.Marshal(struct {
		Title   string `json:"title"`
		Subject string `json:"subject"`
		Grade   string `json:"grade"`
		Items   []item `json:"items"`
	}{in.Title, in.Subject, in.Grade, items})
	if err != nil {
		return ports.OpenGradeResult{}, lessonplan.AIInvalidOutput("briefing de discursivas inválido", err)
	}
	payload, err := c.callTool(
		ctx, openGradeTask, openGradeUserPrompt(string(briefing)),
		"emitir_correcao_aberta",
		"Emite a pontuação das questões discursivas. Use sempre esta ferramenta.",
		openGradeInputSchema(),
	)
	if err != nil {
		return ports.OpenGradeResult{}, err
	}
	var out struct {
		OpenPoints []struct {
			ItemIndex int     `json:"item_index"`
			Points    float64 `json:"points"`
			Comment   string  `json:"comment"`
		} `json:"open_points"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return ports.OpenGradeResult{}, lessonplan.AIInvalidOutput("resposta de correção das discursivas inválida", err)
	}
	// O serviço só aceita índices que mandou e limita cada valor ao peso.
	open := make(map[int]float64, len(out.OpenPoints))
	comments := make(map[int]string, len(out.OpenPoints))
	for _, p := range out.OpenPoints {
		if p.Points < 0 {
			return ports.OpenGradeResult{}, lessonplan.AIInvalidOutput("pontuação negativa em questão discursiva", nil)
		}
		open[p.ItemIndex] = p.Points
		if c := strings.Join(strings.Fields(p.Comment), " "); c != "" {
			comments[p.ItemIndex] = c
		}
	}
	return ports.OpenGradeResult{OpenPoints: open, Comments: comments}, nil
}

func openGradeInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"open_points": map[string]any{
				"type":        "array",
				"description": "Um registro por questão do briefing, com o item_index recebido, os pontos entre 0 e points e o comentário (vazio se a pontuação for a máxima).",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"item_index": map[string]any{"type": "integer"},
						"pede":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "O que o ENUNCIADO pede, de 1 a 3 itens, tirados do enunciado (não do gabarito)"},
						"analise":    map[string]any{"type": "string", "description": "Se a resposta atende a cada item de pede, antes de pontuar"},
						"points":     map[string]any{"type": "number"},
						"comment":    map[string]any{"type": "string"},
					},
					// A ordem vale (orderedSchema): o que o enunciado pede e a
					// análise vêm antes dos pontos (QA IA-PROFESSOR A-30).
					"required":             []string{"item_index", "pede", "analise", "points", "comment"},
					"additionalProperties": false,
				},
			},
		},
		Required:    []string{"open_points"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func scanGradeInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"answers": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"item_index": map[string]any{"type": "integer"},
						"text":       map[string]any{"type": "string"},
					},
					"required":             []string{"item_index", "text"},
					"additionalProperties": false,
				},
			},
			"feedback": map[string]any{"type": "string", "description": "Só os itens ilegíveis ou ambíguos, como \"questão N\"; vazio se não houver"},
		},
		Required:    []string{"answers", "feedback"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func questionsInputSchema() anthropic.ToolInputSchemaParam {
	stringList := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"items": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"prompt":      map[string]any{"type": "string"},
						"type":        map[string]any{"type": "string", "enum": []string{"mcq", "open", "true_false"}},
						"choices":     stringList,
						"answer":      map[string]any{"type": "string"},
						"difficulty":  map[string]any{"type": "string", "enum": []string{"easy", "medium", "hard"}},
						"subject":     map[string]any{"type": "string"},
						"grade":       map[string]any{"type": "string"},
						"skill_codes": stringList,
						"tags":        stringList,
					},
					"required": []string{
						"prompt", "type", "choices", "answer", "difficulty", "subject", "grade", "skill_codes", "tags",
					},
					"additionalProperties": false,
				},
			},
		},
		Required:    []string{"items"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func materialInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":   map[string]any{"type": "string"},
			"type":    map[string]any{"type": "string", "enum": []string{"slides", "worksheet", "other"}},
			"subject": map[string]any{"type": "string"},
			"grade":   map[string]any{"type": "string"},
			"outline": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"body":    map[string]any{"type": "string"},
			"slides": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"layout":  map[string]any{"type": "string", "enum": []string{"cover", "bullets", "cards", "compare", "quote", "quiz"}},
						"kicker":  map[string]any{"type": "string"},
						"title":   map[string]any{"type": "string"},
						"bullets": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						"items": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"label": map[string]any{"type": "string"},
									"text":  map[string]any{"type": "string"},
								},
								"required":             []string{"label", "text"},
								"additionalProperties": false,
							},
						},
						"quote":  map[string]any{"type": "string"},
						"source": map[string]any{"type": "string"},
						"answer": map[string]any{"type": "integer"},
						"notes":  map[string]any{"type": "string"},
					},
					"required":             []string{"layout", "kicker", "title", "bullets", "items", "quote", "source", "answer", "notes"},
					"additionalProperties": false,
				},
			},
		},
		Required:    []string{"title", "type", "subject", "grade", "outline", "body", "slides"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func feedbackInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"feedback": map[string]any{"type": "string"},
		},
		Required:    []string{"feedback"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func chatInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"content": map[string]any{"type": "string"},
		},
		Required:    []string{"content"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}
