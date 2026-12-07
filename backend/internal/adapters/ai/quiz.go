package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Quiz ao vivo gerado e editado por IA (SPEC-020 QZ-06, QZ-07).

// quizToolName é a ferramenta do quiz. Tem stream eager, como a das questões:
// cada pergunta fechada vira um aviso de progresso.
const quizToolName = "emitir_quiz"

type quizItemPayload struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Prompt     string   `json:"prompt"`
	Choices    []string `json:"choices"`
	Correct    *int     `json:"correct"`
	TimeLimit  int      `json:"time_limit"`
	ImageID    string   `json:"image_id"`
	SkillCodes []string `json:"skill_codes"`
}

type quizPayload struct {
	Title string            `json:"title"`
	Items []quizItemPayload `json:"items"`
}

func (p quizItemPayload) question() quiz.Question {
	correct := quiz.NoCorrect
	if p.Correct != nil {
		correct = *p.Correct
	}
	return quiz.Question{
		ID: p.ID, Type: quiz.QuestionType(p.Type), Prompt: p.Prompt, Choices: p.Choices,
		Correct: correct, TimeLimit: p.TimeLimit, ImageID: p.ImageID, SkillCodes: p.SkillCodes,
	}
}

func parseQuizPayload(raw json.RawMessage) (quizPayload, error) {
	var out quizPayload
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, lessonplan.AIInvalidOutput("a IA emitiu o quiz em formato inválido", err)
	}
	return out, nil
}

// validateGeneratedQuiz confere a geração: quantidade e, em cada pergunta,
// 4 alternativas e a correta numa posição que existe.
func validateGeneratedQuiz(p quizPayload, count int) error {
	if len(p.Items) != count {
		return lessonplan.AIInvalidOutput(fmt.Sprintf("a IA devolveu %d perguntas, eram %d", len(p.Items), count), nil)
	}
	for i, it := range p.Items {
		if it.Prompt == "" || len(it.Choices) != 4 || it.Correct == nil || *it.Correct < 0 || *it.Correct > 3 {
			return lessonplan.AIInvalidOutput(fmt.Sprintf("pergunta %d fora do formato", i+1), nil)
		}
	}
	return nil
}

// validateEditedQuiz confere a edição: estrutura de cada pergunta.
func validateEditedQuiz(p quizPayload) error {
	if len(p.Items) == 0 || len(p.Items) > quiz.MaxQuestions {
		return lessonplan.AIInvalidOutput(fmt.Sprintf("a IA devolveu %d perguntas", len(p.Items)), nil)
	}
	for i, it := range p.Items {
		switch quiz.QuestionType(it.Type) {
		case quiz.TypeQuiz:
			if len(it.Choices) < 2 || len(it.Choices) > 4 || it.Correct == nil || *it.Correct < 0 || *it.Correct >= len(it.Choices) {
				return lessonplan.AIInvalidOutput(fmt.Sprintf("pergunta %d fora do formato", i+1), nil)
			}
		case quiz.TypeTrueFalse:
			if it.Correct == nil || (*it.Correct != 0 && *it.Correct != 1) {
				return lessonplan.AIInvalidOutput(fmt.Sprintf("pergunta %d fora do formato", i+1), nil)
			}
		case quiz.TypePoll:
			if len(it.Choices) < 2 || len(it.Choices) > 4 {
				return lessonplan.AIInvalidOutput(fmt.Sprintf("pergunta %d fora do formato", i+1), nil)
			}
		default:
			return lessonplan.AIInvalidOutput(fmt.Sprintf("pergunta %d com tipo inválido", i+1), nil)
		}
	}
	return nil
}

func quizDraftFrom(p quizPayload) ports.QuizDraft {
	out := ports.QuizDraft{Title: p.Title, Questions: make([]quiz.Question, len(p.Items))}
	for i, it := range p.Items {
		out.Questions[i] = it.question()
	}
	return out
}

// GenerateQuiz escreve o quiz do briefing (QZ-06). Saída fora do formato tem
// uma nova tentativa que diz o que veio errado.
func (c *Claude) GenerateQuiz(ctx context.Context, in ports.QuizGeneration) (ports.QuizDraft, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	briefing, err := json.Marshal(in)
	if err != nil {
		return ports.QuizDraft{}, lessonplan.AIInvalidOutput("briefing do quiz inválido", err)
	}
	user := quoteUser("dados_do_professor", string(briefing))
	call := func(text string) (quizPayload, error) {
		blocks := []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(text)}
		if f := in.Reference; f != nil && len(f.Data) > 0 {
			encoded := base64.StdEncoding.EncodeToString(f.Data)
			if f.ContentType == "application/pdf" {
				blocks = append(blocks, anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: encoded}))
			} else {
				blocks = append(blocks, anthropic.NewImageBlockBase64(f.ContentType, encoded))
			}
		}
		raw, err := c.callToolBlocks(ctx, quizTask, blocks, quizToolName,
			"Emite o quiz estruturado. Use sempre esta ferramenta.", quizInputSchema())
		if err != nil {
			return quizPayload{}, err
		}
		return parseQuizPayload(raw)
	}
	p, err := call(user)
	if err != nil && !errors.Is(err, errMalformedToolJSON) && !isInvalidOutput(err) {
		return ports.QuizDraft{}, err
	}
	if err == nil {
		err = validateGeneratedQuiz(p, in.Count)
	}
	if err == nil {
		return quizDraftFrom(p), nil
	}
	lessonplan.ReportRetry(ctx)
	retry := user + "\n\nCorrija a emissão anterior. Regras rígidas:\n" +
		"- Devolva exatamente " + itoa(in.Count) + " itens em `items` (a anterior trouxe " + itoa(len(p.Items)) + ").\n" +
		"- Cada item: type \"quiz\", 4 choices e correct = posição da correta contando do zero (0 a 3), nunca o texto nem a letra."
	p, err = call(retry)
	if err != nil {
		return ports.QuizDraft{}, err
	}
	if err := validateGeneratedQuiz(p, in.Count); err != nil {
		return ports.QuizDraft{}, err
	}
	return quizDraftFrom(p), nil
}

// EditQuiz aplica o pedido do professor ao quiz inteiro (QZ-07).
func (c *Claude) EditQuiz(ctx context.Context, in ports.QuizEdit) (ports.QuizDraft, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	current, err := json.Marshal(struct {
		Title, Subject, Grade string
		Questions             []quiz.Question
	}{in.Title, in.Subject, in.Grade, in.Questions})
	if err != nil {
		return ports.QuizDraft{}, lessonplan.AIInvalidOutput("quiz inválido para edição", err)
	}
	user := quoteUser("quiz_atual", string(current)) + "\n\n" + quoteUser("pedido_do_professor", in.Instruction)
	call := func(text string) (quizPayload, error) {
		raw, err := c.callTool(ctx, quizEditTask, text, quizToolName,
			"Emite o quiz inteiro depois da mudança. Use sempre esta ferramenta.", quizInputSchema())
		if err != nil {
			return quizPayload{}, err
		}
		return parseQuizPayload(raw)
	}
	p, err := call(user)
	if err != nil && !errors.Is(err, errMalformedToolJSON) && !isInvalidOutput(err) {
		return ports.QuizDraft{}, err
	}
	if err == nil {
		err = validateEditedQuiz(p)
	}
	if err == nil {
		return quizDraftFrom(p), nil
	}
	lessonplan.ReportRetry(ctx)
	p, err = call(user + "\n\nCorrija a emissão anterior: devolva o quiz inteiro; em cada item, correct é a posição da correta contando do zero (-1 só em enquete), quiz com 2 a 4 choices, true_false com correct 0 ou 1.")
	if err != nil {
		return ports.QuizDraft{}, err
	}
	if err := validateEditedQuiz(p); err != nil {
		return ports.QuizDraft{}, err
	}
	return quizDraftFrom(p), nil
}

func isInvalidOutput(err error) bool {
	var e *lessonplan.Error
	return errors.As(err, &e) && e.Code == lessonplan.CodeAIInvalidOutput
}

func quizInputSchema() anthropic.ToolInputSchemaParam {
	stringList := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title": map[string]any{"type": "string"},
			"items": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":          map[string]any{"type": "string"},
						"type":        map[string]any{"type": "string", "enum": []string{"quiz", "true_false", "poll"}},
						"prompt":      map[string]any{"type": "string"},
						"choices":     stringList,
						"correct":     map[string]any{"type": "integer"},
						"time_limit":  map[string]any{"type": "integer"},
						"image_id":    map[string]any{"type": "string"},
						"skill_codes": stringList,
					},
					"required": []string{"type", "prompt", "choices", "correct"},
				},
			},
		},
		Required: []string{"title", "items"},
	}
}
