package httpapi_test

import (
	"net/http"
	"testing"
)

// F1-05: o histórico da turma pede só as avaliações dela, em vez de baixar as
// da escola toda e descartar no navegador.
func TestListAssessmentsByClass(t *testing.T) {
	a := newAPI(t)
	newClass := func(name string) string {
		return decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": name}))["id"].(string)
	}
	a6, b6, empty := newClass("6º A"), newClass("6º B"), newClass("6º C")
	newExam := func(title string, classes ...string) {
		rec := a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": title, "subject": "Geografia", "grade": "6º ano",
			"class_ids": classes, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}})
		if rec.Code != http.StatusCreated {
			t.Fatalf("prova %s = %d %s", title, rec.Code, rec.Body)
		}
	}
	newExam("Só da A", a6)
	newExam("Da A e da B", a6, b6)
	newExam("Só da B", b6)

	titles := func(path string, headers map[string]string) map[string]bool {
		var rec = a.do(http.MethodGet, path, nil)
		if headers != nil {
			rec = a.doAs(http.MethodGet, path, nil, headers)
		}
		out := map[string]bool{}
		for _, x := range decode(t, rec)["items"].([]any) {
			out[x.(map[string]any)["title"].(string)] = true
		}
		return out
	}
	if got := titles("/v1/assessments?class_id="+a6, nil); len(got) != 2 || !got["Só da A"] || !got["Da A e da B"] {
		t.Fatalf("turma A (professor) = %v", got)
	}
	if got := titles("/v1/assessments?class_id="+b6, coordHeaders()); len(got) != 2 || !got["Só da B"] || !got["Da A e da B"] {
		t.Fatalf("turma B (coordenação) = %v", got)
	}
	if got := titles("/v1/assessments?class_id="+empty, nil); len(got) != 0 {
		t.Fatalf("turma sem prova = %v", got)
	}
	if got := titles("/v1/assessments", nil); len(got) != 3 {
		t.Fatalf("sem filtro continua listando tudo = %v", got)
	}
}
