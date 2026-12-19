package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func TestGradebookHTTP(t *testing.T) {
	a := newAPI(t) // relógio fixo em 2026-05-20: 2º bimestre no padrão

	// Ano letivo padrão para qualquer usuário da escola.
	term := decode(t, a.do(http.MethodGet, "/v1/terms", nil))
	if term["custom"] != false || term["current_period_id"] != "2026-2" || len(term["periods"].([]any)) != 4 {
		t.Fatalf("ano padrão = %v", term)
	}
	// Professor não configura o ano; coordenação sim.
	body := map[string]any{"min_grade": 7, "min_attendance": 75, "periods": []map[string]any{
		{"name": "1º trimestre", "start": "2026-02-01", "end": "2026-05-10"},
		{"name": "2º trimestre", "start": "2026-05-11", "end": "2026-08-31"},
		{"name": "3º trimestre", "start": "2026-09-01", "end": "2026-12-15"},
	}}
	if rec := a.do(http.MethodPut, "/v1/terms/2026", body); rec.Code != http.StatusForbidden {
		t.Fatalf("professor PUT /terms = %d", rec.Code)
	}
	rec := a.doAs(http.MethodPut, "/v1/terms/2026", body, coordHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("coord PUT /terms = %d, %s", rec.Code, rec.Body)
	}

	cls := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "6º A", "grade": "6º ano", "subject": "Matemática"}))
	classID := cls["id"].(string)
	for _, n := range []string{"Ana", "Bia"} {
		if rec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": n}); rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
			t.Fatalf("aluno %s = %d, %s", n, rec.Code, rec.Body)
		}
	}
	students := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)
	ana := students[0].(map[string]any)["id"].(string)
	bia := students[1].(map[string]any)["id"].(string)

	newAsm := func(title, kind string, extra map[string]any) string {
		req := map[string]any{"title": title, "subject": "Matemática", "grade": "6º ano", "kind": kind, "class_ids": []string{classID},
			"items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}
		for k, v := range extra {
			req[k] = v
		}
		rec := a.do(http.MethodPost, "/v1/assessments", req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("avaliação %s = %d, %s", title, rec.Code, rec.Body)
		}
		got := decode(t, rec)
		if rec := a.do(http.MethodPost, "/v1/assessments/"+got["id"].(string)+"/publish", nil); rec.Code != http.StatusOK {
			t.Fatalf("publicar %s = %d", title, rec.Code)
		}
		return got["id"].(string)
	}
	prova := newAsm("Prova", "prova", nil)
	simu := newAsm("Simulado", "simulado", nil)
	outra := newAsm("Prova do 1º tri", "prova", map[string]any{"period_id": "2026-1"})
	if rec := a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "X", "subject": "M", "grade": "6", "period_id": "2026-9",
		"items": []map[string]any{{"prompt": "x", "type": "open", "points": 1}}}); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("período inexistente = %d", rec.Code)
	}
	if got := decode(t, a.do(http.MethodGet, "/v1/assessments/"+prova, nil)); got["period_id"] != "2026-2" {
		t.Fatalf("período padrão da avaliação = %v, quer 2026-2 (hoje, no trimestre configurado)", got["period_id"])
	}

	// Prova com uma discursiva de 10 pontos: os pontos dela são a nota.
	grade := func(asm, stu string, score float64) {
		sub := decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": classID, "student_id": stu, "student_name": stu}))
		if rec := a.do(http.MethodPost, "/v1/corrections/"+sub["id"].(string)+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": score}}, "feedback": "ok"}); rec.Code != http.StatusOK {
			t.Fatalf("corrigir = %d, %s", rec.Code, rec.Body)
		}
	}
	grade(prova, ana, 8)
	grade(simu, ana, 1)  // fora da média
	grade(outra, ana, 2) // outro período
	grade(prova, bia, 5)
	a.do(http.MethodPut, "/v1/classes/"+classID+"/attendance", map[string]any{"date": "2026-05-12",
		"marks": []map[string]any{{"student_id": ana, "present": true}, {"student_id": bia, "present": false}}})

	got := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID+"/gradebook", nil))
	if got["period"].(map[string]any)["id"] != "2026-2" || got["min_grade"] != float64(7) {
		t.Fatalf("período/mínimo = %v / %v", got["period"], got["min_grade"])
	}
	rows := map[string]map[string]any{}
	for _, r := range got["students"].([]any) {
		m := r.(map[string]any)
		rows[m["id"].(string)] = m
	}
	if rows[ana]["average"] != float64(8) || rows[ana]["attendance"] != float64(100) || rows[ana]["below_grade"] != false {
		t.Fatalf("Ana = %v", rows[ana])
	}
	if rows[bia]["average"] != float64(5) || rows[bia]["below_grade"] != true || rows[bia]["low_attendance"] != true {
		t.Fatalf("Bia = %v", rows[bia])
	}
	// No 1º trimestre, só a prova daquele período.
	first := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID+"/gradebook?period_id=2026-1", nil))
	for _, r := range first["students"].([]any) {
		if m := r.(map[string]any); m["id"] == ana && m["average"] != float64(2) {
			t.Fatalf("Ana no 1º tri = %v", m["average"])
		}
	}
	// Coordenação vê; aluno não.
	if rec := a.doAs(http.MethodGet, "/v1/classes/"+classID+"/gradebook", nil, coordHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("coord = %d", rec.Code)
	}
	aluno := map[string]string{httpapi.HeaderUser: ana, httpapi.HeaderName: "Ana", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	if rec := a.doAs(http.MethodGet, "/v1/classes/"+classID+"/gradebook", nil, aluno); rec.Code != http.StatusNotFound {
		t.Fatalf("aluno vendo o boletim da turma = %d", rec.Code)
	}
	// Reduzir para 1 período quando há avaliação no 2º: recusado.
	shrink := map[string]any{"min_grade": 7, "min_attendance": 75, "periods": []map[string]any{{"name": "Ano", "start": "2026-02-01", "end": "2026-12-15"}}}
	if rec := a.doAs(http.MethodPut, "/v1/terms/2026", shrink, coordHeaders()); rec.Code != http.StatusConflict {
		t.Fatalf("período órfão = %d, %s", rec.Code, rec.Body)
	}
}
