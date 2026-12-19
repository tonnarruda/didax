package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// countInBody lê a quantidade pedida na mensagem do professor (o briefing vai
// como JSON dentro do texto, então as aspas chegam escapadas).
var countInBody = regexp.MustCompile(`Count\\":(\d+)`)

func openItemsJSON(n int, prefix string) string {
	items := make([]map[string]any, n)
	for i := range items {
		items[i] = map[string]any{
			"prompt": prefix + " Q" + strconv.Itoa(i+1), "type": "open", "choices": []string{},
			"answer": "R", "difficulty": "medium", "subject": "Mat", "grade": "6º",
			"skill_codes": []string{}, "tags": []string{},
		}
	}
	b, _ := json.Marshal(map[string]any{"items": items})
	return string(b)
}

// Caso de produção (2026-12-08): 50 questões numa chamada passavam do
// max_tokens. Acima de 10, o pedido vira lotes paralelos de tamanhos próximos,
// cada um com a sua orientação, e o resultado junta todos.
func TestClaudeHTTP_GenerateQuestionsBatches(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var counts []int
	var notes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		m := countInBody.FindSubmatch(b)
		if m == nil {
			t.Errorf("pedido sem Count: %s", b)
			return
		}
		n, _ := strconv.Atoi(string(m[1]))
		lote := regexp.MustCompile(`lote (\d) de 3`).FindSubmatch(b)
		mu.Lock()
		counts = append(counts, n)
		if lote != nil {
			notes = append(notes, string(lote[1]))
		}
		mu.Unlock()
		streamToolUse(w, "emitir_questoes", openItemsJSON(n, "L"), "tool_use")
	}))
	t.Cleanup(srv.Close)

	var progMu sync.Mutex
	var last, maxDone int
	ctx := lessonplan.WithItemProgress(context.Background(), func(p lessonplan.ItemProgress) {
		progMu.Lock()
		defer progMu.Unlock()
		last = p.Done
		maxDone = max(maxDone, p.Done)
	})
	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuestions(ctx, ports.QuestionGeneration{Theme: "Frações", Subject: "Mat", Grade: "6º", Count: 23})
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	if len(got) != 23 {
		t.Fatalf("len = %d, quer 23", len(got))
	}
	sum := 0
	for _, n := range counts {
		sum += n
		if n > questionsBatchSize {
			t.Fatalf("lote de %d passa do máximo %d", n, questionsBatchSize)
		}
	}
	if len(counts) != 3 || sum != 23 {
		t.Fatalf("lotes = %v, quer 3 somando 23", counts)
	}
	if strings.Join(slices.Sorted(slices.Values(notes)), ",") != "1,2,3" {
		t.Fatalf("orientação dos lotes = %v, quer 1,2,3", notes)
	}
	if last != 23 || maxDone != 23 {
		t.Fatalf("progresso final = %d (máximo %d), quer 23 somando os lotes", last, maxDone)
	}
}

// Falsificação: até 10 questões continua uma chamada só, sem orientação de lote.
func TestClaudeHTTP_GenerateQuestionsSingleBatchUnchanged(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	var body atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		b, _ := io.ReadAll(r.Body)
		body.Store(string(b))
		streamToolUse(w, "emitir_questoes", openItemsJSON(10, "U"), "tool_use")
	}))
	t.Cleanup(srv.Close)

	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{Theme: "T", Subject: "Mat", Grade: "6º", Count: 10})
	if err != nil || len(got) != 10 || calls.Load() != 1 {
		t.Fatalf("err=%v len=%d chamadas=%d; quer 10 questões em 1 chamada", err, len(got), calls.Load())
	}
	if strings.Contains(body.Load().(string), "lote") {
		t.Fatal("chamada única não leva orientação de lote")
	}
}

// Um lote que falha derruba a geração inteira: nada de prova pela metade.
func TestClaudeHTTP_GenerateQuestionsBatchFailureFailsAll(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), "lote 2 de 2") {
			streamToolUse(w, "emitir_questoes", `{"items":[]}`, "refusal")
			return
		}
		n, _ := strconv.Atoi(string(countInBody.FindSubmatch(b)[1]))
		streamToolUse(w, "emitir_questoes", openItemsJSON(n, "F"), "tool_use")
	}))
	t.Cleanup(srv.Close)

	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{Theme: "T", Subject: "Mat", Grade: "6º", Count: 20})
	assertCode(t, err, lessonplan.CodeAIInvalidOutput)
	if got != nil {
		t.Fatalf("got = %d questões, quer nenhuma", len(got))
	}
}

// Caso de produção (2026-12-08): JSON cortado por max_tokens chegava como
// "JSON malformado" e ganhava uma nova tentativa idêntica, cortada de novo.
// Truncamento é erro direto, numa chamada só.
func TestClaudeHTTP_GenerateQuestionsTruncatedDoesNotRetry(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		streamToolUse(w, "emitir_questoes", `{"items":[{"prompt":"Q1","type":"open"`, "max_tokens")
	}))
	t.Cleanup(srv.Close)

	c := testClaude(t, srv.URL, 0)
	_, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{Theme: "T", Subject: "Mat", Grade: "5º", Count: 1})
	assertCode(t, err, lessonplan.CodeAIInvalidOutput)
	if !errors.Is(err, errTruncated) || errors.Is(err, errMalformedToolJSON) {
		t.Fatalf("err = %v; quer truncamento, não JSON malformado", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("chamadas = %d, quer 1 (truncamento não repete)", calls.Load())
	}
}

func TestSplitQuestionBatches(t *testing.T) {
	in := ports.QuestionGeneration{Count: 50, Types: []ports.QuestionTypeCount{
		{Type: question.TypeMCQ, Count: 40}, {Type: question.TypeOpen, Count: 10},
	}}
	got := splitQuestionBatches(in, 10)
	if len(got) != 5 {
		t.Fatalf("lotes = %d, quer 5", len(got))
	}
	for i, b := range got {
		if b.Count != 10 {
			t.Fatalf("lote %d com %d questões, quer 10", i, b.Count)
		}
		want := "mcq=8 open=2"
		if typesSummary(b.Types) != want {
			t.Fatalf("lote %d: tipos %s, quer %s (mesma proporção do pedido)", i, typesSummary(b.Types), want)
		}
	}

	odd := splitQuestionBatches(ports.QuestionGeneration{Count: 23, Types: []ports.QuestionTypeCount{
		{Type: question.TypeTrueFalse, Count: 3}, {Type: question.TypeMCQ, Count: 20},
	}}, 10)
	sizes, tf := []int{}, 0
	for _, b := range odd {
		sizes = append(sizes, b.Count)
		sum := 0
		for _, t := range b.Types {
			sum += t.Count
			if t.Type == question.TypeTrueFalse {
				tf += t.Count
			}
		}
		if sum != b.Count {
			t.Fatalf("lote com tipos somando %d e Count %d", sum, b.Count)
		}
	}
	if len(sizes) != 3 || sizes[0] != 8 || sizes[1] != 8 || sizes[2] != 7 || tf != 3 {
		t.Fatalf("tamanhos = %v, V/F = %d; quer 8,8,7 e 3 V/F no total", sizes, tf)
	}

	// Falsificação: até o máximo, o briefing passa intacto.
	same := splitQuestionBatches(ports.QuestionGeneration{Count: 10, Types: in.Types[:1]}, 10)
	if len(same) != 1 || same[0].Count != 10 || len(same[0].Types) != 1 {
		t.Fatalf("pedido de 10 foi dividido: %+v", same)
	}
}

// Caso de produção (2026-12-08): a IA põe a correta primeiro e a avaliação
// saía com gabarito todo em A. O adaptador devolve as letras espalhadas.
func TestClaudeHTTP_GenerateQuestionsBalancesAnswerLetters(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		items := make([]map[string]any, 8)
		for i := range items {
			items[i] = map[string]any{
				"prompt": "Q" + strconv.Itoa(i), "type": "mcq",
				"choices": []string{"certa", "d1", "d2", "d3"}, "answer": "certa",
				"difficulty": "medium", "subject": "Mat", "grade": "6º", "skill_codes": []string{}, "tags": []string{},
			}
		}
		b, _ := json.Marshal(map[string]any{"items": items})
		streamToolUse(w, "emitir_questoes", string(b), "tool_use")
	}))
	t.Cleanup(srv.Close)

	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{Theme: "T", Subject: "Mat", Grade: "6º", Count: 8})
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	pos := map[int]int{}
	for _, q := range got {
		pos[slices.Index(q.Choices, q.Answer)]++
	}
	if pos[0] != 2 || pos[1] != 2 || pos[2] != 2 || pos[3] != 2 {
		t.Fatalf("posições do gabarito = %v, quer 2 em cada letra", pos)
	}
}

// Prova a partir de planos, em lotes paralelos: todo plano cai em algum lote
// (ao menos uma questão por plano vale na prova inteira) e nenhum lote fica
// com mais planos que questões quando a prova tem questões para todos.
func TestBatchesSplitLessonPlans(t *testing.T) {
	mk := func(n int) []ports.PlanBrief {
		out := make([]ports.PlanBrief, n)
		for i := range out {
			out[i] = ports.PlanBrief{Title: string(rune('A' + i))}
		}
		return out
	}
	for _, tc := range []struct{ count, plans int }{{25, 10}, {11, 10}, {20, 2}, {8, 3}} {
		in := ports.QuestionGeneration{Count: tc.count, Plans: mk(tc.plans)}
		batches := splitQuestionBatches(in, questionsBatchSize)
		seen := map[string]int{}
		for _, b := range batches {
			if len(batches) > 1 && len(b.Plans) > b.Count {
				t.Errorf("%d questões, %d planos: lote com %d questões e %d planos", tc.count, tc.plans, b.Count, len(b.Plans))
			}
			for _, p := range b.Plans {
				seen[p.Title]++
			}
		}
		if len(seen) != tc.plans {
			t.Errorf("%d questões, %d planos: %d planos chegaram à IA", tc.count, tc.plans, len(seen))
		}
		if len(batches) > 1 && tc.plans >= len(batches) {
			for title, n := range seen {
				if n != 1 {
					t.Errorf("%d questões, %d planos: plano %s em %d lotes", tc.count, tc.plans, title, n)
				}
			}
		}
	}
}
