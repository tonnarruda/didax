package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// questionsWithDiff monta a emissão com a dificuldade de cada questão.
func questionsWithDiff(pairs ...string) string {
	items := []map[string]any{}
	for i := 0; i+1 < len(pairs); i += 2 {
		items = append(items, map[string]any{
			"prompt": pairs[i], "type": "open", "choices": []string{}, "answer": "Resposta esperada", "difficulty": pairs[i+1],
			"subject": "Matemática", "grade": "6º ano", "skill_codes": []string{}, "tags": []string{},
		})
	}
	b, _ := json.Marshal(map[string]any{"items": items})
	return string(b)
}

// QA IA-PROFESSOR A-35: recuperação "começar mais fácil" pede fáceis e
// médias; a questão difícil que sobra da nova tentativa é trocada.
func TestGenerateQuestionsReplacesOffDifficulty(t *testing.T) {
	t.Parallel()
	bad := func(w http.ResponseWriter) {
		streamToolUse(w, questionsToolName, questionsWithDiff(qA, "easy", qB, "medium", qC, "hard"), "tool_use")
	}
	const qD = "Lucas leu 2/5 de um livro de 40 páginas. Quantas páginas ele leu?"
	srv, reqs := scriptedServer(t, bad, bad,
		func(w http.ResponseWriter) {
			streamToolUse(w, questionsToolName, questionsWithDiff(qD, "medium"), "tool_use")
		},
	)
	got, err := testClaude(t, srv.URL, 0).GenerateQuestions(context.Background(), ports.QuestionGeneration{
		Theme: "frações", Subject: "Matemática", Grade: "6º ano", Count: 3,
		Difficulties: []question.Difficulty{question.DifficultyEasy, question.DifficultyMedium}})
	if err != nil {
		t.Fatal(err)
	}
	if got[2].Prompt != qD || got[2].Difficulty != question.DifficultyMedium {
		t.Fatalf("questão 3 = %q (%s), quer a troca média", got[2].Prompt, got[2].Difficulty)
	}
	if len(*reqs) != 3 {
		t.Fatalf("chamadas = %d, quer 3 (geração, nova tentativa, troca)", len(*reqs))
	}
	last, _ := json.Marshal((*reqs)[2].Messages)
	if !strings.Contains(string(last), "nível de dificuldade que o professor não pediu") {
		t.Errorf("troca sem o motivo: %.300s", last)
	}
}

// Troca que volta fora do nível não piora: fica a geração como veio.
func TestGenerateQuestionsKeepsItemsWhenDifficultySwapFails(t *testing.T) {
	t.Parallel()
	bad := func(w http.ResponseWriter) {
		streamToolUse(w, questionsToolName, questionsWithDiff(qA, "easy", qB, "medium", qC, "hard"), "tool_use")
	}
	stillHard := func(w http.ResponseWriter) {
		streamToolUse(w, questionsToolName, questionsWithDiff("Outra difícil sobre frações e porcentagem.", "hard"), "tool_use")
	}
	srv, _ := scriptedServer(t, bad, bad, stillHard, stillHard)
	got, err := testClaude(t, srv.URL, 0).GenerateQuestions(context.Background(), ports.QuestionGeneration{
		Theme: "frações", Subject: "Matemática", Grade: "6º ano", Count: 3,
		Difficulties: []question.Difficulty{question.DifficultyEasy, question.DifficultyMedium}})
	if err != nil || len(got) != 3 || got[2].Prompt != qC {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
}
