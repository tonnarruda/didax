package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Consulta à BNCC no chat do Tuco. Sem ela, o modelo cita habilidades de
// memória e troca descrições e códigos. Com ela, o Tuco consulta o catálogo
// oficial (ferramenta consultar_bncc) antes de responder, e só então emite a
// resposta (emitir_chat_tuco). A checagem do serviço de chat continua por
// cima, como rede de segurança.

const (
	chatToolName   = "emitir_chat_tuco"
	lookupToolName = "consultar_bncc"
	// maxLookupRounds limita as idas ao catálogo; na rodada seguinte o Tuco
	// é obrigado a responder com o que já consultou.
	maxLookupRounds = 4
	lookupLimit     = 15
	listLimit       = 40 // termo vazio: lista o recorte inteiro de disciplina e ano
)

// SetBNCC liga a ferramenta de consulta ao catálogo no chat. Sem ela, o chat
// faz uma chamada só, como antes.
func (c *Claude) SetBNCC(s ports.BNCCSearcher) *Claude {
	c.bncc = s
	return c
}

func lookupInputSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"termo": map[string]any{
				"type":        "string",
				"description": "Palavras-chave do assunto (ex.: frações equivalentes) ou um código (ex.: EF05MA04). Vazio para listar todas as habilidades da disciplina e do ano.",
			},
			"disciplina": map[string]any{
				"type":        "string",
				"description": "Ex.: Matemática, Língua Portuguesa, Ciências. Vazio se o professor não disse.",
			},
			"ano": map[string]any{
				"type":        "string",
				"description": "Ex.: 5º ano, 9º ano, 1º ano EM. Vazio se o professor não disse.",
			},
		},
		Required:    []string{"termo", "disciplina", "ano"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

type lookupInput struct {
	Termo      string `json:"termo"`
	Disciplina string `json:"disciplina"`
	Ano        string `json:"ano"`
}

// chatWithLookup conduz a conversa com as duas ferramentas: o modelo consulta
// o catálogo quantas vezes precisar (até maxLookupRounds) e responde pela
// ferramenta de saída. Cada ida ao modelo é registrada no uso.
func (c *Claude) chatWithLookup(ctx context.Context, prompt string) (string, error) {
	model, effort, maxTokens := c.settingsFor(chatTask)
	emit := anthropic.ToolParam{
		Name:        chatToolName,
		Description: anthropic.String("Emite a resposta do Tuco ao professor. Use para responder, depois de consultar a BNCC quando for citar habilidades."),
		Strict:      anthropic.Bool(true),
		InputSchema: orderedSchema(chatInputSchema()),
	}
	lookup := anthropic.ToolParam{
		Name:        lookupToolName,
		Description: anthropic.String("Consulta o catálogo oficial de habilidades da BNCC. Use antes de citar qualquer habilidade: devolve código, ano, componente e o texto oficial."),
		Strict:      anthropic.Bool(true),
		InputSchema: orderedSchema(lookupInputSchema()),
	}
	tools := []anthropic.ToolUnionParam{{OfTool: &emit}, {OfTool: &lookup}}
	messages := []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))}

	for round := 0; ; round++ {
		choice := anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{}}
		last := round >= maxLookupRounds
		if last {
			choice = forcedChoice(model, chatToolName)
		}
		msg, err := c.streamTurn(ctx, turn{
			model: model, effort: effort, maxTokens: maxTokens, system: chatTask.system,
			messages: messages, tools: tools, choice: choice,
		})
		if err != nil {
			return "", err
		}

		var lookups []anthropic.ToolUseBlock
		var text strings.Builder
		for _, block := range msg.Content {
			switch b := block.AsAny().(type) {
			case anthropic.ToolUseBlock:
				switch b.Name {
				case chatToolName:
					return chatContent(json.RawMessage(b.JSON.Input.Raw()))
				case lookupToolName:
					lookups = append(lookups, b)
				}
			case anthropic.TextBlock:
				text.WriteString(b.Text)
			}
		}
		if len(lookups) == 0 {
			// Com tool_choice auto o modelo pode responder em texto puro.
			if s := strings.TrimSpace(text.String()); s != "" {
				return s, nil
			}
			return "", lessonplan.AIInvalidOutput("o modelo não emitiu a resposta", nil)
		}
		if last {
			return "", lessonplan.AIInvalidOutput("o modelo seguiu consultando a BNCC sem responder", nil)
		}

		// A mensagem do assistente volta inteira (inclusive blocos de
		// raciocínio), seguida de um tool_result para cada consulta.
		messages = append(messages, msg.ToParam())
		results := make([]anthropic.ContentBlockParamUnion, 0, len(lookups))
		for _, tu := range lookups {
			out, isErr := c.runLookup(ctx, json.RawMessage(tu.JSON.Input.Raw()))
			results = append(results, anthropic.NewToolResultBlock(tu.ID, out, isErr))
		}
		messages = append(messages, anthropic.NewUserMessage(results...))
	}
}

// runLookup executa uma consulta e devolve o texto do tool_result.
func (c *Claude) runLookup(ctx context.Context, raw json.RawMessage) (string, bool) {
	var in lookupInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return "Consulta inválida: envie termo, disciplina e ano (podem ser vazios).", true
	}
	limit := lookupLimit
	if strings.TrimSpace(in.Termo) == "" {
		limit = listLimit
	}
	skills := c.bncc.SearchSkills(in.Termo, "", in.Disciplina, in.Ano, limit)
	if c.log != nil {
		codes := make([]string, 0, len(skills))
		for _, s := range skills {
			codes = append(codes, s.Code)
		}
		c.log.InfoContext(ctx, "ia: consulta bncc",
			slog.String("termo", in.Termo), slog.String("disciplina", in.Disciplina), slog.String("ano", in.Ano),
			slog.Int("resultados", len(skills)), slog.String("codigos", strings.Join(codes, ",")))
	}
	if len(skills) == 0 {
		return "Nenhuma habilidade encontrada no catálogo oficial para essa consulta. Tente outras palavras, um código, ou deixe o termo vazio para listar a disciplina e o ano. Não cite habilidade que a consulta não devolveu.", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d habilidade(s) do catálogo oficial da BNCC:\n", len(skills))
	for _, s := range skills {
		scope := strings.Trim(strings.Join([]string{s.Component, s.Years}, " · "), " ·")
		fmt.Fprintf(&b, "- %s [%s]: %s\n", s.Code, scope, s.Description)
	}
	return strings.TrimRight(b.String(), "\n"), false
}

// chatContent lê o campo content da ferramenta de saída do chat.
func chatContent(raw json.RawMessage) (string, error) {
	var out struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", lessonplan.AIInvalidOutput("resposta de chat inválida", err)
	}
	if out.Content = strings.TrimSpace(out.Content); out.Content == "" {
		return "", lessonplan.AIInvalidOutput("resposta vazia", nil)
	}
	return out.Content, nil
}
