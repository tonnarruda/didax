package httpapi_test

import (
	"net/http"
	"testing"
)

// F1-03: turma encerrada fica só leitura em chamada, alunos e dados (nota
// continua), sai dos indicadores, e a arquivada some da lista padrão.
func TestClassStatus(t *testing.T) {
	a := newAPI(t)
	newClass := func(name string) (string, string) {
		id := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": name, "subject": "Ciências"}))["id"].(string)
		a.do(http.MethodPost, "/v1/classes/"+id+"/students", map[string]any{"name": "Aluno " + name})
		stu := decode(t, a.do(http.MethodGet, "/v1/classes/"+id, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
		return id, stu
	}
	ended, endedStu := newClass("6º A")
	active, activeStu := newClass("6º B")
	lowGrade := func(classID, stu string) string {
		asm := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova " + classID, "subject": "Ciências",
			"class_ids": []string{classID}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}))["id"].(string)
		a.do(http.MethodPost, "/v1/assessments/"+asm+"/publish", nil)
		sub := decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": classID, "student_id": stu, "student_name": "x"}))["id"].(string)
		if rec := a.do(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 3}}, "feedback": "x"}); rec.Code != http.StatusOK {
			t.Fatalf("nota = %d", rec.Code)
		}
		return sub
	}
	subEnded := lowGrade(ended, endedStu)
	lowGrade(active, activeStu)

	// SPEC-025 TU-04: encerrar e reabrir é da gestão; arquivar, só da
	// administração; a professora não muda a situação, nem da turma dela.
	setStatus := func(h map[string]string, id, status string) int {
		if h == nil {
			h = adminHeaders()
		}
		return a.doAs(http.MethodPut, "/v1/classes/"+id+"/status", map[string]any{"status": status}, h).Code
	}
	if code := a.do(http.MethodPut, "/v1/classes/"+ended+"/status", map[string]any{"status": "ended"}).Code; code != http.StatusForbidden {
		t.Fatalf("professora encerrando = %d, quer 403", code)
	}
	if code := setStatus(coordHeaders(), ended, "ended"); code != http.StatusOK {
		t.Fatalf("coordenação encerrando = %d", code)
	}
	if code := setStatus(nil, ended, "ended"); code != http.StatusConflict {
		t.Fatalf("encerrar de novo = %d, quer 409", code)
	}
	if code := setStatus(coordHeaders(), ended, "archived"); code != http.StatusForbidden {
		t.Fatalf("coordenação arquivando = %d, quer 403", code)
	}
	got := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+ended, nil, coordHeaders()))
	if p := got["permissions"].(map[string]any); got["status"] != "ended" || p["edit"] != false || p["enroll"] != false || p["status"] != true || p["archive"] != false {
		t.Fatalf("turma encerrada = status %v, permissões %v", got["status"], p)
	}
	// Só leitura em chamada, alunos e dados.
	for what, rec := range map[string]int{
		"chamada": a.do(http.MethodPut, "/v1/classes/"+ended+"/attendance", map[string]any{"date": "2026-05-19", "marks": []map[string]any{{"student_id": endedStu, "present": true}}}).Code,
		"aluno":   a.doAs(http.MethodPost, "/v1/classes/"+ended+"/students", map[string]any{"name": "Novo"}, adminHeaders()).Code,
		"nome":    a.doAs(http.MethodPatch, "/v1/classes/"+ended, map[string]any{"name": "6º A (tarde)"}, adminHeaders()).Code,
	} {
		if rec != http.StatusConflict {
			t.Fatalf("%s em turma encerrada = %d, quer 409", what, rec)
		}
	}
	// Nota continua (correção atrasada).
	if rec := a.do(http.MethodPost, "/v1/corrections/"+subEnded+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 4}}, "feedback": "revista"}); rec.Code != http.StatusOK {
		t.Fatalf("nota em turma encerrada = %d, quer 200", rec.Code)
	}

	// Indicadores: a encerrada sai; pedida pela turma, aparece.
	atRisk := func(path string) map[string]bool {
		out := map[string]bool{}
		for _, x := range decode(t, a.do(http.MethodGet, path, nil))["at_risk_students"].([]any) {
			out[x.(map[string]any)["id"].(string)] = true
		}
		return out
	}
	if got := atRisk("/v1/reports/summary"); got[endedStu] || !got[activeStu] {
		t.Fatalf("alunos em risco da escola = %v (a turma encerrada tem que sair)", got)
	}
	if got := atRisk("/v1/reports/summary?class_id=" + ended); !got[endedStu] {
		t.Fatalf("relatório da turma encerrada (histórico) = %v", got)
	}

	// Arquivada some da lista padrão.
	if code := setStatus(nil, ended, "archived"); code != http.StatusOK {
		t.Fatalf("arquivar = %d", code)
	}
	ids := func(path string) map[string]bool {
		out := map[string]bool{}
		for _, x := range decode(t, a.do(http.MethodGet, path, nil))["items"].([]any) {
			out[x.(map[string]any)["id"].(string)] = true
		}
		return out
	}
	if got := ids("/v1/classes"); got[ended] || !got[active] {
		t.Fatalf("lista padrão = %v", got)
	}
	if got := ids("/v1/classes?archived=1"); !got[ended] {
		t.Fatalf("lista com arquivadas = %v", got)
	}
	// Reabrir volta a aceitar chamada.
	if code := setStatus(nil, ended, "active"); code != http.StatusOK {
		t.Fatalf("reabrir = %d", code)
	}
	if rec := a.do(http.MethodPut, "/v1/classes/"+ended+"/attendance", map[string]any{"date": "2026-05-19", "marks": []map[string]any{{"student_id": endedStu, "present": true}}}); rec.Code != http.StatusOK {
		t.Fatalf("chamada depois de reabrir = %d", rec.Code)
	}
	if code := setStatus(nil, ended, "fechadissima"); code != http.StatusUnprocessableEntity {
		t.Fatalf("situação inválida = %d", code)
	}
	// Histórico de alterações (F0-06).
	items := decode(t, a.doAs(http.MethodGet, "/v1/school-history?group=turma", nil, adminHeaders()))["items"].([]any)
	// O grupo "turma" também traz as matrículas (SPEC-025); aqui contam as situações.
	n := 0
	for _, it := range items {
		if it.(map[string]any)["action"] == "turma.situacao" {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("histórico da situação = %d entradas, quer 3 (encerrar, arquivar, reabrir)", n)
	}
}
