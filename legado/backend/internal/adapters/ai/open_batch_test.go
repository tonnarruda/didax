package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type capturedBlock struct {
	Type         string `json:"type"`
	Text         string `json:"text"`
	CacheControl *struct {
		Type string `json:"type"`
	} `json:"cache_control"`
}

type capturedRequest struct {
	Model  string `json:"model"`
	System []struct {
		CacheControl *struct {
			Type string `json:"type"`
		} `json:"cache_control"`
	} `json:"system"`
	Messages []struct {
		Content []capturedBlock `json:"content"`
	} `json:"messages"`
	Tools []struct {
		Name string `json:"name"`
	} `json:"tools"`
}

// RN-P3-18 e 19: o bloco da questão vai antes das respostas, com
// cache_control, e sai byte a byte igual entre as partes da mesma questão. As
// respostas ficam depois da última marca.
func TestOpenBatchCachesQuestionBlockBeforeAnswers(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var reqs []capturedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body capturedRequest
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		reqs = append(reqs, body)
		mu.Unlock()
		streamToolUse(w, openBatchToolName, `{"pede":["dizer a causa"],"notas":[{"n":1,"analise":"ok","points":2,"comment":""},{"n":2,"analise":"falta","points":0.5,"comment":"Faltou   a causa."}]}`, "tool_use")
	}))
	defer srv.Close()
	c := testClaude(t, srv.URL, 0)
	q := opengrade.Question{Prompt: "Por que existem estações?", Answer: "Inclinação do eixo", Points: 2}
	parts := [][]ports.OpenBatchAnswer{
		{{Number: 1, Text: "a inclinação do eixo"}, {Number: 2, Text: "a distância do sol"}},
		{{Number: 1, Text: "o eixo inclinado"}, {Number: 2, Text: "não sei"}},
	}
	var got ports.OpenBatchResult
	for _, answers := range parts {
		res, err := c.GradeOpenBatch(context.Background(), ports.OpenBatchInput{Title: "Prova", Subject: "Ciências", Grade: "9º ano", Question: q, Answers: answers})
		if err != nil {
			t.Fatal(err)
		}
		got = res
	}
	if len(reqs) != 2 {
		t.Fatalf("requisições = %d, quer 2", len(reqs))
	}
	for i, r := range reqs {
		if len(r.System) != 1 || r.System[0].CacheControl == nil {
			t.Fatalf("req %d: sistema sem cache_control", i)
		}
		if len(r.Tools) != 1 || r.Tools[0].Name != openBatchToolName {
			t.Fatalf("req %d: ferramenta = %+v", i, r.Tools)
		}
		blocks := r.Messages[0].Content
		if len(blocks) != 2 {
			t.Fatalf("req %d: blocos = %d, quer 2 (questão e respostas)", i, len(blocks))
		}
		if blocks[0].CacheControl == nil || blocks[0].CacheControl.Type != "ephemeral" {
			t.Fatalf("req %d: bloco da questão sem cache_control", i)
		}
		if blocks[1].CacheControl != nil {
			t.Fatalf("req %d: as respostas não podem ficar no prefixo em cache", i)
		}
		if !strings.Contains(blocks[0].Text, "<bloco_da_questao>") || strings.Contains(blocks[0].Text, "inclinação do eixo\"") && strings.Contains(blocks[0].Text, "resposta") {
			t.Fatalf("req %d: bloco da questão = %q", i, blocks[0].Text)
		}
		if !strings.Contains(blocks[1].Text, "<respostas>") {
			t.Fatalf("req %d: respostas = %q", i, blocks[1].Text)
		}
	}
	if reqs[0].Messages[0].Content[0].Text != reqs[1].Messages[0].Content[0].Text {
		t.Fatal("o bloco da questão mudou entre as partes: o cache de prompt não acerta")
	}
	if got.Grades[1].Points != 2 || got.Grades[2].Points != 0.5 || got.Grades[2].Comment != "Faltou a causa." {
		t.Fatalf("notas = %+v", got.Grades)
	}
	model, version := c.OpenBatchVersion()
	if got.Model != model || got.PromptVersion != version || !strings.HasPrefix(version, "correcao-aberta-lote@") {
		t.Fatalf("versão = %q %q", got.Model, got.PromptVersion)
	}
}

// Número repetido na saída da IA invalida a nota (o serviço refaz).
func TestParseOpenBatchMarksDuplicateNumbers(t *testing.T) {
	t.Parallel()
	g, err := parseOpenBatch([]byte(`{"notas":[{"n":1,"points":2,"comment":""},{"n":1,"points":0,"comment":"x"},{"n":2,"points":1,"comment":"y"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if g[1].Points != -1 || g[2].Points != 1 {
		t.Fatalf("notas = %+v", g)
	}
}

func TestOpenBatchModelOverrideChangesVersion(t *testing.T) {
	t.Parallel()
	c := testClaude(t, "http://127.0.0.1:1", 0)
	m1, _ := c.OpenBatchVersion()
	c.WithOpenBatchModel("claude-haiku-5-5")
	m2, _ := c.OpenBatchVersion()
	if m1 == m2 || m2 != "claude-haiku-5-5" {
		t.Fatalf("modelos = %q, %q", m1, m2)
	}
}

// Fase 2: a fila de lote envia as partes com o mesmo prefixo em cache, lê o
// status e o resultado JSONL, e a parte expirada volta como erro.
func TestOpenBatchQueueRoundTrip(t *testing.T) {
	t.Parallel()
	var created struct {
		Requests []struct {
			CustomID string          `json:"custom_id"`
			Params   capturedRequest `json:"params"`
		} `json:"requests"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/messages/batches":
			_ = json.NewDecoder(r.Body).Decode(&created)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"msgbatch_1","type":"message_batch","processing_status":"in_progress","request_counts":{"processing":2}}`))
		case r.URL.Path == "/v1/messages/batches/msgbatch_1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"msgbatch_1","type":"message_batch","processing_status":"ended","request_counts":{"succeeded":1,"expired":1}}`))
		case r.URL.Path == "/v1/messages/batches/msgbatch_1/results":
			w.Header().Set("Content-Type", "application/x-jsonl")
			_, _ = w.Write([]byte(`{"custom_id":"j-p0","result":{"type":"succeeded","message":{"id":"m","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[{"type":"tool_use","id":"t","name":"emitir_correcao_aberta_lote","input":{"pede":["x"],"notas":[{"n":1,"analise":"a","points":2,"comment":""}]}}],"stop_reason":"tool_use","usage":{"input_tokens":50,"output_tokens":80,"cache_read_input_tokens":3000}}}}` + "\n" +
				`{"custom_id":"j-p1","result":{"type":"expired"}}` + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := testClaude(t, srv.URL, 0)
	q := opengrade.Question{Prompt: "Por quê?", Answer: "Porque sim", Points: 2}
	in := ports.OpenBatchInput{Question: q, Answers: []ports.OpenBatchAnswer{{Number: 1, Text: "porque sim"}}}
	id, err := c.SubmitOpenBatches(context.Background(), []ports.OpenBatchRequest{{CustomID: "j-p0", Input: in}, {CustomID: "j-p1", Input: in}})
	if err != nil || id != "msgbatch_1" {
		t.Fatalf("submit = %q, %v", id, err)
	}
	if len(created.Requests) != 2 || created.Requests[0].CustomID != "j-p0" {
		t.Fatalf("pedidos = %+v", created.Requests)
	}
	blocks := created.Requests[0].Params.Messages[0].Content
	if len(blocks) != 2 || blocks[0].CacheControl == nil || created.Requests[0].Params.System[0].CacheControl == nil {
		t.Fatal("a fila perdeu o cache de prompt")
	}
	ended, err := c.OpenBatchEnded(context.Background(), id)
	if err != nil || !ended {
		t.Fatalf("ended = %v, %v", ended, err)
	}
	out, err := c.OpenBatchResults(context.Background(), id, map[string]ports.OpenBatchInput{"j-p0": in, "j-p1": in})
	if err != nil {
		t.Fatal(err)
	}
	if out["j-p0"].Err != nil || out["j-p0"].Result.Grades[1].Points != 2 {
		t.Fatalf("p0 = %+v", out["j-p0"])
	}
	if out["j-p1"].Err == nil {
		t.Fatal("parte expirada tem de voltar como erro")
	}
}
