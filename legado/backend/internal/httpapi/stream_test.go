package httpapi_test

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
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

// Progresso por questão: ?stream=1 em questões e provas manda {done,total}
// a cada questão escrita e o resultado no fim.
func TestQuestionAndAssessmentGenerateStreamItemProgress(t *testing.T) {
	a := newAPI(t)
	body := map[string]any{"subject": "Matemática", "grade": "5º ano", "theme": "Frações", "count": 3}
	for _, tc := range []struct {
		path  string
		check func(map[string]any) bool
	}{
		{"/v1/questions/generate", func(r map[string]any) bool { items, _ := r["items"].([]any); return len(items) == 3 }},
		{"/v1/assessments/generate", func(r map[string]any) bool { return r["id"] != nil }},
	} {
		rec := a.do(http.MethodPost, tc.path+"?stream=1", body)
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
			t.Fatalf("%s: status %d content-type %q", tc.path, rec.Code, rec.Header().Get("Content-Type"))
		}
		events := readSSE(t, rec.Body.String())
		var dones []string
		for _, ev := range events[:len(events)-1] {
			var p struct {
				Done, Total int
				Retry       bool
			}
			if ev.name != "progress" || json.Unmarshal([]byte(ev.data), &p) != nil || p.Total != 3 || p.Retry {
				t.Fatalf("%s: evento inesperado %+v", tc.path, ev)
			}
			dones = append(dones, strconv.Itoa(p.Done))
		}
		if strings.Join(dones, ",") != "0,1,2,3" {
			t.Errorf("%s: done = %v, quer 0,1,2,3", tc.path, dones)
		}
		last := events[len(events)-1]
		var result map[string]any
		if last.name != "result" || json.Unmarshal([]byte(last.data), &result) != nil || !tc.check(result) {
			t.Fatalf("%s: último evento = %+v", tc.path, last)
		}

		// Falsificação: briefing inválido falha antes do stream e segue JSON 422.
		rec = a.do(http.MethodPost, tc.path+"?stream=1", map[string]any{"subject": "Matemática", "count": 3})
		if rec.Code != http.StatusUnprocessableEntity || strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
			t.Fatalf("%s: validação com stream: %d %q", tc.path, rec.Code, rec.Header().Get("Content-Type"))
		}
		// Sem ?stream=1, nada muda: 201 com JSON.
		if rec := a.do(http.MethodPost, tc.path, body); rec.Code != http.StatusCreated {
			t.Fatalf("%s: sem stream = %d", tc.path, rec.Code)
		}
	}
}
