// Command mock-anthropic imita a API de Mensagens da Anthropic para testar o
// Letramento sem chamar a IA real (nem gastar dinheiro). Responde em streaming
// (SSE), como a API, às ferramentas:
//
//   - emitir_correcao: correção pela rubrica que veio no pedido, com níveis
//     escolhidos pelo texto (determinístico) e evidências copiadas do texto;
//   - emitir_transcricao: leitura de exemplo (o mock não lê a foto), com a
//     confiança de MOCK_TRANSCRIPTION_CONFIDENCE (padrão 0.92; abaixo de 0.85
//     a redação vai para "Conferir leitura");
//   - emitir_correcao_aberta e emitir_correcao_aberta_lote: correção de
//     discursiva, aluno a aluno e por questão (P3), pela sobreposição de
//     palavras com o gabarito (determinístico). A correção por questão
//     simula o cache de prompt: o prefixo (sistema + bloco da questão) visto
//     nos últimos 5 minutos volta em cache_read_input_tokens;
//   - emitir_questoes, emitir_intervencao e emitir_prerequisitos: Radar
//     (radar.go), com "(mock)" no texto;
//   - fila de lote (/v1/messages/batches): termina depois de MOCK_BATCH_DELAY
//     (padrão 20s); as partes cujo custom_id termina num sufixo de
//     MOCK_BATCH_FAIL (ex.: "-p1") voltam como expiradas.
//
// Qualquer outra ferramenta recebe erro 400, para nada cair na IA real por engano.
// Uso, em backend/:
//
//	go run ./cmd/mock-anthropic -addr 127.0.0.1:9100
//	AI_PROVIDER=claude ANTHROPIC_BASE_URL=http://127.0.0.1:9100 ANTHROPIC_API_KEY=mock CLAUDE_API_KEY=mock ./bin/api
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type request struct {
	Model  string `json:"model"`
	System []struct {
		Text string `json:"text"`
	} `json:"system"`
	Messages []struct {
		Content json.RawMessage `json:"content"`
	} `json:"messages"`
	Tools []struct {
		Name string `json:"name"`
	} `json:"tools"`
}

type rubricCriterion struct {
	Key    string
	Name   string
	Levels []struct {
		Code  string
		Label string
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9100", "endereço")
	flag.Parse()
	http.HandleFunc("/v1/messages", handle)
	http.HandleFunc("/v1/messages/batches", createBatch)
	http.HandleFunc("/v1/messages/batches/", getBatch)
	log.Printf("mock da Anthropic em http://%s (nenhuma chamada sai para a IA real)", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func handle(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"type":"error","error":{"type":"invalid_request_error","message":"json inválido"}}`, http.StatusBadRequest)
		return
	}
	tool := ""
	if len(req.Tools) > 0 {
		tool = req.Tools[0].Name
	}
	text := userText(req)
	var input any
	usage := `{"input_tokens":100,"output_tokens":0}`
	switch tool {
	case "emitir_correcao":
		input = evaluate(text)
	case "emitir_transcricao":
		input = transcribe()
	case "emitir_correcao_aberta":
		input = gradeOpen(text)
	case "emitir_correcao_aberta_lote":
		input = gradeOpenBatch(text)
		usage = cacheUsage(req)
	case "emitir_transcricao_discursiva":
		input = transcribeDiscursive(text, imageSeed(req))
	case "emitir_questoes":
		input = questions(text)
	case "emitir_intervencao":
		input = interventionPlan(text)
	case "emitir_prerequisitos":
		input = prerequisites(text)
	case "emitir_perguntas":
		// Etapa de perguntas do plano de aula: uma pergunta fixa, com o uso de
		// tokens de um briefing típico (o custo entra no painel e na franquia).
		input = map[string]any{"questions": []map[string]any{{
			"question": "Qual será o foco principal desta aula?",
			"options":  []string{"Compreender o conceito", "Resolver problemas", "Aplicações no cotidiano"},
		}}}
		usage = `{"input_tokens":2000,"output_tokens":0}`
	default:
		log.Printf("recusado: ferramenta %q não é imitada pelo mock (modelo %s)", tool, req.Model)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"type":"error","error":{"type":"invalid_request_error","message":"mock-anthropic não imita a ferramenta %s"}}`, tool)
		return
	}
	payload, _ := json.Marshal(input)
	log.Printf("%s · modelo %s · %d bytes", tool, req.Model, len(payload))
	time.Sleep(1500 * time.Millisecond) // a IA real demora: dá tempo de ver "Corrigindo com IA…"
	stream(w, tool, string(payload), usage)
}

// userText junta os blocos de texto da última mensagem do usuário.
func userText(req request) string {
	if len(req.Messages) == 0 {
		return ""
	}
	raw := req.Messages[len(req.Messages)-1].Content
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	_ = json.Unmarshal(raw, &blocks)
	var b strings.Builder
	for _, bl := range blocks {
		if bl.Type == "text" {
			b.WriteString(bl.Text)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func between(s, tag string) string {
	open, close := "<"+tag+">", "</"+tag+">"
	i := strings.Index(s, open)
	j := strings.LastIndex(s, close)
	if i < 0 || j < i {
		return ""
	}
	return strings.TrimSpace(s[i+len(open) : j])
}

func pick(seed string, n int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	return int(h.Sum32() % uint32(n))
}

var spaces = regexp.MustCompile(`\s+`)

// quote copia um trecho literal do texto (de 3 a 7 palavras de uma linha).
func quote(text, seed string) string {
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if len(strings.Fields(l)) >= 4 {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	line := lines[pick(seed, len(lines))]
	words := strings.Fields(line)
	start := pick(seed+"s", max(1, len(words)-3))
	end := min(len(words), start+3+pick(seed+"e", 5))
	q := strings.Trim(strings.Join(words[start:end], " "), ",;:")
	if strings.Contains(spaces.ReplaceAllString(text, " "), q) {
		return q
	}
	return ""
}

func evaluate(user string) map[string]any {
	text := between(user, "texto_do_aluno")
	var crit []rubricCriterion
	_ = json.Unmarshal([]byte(between(user, "rubrica")), &crit)
	enem := len(crit) > 0 && len(crit[0].Levels) == 6
	out := []map[string]any{}
	for _, c := range crit {
		n := len(c.Levels)
		if n == 0 {
			continue
		}
		// Níveis do meio para cima, escolhidos pelo texto: o mesmo texto dá a mesma correção.
		lo := n / 3
		idx := lo + pick(text+c.Key, n-lo)
		lv := c.Levels[idx]
		ev := []map[string]string{}
		if q := quote(text, c.Key); q != "" {
			ev = append(ev, map[string]string{"quote": q, "comment": "Trecho que mostra este critério no texto."})
		}
		out = append(out, map[string]any{
			"criterion_key": c.Key, "level_code": lv.Code, "evidence": ev,
			"justification":            fmt.Sprintf("(mock) %s no nível \"%s\" pelo que aparece no texto.", c.Name, lv.Label),
			"feedback":                 feedbackFor(idx, n, c.Name),
			"confidence":               0.7 + float64(pick(c.Key+text, 25))/100,
			"insufficient_information": false,
		})
	}
	strengths := []string{"O texto tem começo, meio e fim.", "As ideias seguem uma ordem que dá para acompanhar."}
	difficulties := []string{"Algumas frases ficam longas sem pontuação.", "Palavras de ligação se repetem."}
	next := []string{"Troque alguns \"e\" por \"depois\", \"então\" e \"por isso\".", "Releia em voz alta para achar onde falta ponto final."}
	rewrite := "Na reescrita, divida o texto em parágrafos e varie as palavras que ligam as frases."
	if enem {
		strengths = []string{"A tese aparece logo na introdução.", "Há uma proposta de intervenção."}
		difficulties = []string{"Os argumentos precisam de mais repertório.", "A proposta pode detalhar meio e finalidade."}
		next = []string{"Inclua um dado ou exemplo de fonte confiável em cada argumento.", "Na conclusão, diga quem faz, o quê, como e para quê."}
		rewrite = "Reescreva o segundo parágrafo com um repertório que sustente a tese."
	}
	return map[string]any{"criteria": out, "strengths": strengths, "difficulties": difficulties, "next_steps": next,
		"rewrite_guidance": rewrite, "off_topic": false, "off_genre": false}
}

func feedbackFor(idx, n int, name string) string {
	switch {
	case idx >= n-1:
		return "Ótimo trabalho em " + strings.ToLower(name) + ": use isso como modelo."
	case idx >= n/2:
		return "Bom domínio de " + strings.ToLower(name) + ". Dá para ir além com um pouco mais de cuidado."
	default:
		return "Ainda falta firmeza em " + strings.ToLower(name) + ". Escolha um trecho e reescreva prestando atenção só nisso."
	}
}

func transcribe() map[string]any {
	conf := 0.92
	if v, err := strconv.ParseFloat(os.Getenv("MOCK_TRANSCRIPTION_CONFIDENCE"), 64); err == nil {
		conf = v
	}
	lines := []string{
		"(Leitura de exemplo do mock da IA: a foto não foi lida de verdade.)",
		"No domingo fui ao parque com a minha família e levamos uma toalha para fazer piquenique.",
		"Meu irmão trouxe a bola e jogamos até o sol ficar forte, depois comemos sanduíche e fruta.",
		"Quando voltamos para casa, eu estava cansado, mas feliz por ter passado o dia com eles.",
	}
	out := []map[string]any{}
	for _, l := range lines {
		out = append(out, map[string]any{"page": 1, "text": l, "confidence": conf})
	}
	return map[string]any{"lines": out}
}

func sse(w http.ResponseWriter, event, data string) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
}

// stream manda a resposta como a API: um bloco tool_use com o JSON inteiro.
func stream(w http.ResponseWriter, tool, input, usage string) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	sse(w, "message_start", fmt.Sprintf(`{"type":"message_start","message":{"id":"msg_mock","type":"message","role":"assistant","content":[],"model":"mock","stop_reason":null,"usage":%s}}`, usage))
	sse(w, "content_block_start", fmt.Sprintf(`{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_mock","name":%q,"input":{}}}`, tool))
	b, _ := json.Marshal(input)
	sse(w, "content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":%s}}`, b))
	sse(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
	sse(w, "message_delta", `{"type":"message_delta","delta":{"stop_reason":"tool_use","stop_sequence":null},"usage":{"output_tokens":200}}`)
	sse(w, "message_stop", `{"type":"message_stop"}`)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
