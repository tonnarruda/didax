package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"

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
func (c *Engine) GenerateQuiz(ctx context.Context, in ports.QuizGeneration) (ports.QuizDraft, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	briefing, err := json.Marshal(in)
	if err != nil {
		return ports.QuizDraft{}, lessonplan.AIInvalidOutput("briefing do quiz inválido", err)
	}
	user := quoteUser("dados_do_professor", string(briefing))
	call := func(text string) (quizPayload, error) {
		blocks := []llm.Part{llm.Text(text)}
		if f := in.Reference; f != nil && len(f.Data) > 0 {
			encoded := base64.StdEncoding.EncodeToString(f.Data)
			if f.ContentType == "application/pdf" {
				blocks = append(blocks, llm.PDF(encoded))
			} else {
				blocks = append(blocks, llm.Image(f.ContentType, encoded))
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
	missing := quizMissingSkills(p, in.AllowedSkills)
	if err == nil && len(missing) == 0 {
		return c.reviewQuizAnswers(ctx, quizDraftFrom(p)), nil
	}
	lessonplan.ReportRetry(ctx)
	retry := user + "\n\nCorrija a emissão anterior. Regras rígidas:\n" +
		"- Devolva exatamente " + itoa(in.Count) + " itens em `items` (a anterior trouxe " + itoa(len(p.Items)) + ").\n" +
		"- Cada item: type \"quiz\", 4 choices e correct = posição da correta contando do zero (0 a 3), nunca o texto nem a letra."
	if len(missing) > 0 {
		retry += "\n- skill_codes: toda pergunta precisa de ao menos um código copiado de `AllowedSkills`, o que ela de fato avalia. Faltou nas perguntas " + joinInts(missing) + "."
	}
	p, err = call(retry)
	if err != nil {
		return ports.QuizDraft{}, err
	}
	if err := validateGeneratedQuiz(p, in.Count); err != nil {
		return ports.QuizDraft{}, err
	}
	return c.reviewQuizAnswers(ctx, quizDraftFrom(p)), nil
}

// quizMissingSkills devolve as perguntas (a partir de 1) sem código da lista
// oficial quando a série trata do assunto (alguma habilidade relacionada);
// sem relacionada, nada falta (A-24, mesma regra de ports.MissingSkills).
func quizMissingSkills(p quizPayload, allowed []ports.SkillOption) []int {
	ok := map[string]bool{}
	related := false
	for _, s := range allowed {
		ok[strings.ToUpper(s.Code)] = true
		related = related || s.Related
	}
	if !related {
		return nil
	}
	var missing []int
	for i, it := range p.Items {
		found := false
		for _, c := range it.SkillCodes {
			if ok[strings.ToUpper(strings.TrimSpace(c))] {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, i+1)
		}
	}
	return missing
}

func joinInts(ns []int) string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = itoa(n)
	}
	return strings.Join(out, ", ")
}

// reviewQuizAnswers confere numa 2ª chamada a alternativa correta de cada
// pergunta. A geração marcou −10 para "−2 × (3 − 8)" (é 10) e deixou
// perguntas sem a resposta certa entre as alternativas, num quiz que a turma
// joga ao vivo (QA IA-PROFESSOR A-24). A revisão escreve primeiro a conta e
// depois o TEXTO da resposta certa; o Didax acha a alternativa pelo texto. Pedir
// a posição antes da conta fez o modelo cravar a posição errada mesmo com a
// conta certa. Resposta certa fora das alternativas: a marcada passa a ser o
// valor certo (se não duplicar outra). Enquete não tem correta. Se a revisão
// falhar, o quiz segue como veio.
func (c *Engine) reviewQuizAnswers(ctx context.Context, d ports.QuizDraft) ports.QuizDraft {
	type item struct {
		N       int      `json:"n"`
		Prompt  string   `json:"pergunta"`
		Choices []string `json:"alternativas"`
	}
	var items []item
	byN := map[int]int{}
	for i, q := range d.Questions {
		if q.Type == quiz.TypePoll || len(q.Choices) < 2 {
			continue
		}
		items = append(items, item{N: i + 1, Prompt: q.Prompt, Choices: q.Choices})
		byN[i+1] = i
	}
	if len(items) == 0 {
		return d
	}
	raw, _ := json.Marshal(items)
	// O enquadramento é o do professor conferindo o gabarito que preparou: o
	// texto anterior ("quiz jogado ao vivo", "corrige a turma inteira") foi
	// recusado pelo provedor em 3 de 3 chamadas, como pedido de cola.
	review := func() (json.RawMessage, error) {
		return c.callTool(ctx, quizAnswersTask, quoteUser("perguntas", string(raw)), "revisar_respostas",
			"Devolve a conferência do gabarito de cada pergunta. Use sempre esta ferramenta.", quizAnswersInputSchema())
	}
	payload, err := review()
	// A recusa dos classificadores não se repete a cada pedido: em 50 quizzes
	// de 20/12/2026, 20 revisões foram recusadas e o quiz saiu sem conferência.
	// Uma nova tentativa idêntica, só para a recusa.
	if errors.Is(err, llm.ErrRefused) {
		if c.log != nil {
			c.log.WarnContext(ctx, "ia: revisão das respostas do quiz recusada; tentando de novo", slog.String("error", err.Error()))
		}
		payload, err = review()
	}
	if err != nil {
		if c.log != nil {
			c.log.WarnContext(ctx, "ia: revisão das respostas do quiz falhou; segue como veio", slog.String("error", err.Error()))
		}
		return d
	}
	var out struct {
		Respostas []struct {
			N        int    `json:"n"`
			Conta    string `json:"conta"`
			Resposta string `json:"resposta"`
		} `json:"respostas"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return d
	}
	var fixed []string
	for _, r := range out.Respostas {
		i, ok := byN[r.N]
		if !ok || strings.TrimSpace(r.Resposta) == "" {
			continue
		}
		q := &d.Questions[i]
		at := matchChoice(q.Choices, r.Resposta)
		switch {
		case at == q.Correct:
			continue
		case at >= 0:
			fixed = append(fixed, itoa(r.N)+": marcada trocada ("+strings.TrimSpace(r.Conta)+")")
			q.Correct = at
		case q.Type == quiz.TypeQuiz && q.Correct >= 0 && q.Correct < len(q.Choices):
			// A certa não está entre as alternativas: a marcada vira o valor certo.
			q.Choices = append([]string(nil), q.Choices...)
			q.Choices[q.Correct] = strings.TrimSpace(r.Resposta)
			fixed = append(fixed, itoa(r.N)+": alternativa certa ausente, marcada vira "+strings.TrimSpace(r.Resposta)+" ("+strings.TrimSpace(r.Conta)+")")
		}
	}
	if c.log != nil {
		c.log.InfoContext(ctx, "ia: respostas do quiz revisadas", slog.Int("corrigidas", len(fixed)), slog.String("itens", strings.Join(fixed, " | ")))
	}
	return d
}

// matchChoice acha a alternativa igual à resposta, ignorando caixa, espaços,
// o sinal de menos tipográfico e a unidade ("5 °C" casa com "5"). -1 se não
// houver uma só.
func matchChoice(choices []string, answer string) int {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.NewReplacer("−", "-", "–", "-", " ", "", ",", ".", "°c", "", "°", "", ".", ".").Replace(s)
		return strings.TrimSuffix(s, ".")
	}
	want := norm(answer)
	found := -1
	for i, ch := range choices {
		if norm(ch) == want {
			if found >= 0 {
				return -1
			}
			found = i
		}
	}
	if found >= 0 {
		return found
	}
	// Prefixo numérico: "5" casa com "5 °C" ou "5 m".
	for i, ch := range choices {
		if c := norm(ch); strings.HasPrefix(c, want) && len(c) > len(want) && !strings.ContainsAny(c[len(want):len(want)+1], "0123456789") {
			if found >= 0 {
				return -1
			}
			found = i
		}
	}
	return found
}

func quizAnswersInputSchema() llm.Schema {
	return llm.Schema{
		Properties: map[string]any{
			"respostas": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"n":        map[string]any{"type": "integer", "description": "Número da pergunta, como veio"},
						"conta":    map[string]any{"type": "string", "description": "A conta ou a razão, passo a passo, antes da resposta"},
						"resposta": map[string]any{"type": "string", "description": "O texto da resposta certa, copiado da alternativa quando ela existir"},
					},
					// A ordem vale (orderedSchema): a conta vem antes da resposta.
					"required":             []string{"n", "conta", "resposta"},
					"additionalProperties": false,
				},
			},
		},
		Required:    []string{"respostas"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// EditQuiz aplica o pedido do professor ao quiz inteiro (QZ-07).
func (c *Engine) EditQuiz(ctx context.Context, in ports.QuizEdit) (ports.QuizDraft, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	current, err := json.Marshal(struct {
		Title, Subject, Grade string
		Questions             []quiz.Question
		AllowedSkills         []ports.SkillOption `json:",omitempty"`
	}{in.Title, in.Subject, in.Grade, in.Questions, in.AllowedSkills})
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
	missing := quizMissingSkills(p, in.AllowedSkills)
	if err == nil && len(missing) == 0 {
		return c.reviewQuizAnswers(ctx, quizDraftFrom(p)), nil
	}
	lessonplan.ReportRetry(ctx)
	retry := user + "\n\nCorrija a emissão anterior: devolva o quiz inteiro; em cada item, correct é a posição da correta contando do zero (-1 só em enquete), quiz com 2 a 4 choices, true_false com correct 0 ou 1."
	if len(missing) > 0 {
		retry += " skill_codes: toda pergunta precisa de ao menos um código copiado de `AllowedSkills`, o que ela de fato avalia; faltou nas perguntas " + joinInts(missing) + "."
	}
	p, err = call(retry)
	if err != nil {
		return ports.QuizDraft{}, err
	}
	if err := validateEditedQuiz(p); err != nil {
		return ports.QuizDraft{}, err
	}
	return c.reviewQuizAnswers(ctx, quizDraftFrom(p)), nil
}

func isInvalidOutput(err error) bool {
	var e *lessonplan.Error
	return errors.As(err, &e) && e.Code == lessonplan.CodeAIInvalidOutput
}

func quizInputSchema() llm.Schema {
	stringList := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	return llm.Schema{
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
