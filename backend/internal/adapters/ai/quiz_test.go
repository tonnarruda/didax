package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func quizJSON(items ...map[string]any) string {
	b, _ := json.Marshal(map[string]any{"title": "Planetas", "items": items})
	return string(b)
}

func quizItem(prompt string, correct int) map[string]any {
	return map[string]any{"type": "quiz", "prompt": prompt, "choices": []string{"a", "b", "c", "d"}, "correct": correct, "skill_codes": []string{}}
}

// SPEC-020 QZ-06: a correta chega como posição; a 1ª emissão com a quantidade
// errada tem nova tentativa; o PDF de apoio vai como documento; eager ligado.
func TestClaudeHTTP_GenerateQuizRetryAndReference(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	var sawDocument, sawEager atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Tools    []map[string]any `json:"tools"`
			Messages []struct {
				Content []map[string]any `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Tools[0]["eager_input_streaming"] == true {
			sawEager.Store(true)
		}
		for _, c := range body.Messages[0].Content {
			if c["type"] == "document" {
				sawDocument.Store(true)
			}
		}
		if calls.Add(1) == 1 {
			streamToolUse(w, quizToolName, quizJSON(quizItem("Só uma?", 1)), "tool_use")
			return
		}
		streamToolUse(w, quizToolName, quizJSON(quizItem("Maior planeta?", 1), quizItem("Menor planeta?", 3)), "tool_use")
	}))
	t.Cleanup(srv.Close)

	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuiz(context.Background(), ports.QuizGeneration{
		Theme: "Planetas", Grade: "5º ano", Count: 2, Language: lessonplan.LanguagePTBR,
		Reference: &lessonplan.BookFile{ContentType: "application/pdf", Data: []byte("%PDF-1.4 apostila")},
	})
	if err != nil {
		t.Fatalf("GenerateQuiz: %v", err)
	}
	if calls.Load() != 2 || len(got.Questions) != 2 || got.Questions[1].Correct != 3 || got.Title != "Planetas" {
		t.Fatalf("quiz: chamadas %d, %+v", calls.Load(), got)
	}
	if !sawDocument.Load() || !sawEager.Load() {
		t.Fatalf("documento %v, eager %v", sawDocument.Load(), sawEager.Load())
	}
}

// QZ-06: a correta fora do intervalo nas duas tentativas vira saída inválida
// (o crédito volta pela regra CR-07).
func TestClaudeHTTP_GenerateQuizInvalidTwice(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streamToolUse(w, quizToolName, quizJSON(quizItem("Errada", 7)), "tool_use")
	}))
	t.Cleanup(srv.Close)
	_, err := testClaude(t, srv.URL, 0).GenerateQuiz(context.Background(), ports.QuizGeneration{Theme: "x", Grade: "5º", Count: 1})
	assertCode(t, err, lessonplan.CodeAIInvalidOutput)
}

// QZ-07: a edição manda o quiz atual e o pedido separados, cada um na sua tag.
func TestClaudeHTTP_EditQuiz(t *testing.T) {
	t.Parallel()
	var user string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content []map[string]any `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		user, _ = body.Messages[0].Content[0]["text"].(string)
		streamToolUse(w, quizToolName, quizJSON(
			map[string]any{"id": "qq_1", "type": "quiz", "prompt": "Maior?", "choices": []string{"a", "b"}, "correct": 1, "time_limit": 30},
			map[string]any{"type": "true_false", "prompt": "Sol é estrela?", "choices": []string{"Verdadeiro", "Falso"}, "correct": 0},
		), "tool_use")
	}))
	t.Cleanup(srv.Close)
	got, err := testClaude(t, srv.URL, 0).EditQuiz(context.Background(), ports.QuizEdit{
		Title: "Planetas", Questions: []quiz.Question{{ID: "qq_1", Type: quiz.TypeQuiz, Prompt: "Maior?", Choices: []string{"a", "b"}, Correct: 1, TimeLimit: 30}},
		Instruction: "Transforme a última em verdadeiro ou falso",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(user, "<quiz_atual>") || !strings.Contains(user, "<pedido_do_professor>\nTransforme") {
		t.Fatalf("mensagem: %s", user)
	}
	if len(got.Questions) != 2 || got.Questions[0].ID != "qq_1" || got.Questions[0].TimeLimit != 30 || got.Questions[1].Type != quiz.TypeTrueFalse {
		t.Fatalf("edição: %+v", got)
	}
}
