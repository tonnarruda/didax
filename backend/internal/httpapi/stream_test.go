package httpapi_test

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sseEvent struct{ name, data string }

func readSSE(t *testing.T, body string) []sseEvent {
	t.Helper()
	var out []sseEvent
	var cur sseEvent
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			cur.data = strings.TrimPrefix(line, "data: ")
		case line == "" && cur.name != "":
			out = append(out, cur)
			cur = sseEvent{}
		}
	}
	return out
}

// P2.4: com ?stream=1 o generate manda o progresso por seção e o plano no fim.
func TestGenerateStreamsProgress(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate?stream=1", map[string]any{
		"subject": "Matemática", "grade": "5º ano", "theme": "Frações",
	})
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("status %d content-type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	events := readSSE(t, rec.Body.String())
	var sections []string
	for _, ev := range events[:len(events)-1] {
		if ev.name != "progress" {
			t.Fatalf("evento inesperado antes do fim: %+v", ev)
		}
		var p map[string]string
		_ = json.Unmarshal([]byte(ev.data), &p)
		sections = append(sections, p["section"])
	}
	if strings.Join(sections, ",") != "title,objectives,skills,stages,assessment,notes" {
		t.Errorf("seções = %v", sections)
	}
	last := events[len(events)-1]
	var plan map[string]any
	if last.name != "plan" || json.Unmarshal([]byte(last.data), &plan) != nil || plan["id"] == nil {
		t.Fatalf("último evento = %+v", last)
	}

	// Falsificação: erro de validação acontece antes do stream e continua 422 JSON.
	rec = a.do(http.MethodPost, "/v1/lesson-plans/generate?stream=1", map[string]any{"grade": "5º ano"})
	if rec.Code != http.StatusUnprocessableEntity || strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("validação com stream: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	// Sem ?stream=1, nada muda: 201 com JSON.
	if rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{"subject": "Matemática", "grade": "5º ano", "theme": "Frações"}); rec.Code != http.StatusCreated {
		t.Fatalf("sem stream: %d", rec.Code)
	}
	_ = httptest.NewRecorder
}
