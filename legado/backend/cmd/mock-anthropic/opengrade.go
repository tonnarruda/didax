package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Correção de discursiva no mock (P3): a nota sai da sobreposição das
// palavras do gabarito com a resposta. Determinístico: a mesma resposta dá
// sempre a mesma nota.

func words(s string) map[string]bool {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	s, _, _ = transform.String(t, strings.ToLower(s))
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }) {
		if len([]rune(w)) > 3 {
			out[w] = true
		}
	}
	return out
}

// score dá a máxima, a metade ou 0, conforme a fração das palavras do
// gabarito presentes na resposta.
func score(answer, key string, max float64) (float64, string) {
	kw := words(key)
	if len(kw) == 0 {
		return max / 2, "(mock) Gabarito vazio: nota parcial para o professor decidir."
	}
	aw := words(answer)
	hit := 0
	for w := range kw {
		if aw[w] {
			hit++
		}
	}
	frac := float64(hit) / float64(len(kw))
	switch {
	case frac >= 0.5:
		return max, ""
	case frac >= 0.25:
		return float64(int(max*10/2)) / 10, "(mock) A resposta traz só parte do que o gabarito pede."
	default:
		return 0, "(mock) A resposta não traz o que o enunciado pede."
	}
}

func gradeOpen(user string) map[string]any {
	var brief struct {
		Items []struct {
			ItemIndex     int     `json:"item_index"`
			Answer        string  `json:"answer"`
			Points        float64 `json:"points"`
			StudentAnswer string  `json:"student_answer"`
		} `json:"items"`
	}
	_ = json.Unmarshal([]byte(between(user, "briefing_da_prova")), &brief)
	out := []map[string]any{}
	for _, it := range brief.Items {
		p, c := score(it.StudentAnswer, it.Answer, it.Points)
		out = append(out, map[string]any{"item_index": it.ItemIndex, "pede": []string{"(mock)"}, "analise": "(mock)", "points": p, "comment": c})
	}
	return map[string]any{"open_points": out}
}

func gradeOpenBatch(user string) map[string]any {
	var q struct {
		Answer string  `json:"answer"`
		Points float64 `json:"points"`
	}
	_ = json.Unmarshal([]byte(between(user, "bloco_da_questao")), &q)
	var answers []struct {
		N        int    `json:"n"`
		Resposta string `json:"resposta"`
	}
	_ = json.Unmarshal([]byte(between(user, "respostas")), &answers)
	notas := []map[string]any{}
	for _, a := range answers {
		p, c := score(a.Resposta, q.Answer, q.Points)
		notas = append(notas, map[string]any{"n": a.N, "analise": "(mock) comparada com o gabarito", "points": p, "comment": c})
	}
	return map[string]any{"pede": []string{"(mock) o que o enunciado pede"}, "notas": notas}
}

// ------------------------------------------------------- cache de prompt

var (
	prefixMu   sync.Mutex
	prefixSeen = map[string]time.Time{}
)

// cacheUsage simula o cache de prompt: o prefixo (sistema + primeiro bloco
// da mensagem, o bloco da questão) visto há menos de 5 minutos é lido do
// cache; senão, é gravado. Tokens estimados em 4 bytes por token.
func cacheUsage(req request) string {
	var sys strings.Builder
	for _, b := range req.System {
		sys.WriteString(b.Text)
	}
	first, rest := "", ""
	if len(req.Messages) > 0 {
		var blocks []struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(req.Messages[len(req.Messages)-1].Content, &blocks)
		if len(blocks) > 0 {
			first = blocks[0].Text
		}
		for _, b := range blocks[1:] {
			rest += b.Text
		}
	}
	prefix := sys.String() + "\x00" + first
	h := sha256.Sum256([]byte(prefix))
	key := hex.EncodeToString(h[:])
	tokens := len(prefix) / 4
	input := len(rest)/4 + 10
	prefixMu.Lock()
	seen, ok := prefixSeen[key]
	prefixSeen[key] = time.Now()
	prefixMu.Unlock()
	if ok && time.Since(seen) < 5*time.Minute {
		return fmt.Sprintf(`{"input_tokens":%d,"output_tokens":0,"cache_read_input_tokens":%d,"cache_creation_input_tokens":0}`, input, tokens)
	}
	return fmt.Sprintf(`{"input_tokens":%d,"output_tokens":0,"cache_read_input_tokens":0,"cache_creation_input_tokens":%d}`, input, tokens)
}

// ---------------------------------------------------------- fila de lote

type batchRequest struct {
	CustomID string  `json:"custom_id"`
	Params   request `json:"params"`
}

type mockBatch struct {
	id       string
	created  time.Time
	requests []batchRequest
}

var (
	batchMu sync.Mutex
	batches = map[string]*mockBatch{}
	batchN  int
)

func batchDelay() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("MOCK_BATCH_DELAY")); err == nil {
		return d
	}
	return 20 * time.Second
}

func batchJSON(b *mockBatch) map[string]any {
	ended := time.Since(b.created) >= batchDelay()
	status := "in_progress"
	counts := map[string]int{"processing": len(b.requests), "succeeded": 0, "errored": 0, "canceled": 0, "expired": 0}
	out := map[string]any{
		"id": b.id, "type": "message_batch", "created_at": b.created.UTC().Format(time.RFC3339),
		"expires_at": b.created.Add(24 * time.Hour).UTC().Format(time.RFC3339),
	}
	if ended {
		status = "ended"
		counts["processing"] = 0
		for _, r := range b.requests {
			if failed(r.CustomID) {
				counts["expired"]++
			} else {
				counts["succeeded"]++
			}
		}
		out["ended_at"] = b.created.Add(batchDelay()).UTC().Format(time.RFC3339)
		out["results_url"] = "/v1/messages/batches/" + b.id + "/results"
	}
	out["processing_status"], out["request_counts"] = status, counts
	return out
}

func failed(customID string) bool {
	for _, suf := range strings.Split(os.Getenv("MOCK_BATCH_FAIL"), ",") {
		if suf = strings.TrimSpace(suf); suf != "" && strings.HasSuffix(customID, suf) {
			return true
		}
	}
	return false
}

func createBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Requests []batchRequest `json:"requests"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"type":"error","error":{"type":"invalid_request_error","message":"json inválido"}}`, http.StatusBadRequest)
		return
	}
	for _, req := range body.Requests {
		if len(req.Params.Tools) == 0 || req.Params.Tools[0].Name != "emitir_correcao_aberta_lote" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"type":"error","error":{"type":"invalid_request_error","message":"mock-anthropic: a fila só imita a correção por questão"}}`)
			return
		}
	}
	batchMu.Lock()
	batchN++
	b := &mockBatch{id: fmt.Sprintf("msgbatch_mock_%d", batchN), created: time.Now(), requests: body.Requests}
	batches[b.id] = b
	batchMu.Unlock()
	log.Printf("fila de lote %s · %d parte(s) · termina em %s", b.id, len(b.requests), batchDelay())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(batchJSON(b))
}

func getBatch(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/messages/batches/")
	id, sub, _ := strings.Cut(rest, "/")
	batchMu.Lock()
	b, ok := batches[id]
	batchMu.Unlock()
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"type":"error","error":{"type":"not_found_error","message":"lote não encontrado"}}`)
		return
	}
	if sub == "" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(batchJSON(b))
		return
	}
	if sub != "results" || time.Since(b.created) < batchDelay() {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"type":"error","error":{"type":"invalid_request_error","message":"lote ainda em processamento"}}`)
		return
	}
	w.Header().Set("Content-Type", "application/x-jsonl")
	enc := json.NewEncoder(w)
	for _, req := range b.requests {
		if failed(req.CustomID) {
			_ = enc.Encode(map[string]any{"custom_id": req.CustomID, "result": map[string]any{"type": "expired"}})
			continue
		}
		input := gradeOpenBatch(userText(req.Params))
		var usage map[string]any
		_ = json.Unmarshal([]byte(cacheUsage(req.Params)), &usage)
		usage["output_tokens"] = 200
		_ = enc.Encode(map[string]any{"custom_id": req.CustomID, "result": map[string]any{
			"type": "succeeded",
			"message": map[string]any{
				"id": "msg_mock_" + req.CustomID, "type": "message", "role": "assistant", "model": req.Params.Model,
				"content":     []map[string]any{{"type": "tool_use", "id": "toolu_" + req.CustomID, "name": "emitir_correcao_aberta_lote", "input": input}},
				"stop_reason": "tool_use", "usage": usage,
			},
		}})
	}
	log.Printf("fila de lote %s · resultado entregue", b.id)
}

// ------------------------------------------- transcrição das discursivas

// imageSeed é um resumo da imagem enviada: a mesma foto dá a mesma leitura.
func imageSeed(req request) string {
	if len(req.Messages) == 0 {
		return ""
	}
	raw := req.Messages[len(req.Messages)-1].Content
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:8])
}

// handwritingAnswers são as leituras de exemplo por assunto do enunciado (o
// mock não lê a foto). Repetem respostas de propósito, para os grupos de
// respostas iguais aparecerem na correção por questão.
var handwritingAnswers = []struct {
	key     string
	answers []string
}{
	{"esta", []string{"a inclinação do eixo da terra", "A inclinação do eixo da Terra.", "o eixo da terra", "a distância da Terra até o Sol muda"}},
	{"dia e a noite", []string{"a rotação da terra", "A rotação da Terra.", "a translação"}},
}

// transcribeDiscursive devolve uma leitura para cada quadro. Com
// MOCK_HANDWRITING_ILLEGIBLE=1, o primeiro quadro volta ilegível.
func transcribeDiscursive(user, seed string) map[string]any {
	var boxes []struct {
		Quadro    int    `json:"quadro"`
		ItemIndex int    `json:"item_index"`
		Enunciado string `json:"enunciado"`
	}
	_ = json.Unmarshal([]byte(between(user, "quadros")), &boxes)
	out := []map[string]any{}
	for i, b := range boxes {
		options := []string{"(mock) resposta escrita pelo aluno"}
		low := strings.ToLower(b.Enunciado)
		for _, h := range handwritingAnswers {
			if strings.Contains(low, h.key) {
				options = h.answers
			}
		}
		text := options[pick(seed+fmt.Sprint(b.ItemIndex), len(options))]
		state := "lida"
		if i == 0 && os.Getenv("MOCK_HANDWRITING_ILLEGIBLE") == "1" {
			state, text = "ilegivel", "a incl... [?]"
		}
		out = append(out, map[string]any{"item_index": b.ItemIndex, "situacao": state, "texto": text})
	}
	return map[string]any{"respostas": out}
}
