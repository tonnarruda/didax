package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func questionsJSON(prompts ...string) string {
	items := make([]map[string]any, 0, len(prompts))
	for _, p := range prompts {
		items = append(items, map[string]any{
			"prompt": p, "type": "open", "choices": []string{}, "answer": "Resposta esperada", "difficulty": "medium",
			"subject": "Matemática", "grade": "6º ano", "skill_codes": []string{}, "tags": []string{},
		})
	}
	b, _ := json.Marshal(map[string]any{"items": items})
	return string(b)
}

const (
	qA  = "Marina dividiu uma barra de chocolate em 4 partes iguais e comeu 2 delas. Que fração ela comeu?"
	qA2 = "Marina dividiu uma barra de chocolate em 12 partes iguais e comeu 6 delas. Que fração ela comeu?"
	qB  = "Em uma turma, 12 de 18 alunos levaram o lanche de casa. Escreva a fração simplificada."
	qC  = "Um tanque estava com 3/4 da capacidade. Escreva uma fração equivalente com denominador 8."
)

// QA IA-PROFESSOR A-20: questão repetida é trocada numa chamada que pede só a
// que falta e manda o que não repetir.
func TestGenerateQuestionsReplacesDuplicates(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) {
			streamToolUse(w, questionsToolName, questionsJSON(qA, qB, qA2), "tool_use")
		},
		func(w http.ResponseWriter) { streamToolUse(w, questionsToolName, questionsJSON(qC), "tool_use") },
	)
	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{
		Theme: "frações", Subject: "Matemática", Grade: "6º ano", Count: 3, Difficulty: "medium"})
	if err != nil {
		t.Fatal(err)
	}
	prompts := []string{got[0].Prompt, got[1].Prompt, got[2].Prompt}
	if prompts[0] != qA || prompts[1] != qB || prompts[2] != qC {
		t.Fatalf("questões = %q", prompts)
	}
	if len(*reqs) != 2 {
		t.Fatalf("chamadas = %d, quer 2", len(*reqs))
	}
	second, _ := json.Marshal((*reqs)[1].Messages)
	if !strings.Contains(string(second), "substitui 1") || !strings.Contains(string(second), "levaram o lanche") {
		t.Errorf("troca sem o pedido de 1 questão ou sem o que não repetir: %.300s", second)
	}
}

// Repetiu de novo nas trocas: erro, nunca questão repetida gravada.
func TestGenerateQuestionsGivesUpOnPersistentDuplicates(t *testing.T) {
	t.Parallel()
	dup := func(w http.ResponseWriter) { streamToolUse(w, questionsToolName, questionsJSON(qA2), "tool_use") }
	srv, _ := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, questionsToolName, questionsJSON(qA, qA2), "tool_use") },
		dup, dup,
	)
	c := testClaude(t, srv.URL, 0)
	_, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{
		Theme: "frações", Subject: "Matemática", Grade: "6º ano", Count: 2, Difficulty: "medium"})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("quer ai_invalid_output, veio %v", err)
	}
}

// Repetir uma questão do banco também conta.
func TestGenerateQuestionsAvoidsBank(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, questionsToolName, questionsJSON(qA2, qB), "tool_use") },
		func(w http.ResponseWriter) { streamToolUse(w, questionsToolName, questionsJSON(qC), "tool_use") },
	)
	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{
		Theme: "frações", Subject: "Matemática", Grade: "6º ano", Count: 2, Difficulty: "medium", Avoid: []string{qA}})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Prompt != qC || got[1].Prompt != qB || len(*reqs) != 2 {
		t.Fatalf("questões = %q, %q; chamadas %d", got[0].Prompt, got[1].Prompt, len(*reqs))
	}
}

// Uma discursiva a mais (o que a IA real fez com Avoid no contexto): a
// resposta é aproveitada, sem a sobra, respeitando os tipos pedidos.
func TestTrimSurplusKeepsRequestedTypes(t *testing.T) {
	t.Parallel()
	items := questionsInputs(t, qA, qB, qC, "Explique com suas palavras o que é uma fração equivalente.")
	in := ports.QuestionGeneration{Count: 3, Types: []ports.QuestionTypeCount{{Type: "open", Count: 3}}}
	if got := trimSurplus(items, in); len(got) != 3 || got[2].Prompt != qC {
		t.Fatalf("sobra = %d itens, último %q", len(got), got[len(got)-1].Prompt)
	}
	// Repetida sai antes de qualquer outra.
	withDup := questionsInputs(t, qA, qA2, qB)
	if got := trimSurplus(withDup, ports.QuestionGeneration{Count: 2}); got[0].Prompt != qA || got[1].Prompt != qB {
		t.Fatalf("tirou a errada: %q, %q", got[0].Prompt, got[1].Prompt)
	}
}

func questionsInputs(t *testing.T, prompts ...string) []question.Input {
	t.Helper()
	items, err := parseQuestionsPayload(json.RawMessage(questionsJSON(prompts...)), ports.QuestionGeneration{Subject: "Matemática", Grade: "6º ano"})
	if err != nil {
		t.Fatal(err)
	}
	return items
}
