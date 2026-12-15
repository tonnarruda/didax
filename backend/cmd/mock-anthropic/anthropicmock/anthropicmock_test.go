package anthropicmock

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(t *testing.T, srv *httptest.Server, tool, text string, stream bool) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"model": "claude-sonnet-5", "stream": stream, "max_tokens": 1000,
		"tools":    []map[string]any{{"name": tool}},
		"messages": []map[string]any{{"role": "user", "content": []map[string]any{{"type": "text", "text": text}}}}})
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/messages", bytes.NewReader(body))
	req.Header.Set("x-api-key", "sk-segredo-nao-pode-ir-ao-log")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// stream lê o SSE e devolve os tipos de evento, o input montado e o stop_reason.
func stream(t *testing.T, r io.Reader) (events []string, input, stop string) {
	t.Helper()
	sc := bufio.NewScanner(r)
	var parts []string
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			events = append(events, strings.TrimPrefix(line, "event: "))
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev struct {
			Delta struct {
				PartialJSON string `json:"partial_json"`
				StopReason  string `json:"stop_reason"`
			} `json:"delta"`
		}
		_ = json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev)
		parts = append(parts, ev.Delta.PartialJSON)
		if ev.Delta.StopReason != "" {
			stop = ev.Delta.StopReason
		}
	}
	return events, strings.Join(parts, ""), stop
}

type stage struct {
	Duration int      `json:"duration_minutes"`
	Skills   []string `json:"skills"`
}

type plan struct {
	Skills []struct {
		Code string `json:"code"`
	} `json:"skills"`
	Stages     []stage  `json:"stages"`
	Objectives []string `json:"objectives"`
}

func total(p plan) int {
	n := 0
	for _, s := range p.Stages {
		n += s.Duration
	}
	return n
}

const lessonPrompt = "<briefing>\n- Carga horária: 50 minutos\n- Habilidades BNCC preferidas:\n  - EF06MA07: frações\n</briefing>\n" +
	"<habilidades_bncc_do_recorte>\n- EF06MA07: frações\n- EF06MA09: fração de quantidade\n- EF06MA07: repetida\n- EF06MA01: naturais\n- EF06MA02: outra\n</habilidades_bncc_do_recorte>"

func TestLessonStream(t *testing.T) {
	var logs bytes.Buffer
	m := New(slog.New(slog.NewTextHandler(&logs, nil)))
	srv := httptest.NewServer(m)
	defer srv.Close()
	resp := post(t, srv, ToolPlan, lessonPrompt, true)
	events, input, stop := stream(t, resp.Body)
	resp.Body.Close()
	if resp.Header.Get("Content-Type") != "text/event-stream" || stop != "tool_use" || events[0] != "message_start" ||
		events[len(events)-1] != "message_stop" {
		t.Fatalf("stream: %v %s", events, stop)
	}
	deltas := 0
	for _, e := range events {
		if e == "content_block_delta" {
			deltas++
		}
	}
	if deltas != 13 { // um por parâmetro de primeiro nível, como a API real
		t.Fatalf("JSON em %d pedaços, quero 13 (um por parâmetro)", deltas)
	}
	var p plan
	if err := json.Unmarshal([]byte(input), &p); err != nil {
		t.Fatalf("input não é JSON: %v\n%s", err, input)
	}
	if len(p.Skills) != 3 || p.Skills[0].Code != "EF06MA07" || p.Skills[1].Code != "EF06MA09" || p.Skills[2].Code != "EF06MA01" ||
		total(p) != 50 || len(p.Objectives) == 0 || p.Stages[0].Skills[0] != "EF06MA07" {
		t.Fatalf("plano = %+v", p)
	}
	// campos obrigatórios, na ordem do schema (o progresso sai nessa ordem)
	last := -1
	for _, key := range []string{`"title"`, `"summary"`, `"objectives"`, `"competencies"`, `"skills"`, `"syllabus"`, `"methodology"`,
		`"stages"`, `"resources"`, `"assessment"`, `"activities"`, `"homework"`, `"notes"`} {
		i := strings.Index(input, key)
		if i <= last {
			t.Fatalf("campo %s ausente ou fora da ordem do schema", key)
		}
		last = i
	}
	if !strings.Contains(input, `"teacher_script"`) || !strings.Contains(input, `"student_action"`) {
		t.Fatal("etapa sem os campos obrigatórios")
	}
	calls := m.Calls()
	if len(calls) != 1 || calls[0].Tool != ToolPlan || !calls[0].Stream || calls[0].Model != "claude-sonnet-5" {
		t.Fatalf("calls = %+v", calls)
	}
	if strings.Contains(logs.String(), "segredo") || !strings.Contains(logs.String(), "nada saiu para a Anthropic") {
		t.Fatalf("log = %s", logs.String())
	}
}

// Encurtar e ampliar mudam a soma das etapas em relação à carga atual (BR-53).
func TestResize(t *testing.T) {
	srv := httptest.NewServer(New(nil))
	defer srv.Close()
	for text, want := range map[string]int{
		"Alteração pedida: Reduza a duração total do plano.\nCarga horária: 60 minutos\nHabilidades BNCC\n- EF06MA07": 30,
		"Alteração pedida: Amplie a duração total do plano.\nCarga horária: 60 minutos\n- EF06MA07":                   120,
		"Alteração pedida: Amplie a duração total do plano.\nCarga horária: 1000 minutos\n- EF06MA07":                 1440,
		"Alteração pedida: Reescreva.\nCarga horária: 45 minutos\n- EF06MA07":                                         45,
	} {
		resp := post(t, srv, ToolPlan, text, true)
		_, input, _ := stream(t, resp.Body)
		resp.Body.Close()
		var p plan
		_ = json.Unmarshal([]byte(input), &p)
		if total(p) != want {
			t.Fatalf("%q → %d, quero %d", text[:40], total(p), want)
		}
	}
}

func TestAnnualAndClarify(t *testing.T) {
	srv := httptest.NewServer(New(nil))
	defer srv.Close()
	resp := post(t, srv, ToolAnnual, "- Período: bimestres\n- EF06MA09: fração", true)
	_, input, _ := stream(t, resp.Body)
	resp.Body.Close()
	var a struct {
		Periods []struct {
			Units []struct {
				Skills []struct {
					Code string `json:"code"`
				} `json:"skills"`
			} `json:"units"`
		} `json:"periods"`
	}
	if err := json.Unmarshal([]byte(input), &a); err != nil || len(a.Periods) != 6 || a.Periods[0].Units[0].Skills[0].Code != "EF06MA09" {
		t.Fatalf("anual = %+v %v", a, err)
	}
	resp = post(t, srv, ToolClarify, "tema", false) // sem stream: mensagem JSON
	var msg struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type  string          `json:"type"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&msg)
	resp.Body.Close()
	if msg.StopReason != "tool_use" || msg.Content[0].Name != ToolClarify || !strings.Contains(string(msg.Content[0].Input), `"questions"`) {
		t.Fatalf("esclarecimento = %+v", msg)
	}
}

// Marcadores de falha para o QA manual.
func TestFaults(t *testing.T) {
	srv := httptest.NewServer(New(nil))
	defer srv.Close()
	resp := post(t, srv, ToolPlan, "tema [mock:503]", true)
	resp.Body.Close()
	if resp.StatusCode != 529 {
		t.Fatalf("503 → %d", resp.StatusCode)
	}
	for marker, wantStop := range map[string]string{"[mock:recusa]": "refusal", "[mock:max_tokens]": "max_tokens"} {
		resp := post(t, srv, ToolPlan, "tema "+marker+"\n- EF06MA07", true)
		events, input, stop := stream(t, resp.Body)
		resp.Body.Close()
		if stop != wantStop {
			t.Fatalf("%s → %s %v", marker, stop, events)
		}
		if marker == "[mock:recusa]" && input != "" {
			t.Fatal("recusa com ferramenta")
		}
	}
	resp = post(t, srv, ToolPlan, "tema [mock:invalido]\n- EF06MA07", true)
	_, input, _ := stream(t, resp.Body)
	resp.Body.Close()
	var p plan
	_ = json.Unmarshal([]byte(input), &p)
	if len(p.Stages) != 0 || len(p.Skills) != 0 {
		t.Fatalf("inválido = %+v", p)
	}
	resp = post(t, srv, ToolAnnual, "[mock:invalido]", true)
	_, input, _ = stream(t, resp.Body)
	resp.Body.Close()
	if !strings.Contains(input, `"periods":[]`) {
		t.Fatalf("anual inválido = %s", input)
	}
	calls := m(t, srv)
	if calls[0].Fault != "503" {
		t.Fatalf("fault = %+v", calls[0])
	}
}

func m(t *testing.T, srv *httptest.Server) []Call {
	t.Helper()
	resp, err := http.Get(srv.URL + "/mock/calls")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var calls []Call
	if err := json.NewDecoder(resp.Body).Decode(&calls); err != nil {
		t.Fatal(err)
	}
	return calls
}

func TestBadRequests(t *testing.T) {
	srv := httptest.NewServer(New(nil))
	defer srv.Close()
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, "/v1/messages", "", 404},
		{http.MethodPost, "/v1/complete", "{}", 404},
		{http.MethodPost, "/v1/messages", "{", 400},
		{http.MethodPost, "/v1/messages", `{"tools":[]}`, 400},
		{http.MethodPost, "/v1/messages", `{"tools":[{"name":"outra"}],"messages":[]}`, 400},
	} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, strings.NewReader(c.body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != c.status {
			t.Fatalf("%s %s %s → %d", c.method, c.path, c.body, resp.StatusCode)
		}
	}
}

func TestParameterChunks(t *testing.T) {
	got := parameterChunks(`{"a":1,"b":{"c":[1,2]},"d":"x"}`)
	want := []string{`{"a":1`, `,"b":{"c":[1,2]}`, `,"d":"x"}`}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%q", got)
	}
	if got := parameterChunks(`{}`); len(got) != 1 || got[0] != "{}" {
		t.Fatalf("vazio: %q", got)
	}
	if got := parameterChunks(`[1]`); len(got) != 1 || got[0] != "[1]" {
		t.Fatalf("não objeto: %q", got)
	}
}
