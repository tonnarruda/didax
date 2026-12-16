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
		switch calls.Add(1) {
		case 1:
			streamToolUse(w, quizToolName, quizJSON(quizItem("Só uma?", 1)), "tool_use")
		case 2:
			streamToolUse(w, quizToolName, quizJSON(quizItem("Maior planeta?", 1), quizItem("Menor planeta?", 3)), "tool_use")
		default: // revisão das respostas (A-24): confirma as marcadas
			streamToolUse(w, "revisar_respostas", `{"respostas":[{"n":1,"conta":"ok","resposta":"b"},{"n":2,"conta":"ok","resposta":"d"}]}`, "tool_use")
		}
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
	if calls.Load() != 3 || len(got.Questions) != 2 || got.Questions[1].Correct != 3 || got.Title != "Planetas" {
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
		if user == "" { // a 1ª chamada é a edição; a 2ª, a revisão das respostas
			user, _ = body.Messages[0].Content[0]["text"].(string)
		}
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

// QA IA-PROFESSOR A-24: a revisão das respostas troca a alternativa marcada
// errada; a geração tinha marcado −10 para "−2 × (3 − 8)".
func TestClaudeHTTP_GenerateQuizReviewFixesWrongAnswer(t *testing.T) {
	t.Parallel()
	wrong := map[string]any{"type": "quiz", "prompt": "Qual é o valor de -2 × (3 − 8)?", "choices": []string{"-10", "-11", "10", "-5"}, "correct": 0, "skill_codes": []string{}}
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(wrong), "tool_use") },
		func(w http.ResponseWriter) {
			streamToolUse(w, "revisar_respostas", `{"respostas":[{"n":1,"conta":"-2 × (-5) = 10","resposta":"10"}]}`, "tool_use")
		},
	)
	got, err := testClaude(t, srv.URL, 0).GenerateQuiz(context.Background(), ports.QuizGeneration{Theme: "Inteiros", Grade: "7º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got.Questions[0].Correct != 2 || len(*reqs) != 2 {
		t.Fatalf("correta = %d (quer 2), chamadas %d", got.Questions[0].Correct, len(*reqs))
	}
	sent, _ := json.Marshal((*reqs)[1].Messages)
	if strings.Contains(string(sent), `"correct"`) {
		t.Error("a revisão não pode ver a alternativa marcada")
	}
}

// Com a série tratando do assunto, pergunta sem habilidade da lista pede nova
// emissão (A-24).
func TestClaudeHTTP_GenerateQuizRetriesMissingSkills(t *testing.T) {
	t.Parallel()
	noSkill := quizItem("Quanto é 1/2 + 1/4?", 1)
	withSkill := quizItem("Quanto é 1/2 + 1/4?", 1)
	withSkill["skill_codes"] = []string{"EF05MA03"}
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(noSkill), "tool_use") },
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(withSkill), "tool_use") },
		func(w http.ResponseWriter) {
			streamToolUse(w, "revisar_respostas", `{"respostas":[{"n":1,"conta":"1/2 + 1/4 = 3/4","resposta":"b"}]}`, "tool_use")
		},
	)
	got, err := testClaude(t, srv.URL, 0).GenerateQuiz(context.Background(), ports.QuizGeneration{Theme: "Frações", Grade: "5º ano", Count: 1,
		AllowedSkills: []ports.SkillOption{{Code: "EF05MA03", Description: "Frações", Related: true}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 3 || len(got.Questions[0].SkillCodes) != 1 {
		t.Fatalf("chamadas %d, códigos %v", len(*reqs), got.Questions[0].SkillCodes)
	}
}

// A resposta certa não está entre as alternativas (a geração fez isso em 2 de
// 10 perguntas): a alternativa marcada passa a ser o valor certo.
func TestClaudeHTTP_GenerateQuizReviewFillsMissingAnswer(t *testing.T) {
	t.Parallel()
	item := map[string]any{"type": "quiz", "prompt": "5 − 2 · [(−3)² − 4 · (−1)]?", "choices": []string{"−23", "−13", "13", "23"}, "correct": 2, "skill_codes": []string{}}
	srv, _ := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(item), "tool_use") },
		func(w http.ResponseWriter) {
			streamToolUse(w, "revisar_respostas", `{"respostas":[{"n":1,"conta":"5 − 2·(9 + 4) = 5 − 26 = −21","resposta":"−21"}]}`, "tool_use")
		},
	)
	got, err := testClaude(t, srv.URL, 0).GenerateQuiz(context.Background(), ports.QuizGeneration{Theme: "Expressões", Grade: "7º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	q := got.Questions[0]
	if q.Choices[q.Correct] != "−21" {
		t.Fatalf("alternativas %v, correta %d", q.Choices, q.Correct)
	}
}

func TestMatchChoice(t *testing.T) {
	t.Parallel()
	cases := []struct {
		choices []string
		answer  string
		want    int
	}{
		{[]string{"-13", "-3", "3", "13"}, "-3", 1},
		{[]string{"−13", "−3", "3", "13"}, "-3", 1},
		{[]string{"-10 °C", "4 °C", "-4 °C"}, "4", 1},
		{[]string{"-9 m", "-19 m"}, "-9 m", 0},
		{[]string{"-1", "-12"}, "-1", 0},
		{[]string{"a", "b"}, "c", -1},
	}
	for _, tc := range cases {
		if got := matchChoice(tc.choices, tc.answer); got != tc.want {
			t.Errorf("matchChoice(%v, %q) = %d, quer %d", tc.choices, tc.answer, got, tc.want)
		}
	}
}

// QA IA-PROFESSOR A-25: na edição, pergunta nova sem habilidade da lista
// (com a série tratando do assunto) pede nova emissão.
func TestClaudeHTTP_EditQuizRetriesMissingSkills(t *testing.T) {
	t.Parallel()
	kept := map[string]any{"id": "qq_1", "type": "quiz", "prompt": "(−5) + 8?", "choices": []string{"−13", "−3", "3", "13"}, "correct": 2, "skill_codes": []string{"EF07MA04"}}
	newNo := map[string]any{"type": "quiz", "prompt": "(−7) × 4?", "choices": []string{"−28", "−11", "11", "28"}, "correct": 0, "skill_codes": []string{}}
	newYes := map[string]any{"type": "quiz", "prompt": "(−7) × 4?", "choices": []string{"−28", "−11", "11", "28"}, "correct": 0, "skill_codes": []string{"EF07MA04"}}
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(kept, newNo), "tool_use") },
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(kept, newYes), "tool_use") },
		func(w http.ResponseWriter) {
			streamToolUse(w, "revisar_respostas", `{"respostas":[{"n":1,"conta":"3","resposta":"3"},{"n":2,"conta":"-28","resposta":"−28"}]}`, "tool_use")
		},
	)
	got, err := testClaude(t, srv.URL, 0).EditQuiz(context.Background(), ports.QuizEdit{
		Title: "Inteiros", Questions: []quiz.Question{{ID: "qq_1", Type: quiz.TypeQuiz, Prompt: "(−5) + 8?", Choices: []string{"−13", "−3", "3", "13"}, Correct: 2, SkillCodes: []string{"EF07MA04"}}},
		Instruction: "Acrescente uma de multiplicação", AllowedSkills: []ports.SkillOption{{Code: "EF07MA04", Description: "Operações com inteiros", Related: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 3 || len(got.Questions) != 2 || len(got.Questions[1].SkillCodes) != 1 {
		t.Fatalf("chamadas %d, perguntas %+v", len(*reqs), got.Questions)
	}
}
