package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func TestFechamentoTravasEBoletimDoAluno(t *testing.T) {
	a := newAPI(t) // 2026-05-20: 2º bimestre no padrão
	cls := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "6º A", "grade": "6º ano", "subject": "Geografia"}))
	classID := cls["id"].(string)
	for _, n := range []string{"Ana", "Bia"} {
		a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": n})
	}
	sts := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)
	ana, bia := sts[0].(map[string]any)["id"].(string), sts[1].(map[string]any)["id"].(string)

	asm := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova", "subject": "Geografia", "grade": "6º ano",
		"kind": "prova", "class_ids": []string{classID}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}))
	asmID := asm["id"].(string)
	a.do(http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)
	submit := func(stu string) string {
		return decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asmID, "class_id": classID, "student_id": stu, "student_name": stu}))["id"].(string)
	}
	subAna, subBia := submit(ana), submit(bia)
	a.do(http.MethodPost, "/v1/corrections/"+subAna+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 8}}, "feedback": "ok"})
	a.do(http.MethodPut, "/v1/classes/"+classID+"/attendance", map[string]any{"date": "2026-05-12",
		"marks": []map[string]any{{"student_id": ana, "present": true}, {"student_id": bia, "present": true}}})

	close := func(h map[string]string) int {
		if h == nil {
			return a.do(http.MethodPost, "/v1/classes/"+classID+"/gradebook/close", map[string]any{"period_id": "2026-2"}).Code
		}
		return a.doAs(http.MethodPost, "/v1/classes/"+classID+"/gradebook/close", map[string]any{"period_id": "2026-2"}, h).Code
	}
	if code := close(nil); code != http.StatusConflict {
		t.Fatalf("fechar com correção pendente = %d, quer 409", code)
	}
	a.do(http.MethodPost, "/v1/corrections/"+subBia+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 5}}, "feedback": "ok"})
	if code := close(coordHeaders()); code != http.StatusForbidden {
		t.Fatalf("coordenação fechando = %d, quer 403", code)
	}
	if code := close(nil); code != http.StatusOK {
		t.Fatalf("professor fechando = %d", code)
	}
	if code := close(nil); code != http.StatusConflict {
		t.Fatalf("fechar duas vezes = %d", code)
	}
	gb := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID+"/gradebook?period_id=2026-2", nil))
	if gb["closure"].(map[string]any)["status"] != "closed" {
		t.Fatalf("closure = %v", gb["closure"])
	}

	// Travas.
	if rec := a.do(http.MethodPost, "/v1/corrections/"+subAna+"/grade", map[string]any{"score": 10, "feedback": "x"}); rec.Code != http.StatusConflict {
		t.Fatalf("corrigir em período fechado = %d, %s", rec.Code, rec.Body)
	}
	if rec := a.do(http.MethodPatch, "/v1/assessments/"+asmID, map[string]any{"kind": "simulado"}); rec.Code != http.StatusConflict {
		t.Fatalf("mudar tipo em período fechado = %d", rec.Code)
	}
	if rec := a.do(http.MethodPatch, "/v1/assessments/"+asmID, map[string]any{"title": "Prova 1", "kind": "prova", "class_ids": []string{classID}}); rec.Code != http.StatusOK {
		t.Fatalf("mudar só o título = %d, %s (o resto veio igual)", rec.Code, rec.Body)
	}
	if rec := a.do(http.MethodPut, "/v1/classes/"+classID+"/attendance", map[string]any{"date": "2026-05-13", "marks": []map[string]any{{"student_id": ana, "present": true}}}); rec.Code != http.StatusConflict {
		t.Fatalf("chamada em período fechado = %d", rec.Code)
	}
	if rec := a.do(http.MethodPut, "/v1/classes/"+classID+"/attendance", map[string]any{"date": "2026-08-10", "marks": []map[string]any{{"student_id": ana, "present": true}}}); rec.Code != http.StatusOK {
		t.Fatalf("chamada no 3º bimestre (aberto) = %d", rec.Code)
	}

	// Boletim do aluno: só o que está fechado.
	alunaAna := map[string]string{httpapi.HeaderUser: ana, httpapi.HeaderName: "Ana", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	card := decode(t, a.doAs(http.MethodGet, "/v1/aluno/boletim", nil, alunaAna))
	subj := card["subjects"].([]any)
	if len(subj) != 1 {
		t.Fatalf("disciplinas = %v", subj)
	}
	cells := subj[0].(map[string]any)["cells"].([]any)
	c1, c2 := cells[0].(map[string]any), cells[1].(map[string]any)
	if c1["status"] != "open" || c1["average"] != nil {
		t.Fatalf("1º bimestre aberto não pode mostrar nota: %v", c1)
	}
	if c2["status"] != "closed" || c2["average"] != float64(8) || c2["attendance"] != float64(100) || len(c2["items"].([]any)) != 1 {
		t.Fatalf("2º bimestre fechado = %v", c2)
	}
	if subj[0].(map[string]any)["annual"].(map[string]any)["complete"] != false {
		t.Fatal("ano incompleto não pode ter resultado")
	}
	if rec := a.do(http.MethodGet, "/v1/aluno/boletim", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professor no boletim do aluno = %d", rec.Code)
	}

	// Reabertura: só coordenação, com motivo; depois corrige e fecha de novo.
	reopen := func(h map[string]string, reason string) int {
		return a.doAs(http.MethodPost, "/v1/classes/"+classID+"/gradebook/reopen", map[string]any{"period_id": "2026-2", "reason": reason}, h).Code
	}
	prof := map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	if code := reopen(prof, "Nota lançada errada"); code != http.StatusForbidden {
		t.Fatalf("professor reabrindo = %d", code)
	}
	if code := reopen(coordHeaders(), "erro"); code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("motivo curto = %d", code)
	}
	if code := reopen(coordHeaders(), "Nota da Ana lançada errada"); code != http.StatusOK {
		t.Fatalf("coordenação reabrindo = %d", code)
	}
	if rec := a.do(http.MethodPost, "/v1/corrections/"+subAna+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 9}}, "feedback": "revisto"}); rec.Code != http.StatusOK {
		t.Fatalf("corrigir depois de reabrir = %d", rec.Code)
	}
	// Reaberto: o aluno volta a ver "em andamento".
	card = decode(t, a.doAs(http.MethodGet, "/v1/aluno/boletim", nil, alunaAna))
	if c := card["subjects"].([]any)[0].(map[string]any)["cells"].([]any)[1].(map[string]any); c["status"] != "open" {
		t.Fatalf("reaberto, o aluno não pode ver a nota antiga: %v", c)
	}
	if code := close(nil); code != http.StatusOK {
		t.Fatalf("fechar de novo = %d", code)
	}
	card = decode(t, a.doAs(http.MethodGet, "/v1/aluno/boletim", nil, alunaAna))
	if c := card["subjects"].([]any)[0].(map[string]any)["cells"].([]any)[1].(map[string]any); c["average"] != float64(9) {
		t.Fatalf("nova foto = %v, quer 9", c["average"])
	}
	gb = decode(t, a.do(http.MethodGet, "/v1/classes/"+classID+"/gradebook?period_id=2026-2", nil))
	if v := gb["closure"].(map[string]any); v["version"] != float64(2) || len(v["reopens"].([]any)) != 1 {
		t.Fatalf("histórico = %v", v)
	}
}
