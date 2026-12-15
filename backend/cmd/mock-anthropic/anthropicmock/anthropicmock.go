// Package anthropicmock imita a API de Mensagens da Anthropic para o Didax
// (SPEC-004 NF-11): POST /v1/messages com streaming SSE e a ferramenta forçada,
// para as 5 ações (esclarecer, gerar aula, gerar anual, revisar aula, revisar
// anual). Nenhuma chamada sai da máquina. Os testes de ponta a ponta usam o
// handler direto; o QA manual, o binário cmd/mock-anthropic.
//
// A resposta é montada a partir do pedido: os códigos BNCC vêm do próprio texto
// (a lista do recorte ou o plano atual), a carga horária de "Carga horária: N
// minutos", e encurtar/ampliar mudam a soma das etapas. Marcadores no texto do
// professor (tema, orientação) forçam falhas para o QA:
//
//	[mock:503]        529 overloaded (a API responde 503 ao cliente)
//	[mock:recusa]     stop_reason refusal (502)
//	[mock:max_tokens] stop_reason max_tokens (502)
//	[mock:invalido]   ferramenta com o plano vazio (502 depois das guardas)
//	[mock:lento]      espera 3 s antes de responder
package anthropicmock

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Nomes das ferramentas (os do adaptador, internal/llm/schemas.go).
const (
	ToolPlan    = "emitir_plano_de_aula"
	ToolAnnual  = "emitir_plano_anual"
	ToolClarify = "emitir_perguntas"
)

// Call é um pedido recebido, para o log e para os testes.
type Call struct {
	Model  string    `json:"model"`
	Tool   string    `json:"tool"`
	Stream bool      `json:"stream"`
	Fault  string    `json:"fault,omitempty"`
	At     time.Time `json:"at"`
}

// Server é o mock. ChunkDelay espaça os parâmetros no stream, para o progresso
// aparecer na tela no QA manual.
type Server struct {
	ChunkDelay time.Duration
	Log        *slog.Logger
	mu         sync.Mutex
	calls      []Call
}

// New cria o mock.
func New(log *slog.Logger) *Server {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Server{Log: log}
}

// Calls devolve os pedidos recebidos.
func (s *Server) Calls() []Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Call(nil), s.calls...)
}

type request struct {
	Model  string `json:"model"`
	Stream bool   `json:"stream"`
	Tools  []struct {
		Name string `json:"name"`
	} `json:"tools"`
	Messages []struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"messages"`
}

// ServeHTTP atende POST /v1/messages e GET /mock/calls.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/mock/calls":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.Calls())
		return
	case r.Method != http.MethodPost || r.URL.Path != "/v1/messages":
		apiError(w, http.StatusNotFound, "not_found_error", "rota não imitada pelo mock")
		return
	}
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Tools) == 0 {
		apiError(w, http.StatusBadRequest, "invalid_request_error", "o mock espera um pedido com ferramenta")
		return
	}
	var text strings.Builder
	for _, m := range req.Messages {
		for _, c := range m.Content {
			text.WriteString(c.Text)
			text.WriteByte('\n')
		}
	}
	prompt := text.String()
	call := Call{Model: req.Model, Tool: req.Tools[0].Name, Stream: req.Stream, Fault: fault(prompt), At: time.Now().UTC()}
	s.mu.Lock()
	s.calls = append(s.calls, call)
	s.mu.Unlock()
	// Nunca registra cabeçalhos: a chave chegaria ao log.
	s.Log.Info("mock-anthropic: pedido atendido localmente, nada saiu para a Anthropic",
		"tool", call.Tool, "model", call.Model, "stream", call.Stream, "fault", call.Fault)

	if call.Fault == "lento" {
		time.Sleep(3 * time.Second)
	}
	if call.Fault == "503" {
		apiError(w, 529, "overloaded_error", "mock: sobrecarregado")
		return
	}
	input, err := toolInput(call.Tool, prompt, call.Fault == "invalido")
	if err != nil {
		apiError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	stop := "tool_use"
	switch call.Fault {
	case "recusa":
		stop, input = "refusal", ""
	case "max_tokens":
		stop = "max_tokens"
	}
	inTokens, outTokens := len(prompt)/4+1, len(input)/3+1
	if !req.Stream {
		s.writeMessage(w, req.Model, call.Tool, input, stop, inTokens, outTokens)
		return
	}
	s.writeStream(w, req.Model, call.Tool, input, stop, inTokens, outTokens)
}

var faultRe = regexp.MustCompile(`\[mock:(503|recusa|max_tokens|invalido|lento)\]`)

func fault(prompt string) string {
	if m := faultRe.FindStringSubmatch(prompt); m != nil {
		return m[1]
	}
	return ""
}

func apiError(w http.ResponseWriter, status int, kind, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]string{"type": kind, "message": msg}})
}

func usage(in, out int) map[string]any {
	return map[string]any{"input_tokens": in, "output_tokens": out, "cache_read_input_tokens": 0, "cache_creation_input_tokens": 0}
}

func (s *Server) writeMessage(w http.ResponseWriter, model, tool, input, stop string, in, out int) {
	content := []any{}
	if input != "" {
		content = append(content, map[string]any{"type": "tool_use", "id": "toolu_mock", "name": tool, "input": json.RawMessage(input)})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": "msg_mock", "type": "message", "role": "assistant", "model": model,
		"content": content, "stop_reason": stop, "usage": usage(in, out)})
}

func (s *Server) writeStream(w http.ResponseWriter, model, tool, input, stop string, in, out int) {
	w.Header().Set("Content-Type", "text/event-stream")
	flusher, _ := w.(http.Flusher)
	send := func(event string, data any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		if flusher != nil {
			flusher.Flush()
		}
	}
	send("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": "msg_mock", "type": "message",
		"role": "assistant", "model": model, "content": []any{}, "stop_reason": nil, "usage": usage(in, 1)}})
	if input != "" {
		send("content_block_start", map[string]any{"type": "content_block_start", "index": 0,
			"content_block": map[string]any{"type": "tool_use", "id": "toolu_mock", "name": tool, "input": map[string]any{}}})
		for _, piece := range parameterChunks(input) {
			send("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0,
				"delta": map[string]any{"type": "input_json_delta", "partial_json": piece}})
			if s.ChunkDelay > 0 {
				time.Sleep(s.ChunkDelay)
			}
		}
		send("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
	}
	send("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": stop}, "usage": map[string]any{"output_tokens": out}})
	send("message_stop", map[string]any{"type": "message_stop"})
}

// parameterChunks parte o input da ferramenta como a API real entrega: cada
// parâmetro de primeiro nível inteiro num pedaço (sem eager_input_streaming a
// API segura o parâmetro até terminar). Um mock que fatiasse em bytes provaria
// um progresso mais fino do que o real.
func parameterChunks(input string) []string {
	dec := json.NewDecoder(strings.NewReader(input))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return []string{input}
	}
	var out []string
	sep := "{"
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return []string{input}
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return []string{input}
		}
		k, _ := json.Marshal(key)
		out = append(out, sep+string(k)+":"+string(raw))
		sep = ","
	}
	if len(out) == 0 {
		return []string{"{}"}
	}
	out[len(out)-1] += "}"
	return out
}

// --- conteúdo -------------------------------------------------------------------------------

var (
	codeRe     = regexp.MustCompile(`\b(?:EF|EM|EI)\d{2}[A-Z]{2,4}\d{2,3}[A-Z]?\b`)
	durationRe = regexp.MustCompile(`Carga horária: (\d+) minutos`)
)

// codes são os códigos BNCC citados no pedido, na ordem, sem repetição (até 3).
func codes(prompt string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range codeRe.FindAllString(prompt, -1) {
		if !seen[c] && len(out) < 3 {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func duration(prompt string) int {
	if m := durationRe.FindStringSubmatch(prompt); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return n
		}
	}
	return 50
}

type ref struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

func refs(cs []string) []ref {
	out := []ref{}
	for _, c := range cs {
		out = append(out, ref{Code: c, Description: "habilidade " + c})
	}
	return out
}

func toolInput(tool, prompt string, empty bool) (string, error) {
	var v any
	switch tool {
	case ToolClarify:
		v = map[string]any{"questions": []map[string]any{
			{"question": "Qual o foco principal da aula?", "options": []string{"Conceitos", "Exercícios", "Aplicação no cotidiano"}},
			{"question": "Como a turma costuma trabalhar melhor?", "options": []string{"Individualmente", "Em duplas", "Em grupos"}},
		}}
	case ToolPlan:
		v = lessonPlan(prompt, empty)
	case ToolAnnual:
		v = annualPlan(prompt, empty)
	default:
		return "", fmt.Errorf("ferramenta %q não imitada", tool)
	}
	b, err := json.Marshal(v)
	return string(b), err
}

// Os tipos abaixo seguem a ordem dos campos do schema (internal/llm/schemas.go):
// o modelo escreve nessa ordem, e o progresso (FR-69) aparece nela.

type stageJSON struct {
	Name          string   `json:"name"`
	Duration      int      `json:"duration_minutes"`
	Description   string   `json:"description"`
	TeacherScript string   `json:"teacher_script"`
	StudentAction string   `json:"student_action"`
	Skills        []string `json:"skills"`
}

type activityJSON struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration_minutes"`
}

type lessonJSON struct {
	Title        string         `json:"title"`
	Summary      string         `json:"summary"`
	Objectives   []string       `json:"objectives"`
	Competencies []ref          `json:"competencies"`
	Skills       []ref          `json:"skills"`
	Syllabus     string         `json:"syllabus"`
	Methodology  string         `json:"methodology"`
	Stages       []stageJSON    `json:"stages"`
	Resources    []string       `json:"resources"`
	Assessment   []string       `json:"assessment"`
	Activities   []activityJSON `json:"activities"`
	Homework     string         `json:"homework"`
	Notes        string         `json:"notes"`
}

type unitJSON struct {
	Title       string   `json:"title"`
	Contents    []string `json:"contents"`
	Skills      []ref    `json:"skills"`
	Lessons     int      `json:"lessons"`
	Methodology string   `json:"methodology"`
}

type periodJSON struct {
	Name       string     `json:"name"`
	Units      []unitJSON `json:"units"`
	Assessment []string   `json:"assessment"`
}

type annualJSON struct {
	Title        string       `json:"title"`
	Summary      string       `json:"summary"`
	Objectives   []string     `json:"objectives"`
	Competencies []ref        `json:"competencies"`
	Periods      []periodJSON `json:"periods"`
	Resources    []string     `json:"resources"`
	Notes        string       `json:"notes"`
}

func orEmpty(cs []string) []string {
	if cs == nil {
		return []string{}
	}
	return cs
}

func lessonPlan(prompt string, empty bool) lessonJSON {
	cs := orEmpty(codes(prompt))
	total := duration(prompt)
	switch {
	case strings.Contains(prompt, "Reduza a duração total"):
		total = max(total/2, 2)
	case strings.Contains(prompt, "Amplie a duração total"):
		total = min(total*2, 24*60)
	}
	first := max(total/3, 1)
	plan := lessonJSON{
		Title: "Plano do mock", Summary: "Plano montado pelo mock local.", Objectives: []string{"Compreender o conteúdo da aula"},
		Competencies: []ref{{Code: "CG02", Description: "Pensamento científico, crítico e criativo"}}, Skills: refs(cs),
		Syllabus: "Conteúdo da aula.", Methodology: "Aula dialogada com prática.",
		Stages: []stageJSON{
			{Name: "Abertura", Duration: first, Description: "Problematização com uma situação do cotidiano.",
				TeacherScript: `"O que vocês já sabem sobre isso?"`, StudentAction: "Respondem e levantam hipóteses.", Skills: cs},
			{Name: "Desenvolvimento", Duration: total - first, Description: "Exploração guiada e prática em duplas.",
				TeacherScript: `"Vamos testar a hipótese de vocês."`, StudentAction: "Resolvem os desafios propostos.", Skills: cs},
		},
		Resources: []string{"Quadro", "Folhas de exercício"}, Assessment: []string{"Participação", "Resolução dos desafios"},
		Activities: []activityJSON{{Title: "Desafio em dupla", Description: "Resolver três problemas.", Duration: 15}},
		Homework:   "Lista curta de exercícios.", Notes: "Gerado pelo mock local.",
	}
	if empty {
		plan.Objectives, plan.Skills, plan.Stages, plan.Competencies = []string{}, []ref{}, []stageJSON{}, []ref{}
	}
	return plan
}

func annualPlan(prompt string, empty bool) annualJSON {
	cs := codes(prompt)
	periods := []periodJSON{}
	if !empty {
		for i := 1; i <= 6; i++ { // o servidor corta no número de períodos do briefing
			periods = append(periods, periodJSON{Name: fmt.Sprintf("Período %d", i), Assessment: []string{"Avaliação do período"},
				Units: []unitJSON{{Title: fmt.Sprintf("Unidade %d", i), Contents: []string{"Conteúdo da unidade"},
					Skills: refs(cs), Lessons: 8, Methodology: "Sequência didática"}}})
		}
	}
	return annualJSON{Title: "Plano anual do mock", Summary: "Ano organizado pelo mock local.",
		Objectives: []string{"Desenvolver as habilidades do ano"}, Competencies: []ref{{Code: "CG02", Description: "Pensamento científico"}},
		Periods: periods, Resources: []string{"Livro didático"}, Notes: "Gerado pelo mock local."}
}
