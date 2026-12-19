package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func directorHeaders() map[string]string {
	return map[string]string{
		httpapi.HeaderUser:   "usr_diretor",
		httpapi.HeaderName:   "Dir. Davi",
		httpapi.HeaderRole:   "diretor",
		httpapi.HeaderTenant: "sch_a",
	}
}

// F1-01: a direção lê a escola inteira (D3) e não muda nada da escola.
func TestDirectorReadsSchoolAndWritesNothing(t *testing.T) {
	a := newAPI(t)
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "subject": "Ciências"}))["id"].(string)
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"})
	stu := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
	asm := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova", "subject": "Ciências",
		"class_ids": []string{classID}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}))["id"].(string)
	a.do(http.MethodPost, "/v1/assessments/"+asm+"/publish", nil)
	sub := decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": classID, "student_id": stu, "student_name": "Lucas"}))["id"].(string)
	d := directorHeaders()

	// Lê a escola inteira, inclusive o que é da professora.
	for path, want := range map[string]int{
		"/v1/classes":                                            http.StatusOK,
		"/v1/classes/" + classID:                                 http.StatusOK,
		"/v1/classes/" + classID + "/attendance":                 http.StatusOK,
		"/v1/assessments/" + asm:                                 http.StatusOK,
		"/v1/corrections?class_id=" + classID:                    http.StatusOK,
		"/v1/reports/summary":                                    http.StatusOK,
		"/v1/coordenador/home":                                   http.StatusOK,
		"/v1/school-history":                                     http.StatusOK,
		"/v1/school/teachers":                                    http.StatusOK,
		"/v1/classes/" + classID + "/gradebook?period_id=2026-2": http.StatusOK,
	} {
		if rec := a.doAs(http.MethodGet, path, nil, d); rec.Code != want {
			t.Errorf("diretor GET %s = %d, quer %d (%s)", path, rec.Code, want, rec.Body)
		}
	}
	if items := decode(t, a.doAs(http.MethodGet, "/v1/classes", nil, d))["items"].([]any); len(items) != 1 {
		t.Fatalf("diretor vê as turmas da escola: %v", items)
	}
	if p := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, d))["permissions"].(map[string]any); p["edit"] != false || p["enroll"] != true || p["teachers"] != false || p["status"] != false || p["archive"] != false {
		// SPEC-025: a direção matricula (cadastro do aluno), mas não monta a turma.
		t.Fatalf("permissões do diretor na turma = %v", p)
	}

	// Não escreve nada da escola, fora o cadastro e a matrícula de alunos
	// (SPEC-025: a direção também matricula).
	writes := []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/v1/classes", map[string]any{"name": "8º A"}},
		{http.MethodPatch, "/v1/classes/" + classID, map[string]any{"name": "7º A (tarde)"}},
		{http.MethodPut, "/v1/classes/" + classID + "/attendance", map[string]any{"date": "2026-05-19", "marks": []map[string]any{{"student_id": stu, "present": true}}}},
		{http.MethodPut, "/v1/classes/" + classID + "/status", map[string]any{"status": "ended"}},
		{http.MethodPost, "/v1/classes/" + classID + "/teachers", map[string]any{"teacher_id": "usr_ana", "subject": "Artes"}},
		{http.MethodPost, "/v1/assessments", map[string]any{"title": "X", "class_ids": []string{classID}}},
		{http.MethodPost, "/v1/corrections/" + sub + "/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 9}}}},
		{http.MethodPost, "/v1/classes/" + classID + "/gradebook/close", map[string]any{"period_id": "2026-2"}},
		{http.MethodPut, "/v1/terms/2026", map[string]any{"min_grade": 5}},
	}
	for _, w := range writes {
		rec := a.doAs(w.method, w.path, w.body, d)
		if rec.Code != http.StatusForbidden && rec.Code != http.StatusNotFound {
			t.Errorf("diretor %s %s = %d, quer 403/404 (%s)", w.method, w.path, rec.Code, rec.Body)
		}
	}
}

// F1-01: tela inicial da direção, com o mesmo cálculo da tela de Relatórios.
func TestDirectorIndicators(t *testing.T) {
	a := newAPI(t)
	mk := func(name string, points float64) string {
		id := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": name, "subject": "Ciências"}))["id"].(string)
		a.do(http.MethodPost, "/v1/classes/"+id+"/students", map[string]any{"name": "Aluno " + name})
		stu := decode(t, a.do(http.MethodGet, "/v1/classes/"+id, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
		asm := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova " + name, "subject": "Ciências",
			"class_ids": []string{id}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}))["id"].(string)
		a.do(http.MethodPost, "/v1/assessments/"+asm+"/publish", nil)
		sub := decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": id, "student_id": stu, "student_name": "x"}))["id"].(string)
		a.do(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": points}}})
		return id
	}
	good, bad, ended := mk("6º A", 9), mk("6º B", 4), mk("6º C", 2)
	a.doAs(http.MethodPut, "/v1/classes/"+ended+"/status", map[string]any{"status": "ended"}, adminHeaders())

	// F1-11: a tela da direção lê o serviço de indicadores (F1-08).
	rec := a.doAs(http.MethodGet, "/v1/analytics", nil, directorHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("indicadores da direção = %d %s", rec.Code, rec.Body)
	}
	h := decode(t, rec)
	o := h["overview"].(map[string]any)
	if o["classes"].(float64) != 2 || o["inactive_classes"].(float64) != 1 || o["enrolled"].(float64) != 2 || o["attention"].(float64) != 1 || o["average"].(float64) != 6.5 {
		t.Fatalf("números da escola = %v", o)
	}
	rows := h["by_class"].([]any)
	if len(rows) != 2 {
		t.Fatalf("turmas (sem a encerrada) = %v", rows)
	}
	for _, r := range rows {
		g := r.(map[string]any)
		if (g["key"] == bad && g["attention"].(float64) != 1) || (g["key"] == good && g["average"].(float64) != 9) || g["key"] == ended {
			t.Fatalf("turma = %v", g)
		}
	}
	// No ano todo, o mesmo número da tela de Relatórios.
	year := decode(t, a.doAs(http.MethodGet, "/v1/analytics?period=2026", nil, directorHeaders()))["overview"].(map[string]any)
	rep := decode(t, a.doAs(http.MethodGet, "/v1/reports/summary", nil, directorHeaders()))
	if rep["avg_score"] != year["average"] {
		t.Fatalf("média da direção %v diferente da de Relatórios %v", year["average"], rep["avg_score"])
	}
}
