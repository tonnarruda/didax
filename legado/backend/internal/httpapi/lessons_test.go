package httpapi_test

import (
	"net/http"
	"testing"
)

// P1.0–P1.2 pela API: grade da turma, aula agendada no plano, sequência da
// unidade do anual e plano completo do rascunho.
func TestLessonsAndSequenceHTTP(t *testing.T) {
	a := newAPI(t)

	cls := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "História"}))
	classID := cls["id"].(string)
	// A grade da turma é da gestão (SPEC-025).
	rec := a.doAs(http.MethodPatch, "/v1/classes/"+classID, map[string]any{"weekdays": []int{3, 1}, "start_time": "09:00"}, adminHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH turma: %d %s", rec.Code, rec.Body)
	}
	got := decode(t, rec)
	if days := got["weekdays"].([]any); len(days) != 2 || days[0].(float64) != 1 || got["start_time"] != "09:00" {
		t.Fatalf("grade = %v %v", got["weekdays"], got["start_time"])
	}

	plan := a.createPlan()
	planID := plan["id"].(string)
	rec = a.do(http.MethodPost, "/v1/lesson-plans/"+planID+"/lessons", map[string]any{"class_id": classID, "date": "2026-06-01"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("agendar: %d %s", rec.Code, rec.Body)
	}
	ev := decode(t, rec)
	if ev["starts_at"] != "2026-06-01T12:00:00Z" || ev["ref_type"] != "lesson_plan" || ev["ref_id"] != planID {
		t.Fatalf("aula = %v", ev)
	}
	list := decode(t, a.do(http.MethodGet, "/v1/lesson-plans/"+planID+"/lessons", nil))
	if items := list["items"].([]any); len(items) != 1 {
		t.Fatalf("aulas = %v", items)
	}
	if rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+planID+"/lessons/"+ev["id"].(string), nil); rec.Code != http.StatusNoContent {
		t.Fatalf("remover: %d %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "História", "grade": "7º ano", "kind": "anual", "period_kind": "bimestre", "lessons_per_week": 2,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("anual: %d %s", rec.Code, rec.Body)
	}
	annualID := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodPost, "/v1/lesson-plans/"+annualID+"/sequence", map[string]any{
		"period_index": 0, "unit_index": 0, "class_id": classID, "dates": []string{"2026-06-03", "2026-06-01"},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("sequência: %d %s", rec.Code, rec.Body)
	}
	seq := decode(t, rec)
	plans, lessons := seq["plans"].([]any), seq["lessons"].([]any)
	if len(plans) != 2 || len(lessons) != 2 {
		t.Fatalf("sequência criou %d planos e %d aulas", len(plans), len(lessons))
	}
	first := plans[0].(map[string]any)
	if q := first["sequence"].(map[string]any); q["position"].(float64) != 1 || q["total"].(float64) != 2 || q["annual_plan_id"] != annualID {
		t.Fatalf("sequence = %v", q)
	}

	rec = a.do(http.MethodPost, "/v1/lesson-plans/"+first["id"].(string)+"/complete", map[string]any{"expected_version": first["version"]})
	if rec.Code != http.StatusOK {
		t.Fatalf("completar: %d %s", rec.Code, rec.Body)
	}
	done := decode(t, rec)
	if stages := done["content"].(map[string]any)["stages"].([]any); len(stages) == 0 {
		t.Fatal("plano completo sem etapas")
	}

	// Aluno não gera aulas: a cota de IA nem é debitada.
	rec = a.doAs(http.MethodPost, "/v1/lesson-plans/"+annualID+"/sequence", map[string]any{"class_id": classID, "dates": []string{"2026-06-10"}},
		map[string]string{"X-Didax-User": "stu_1", "X-Didax-Role": "aluno", "X-Didax-Tenant": "sch_a"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno gerando sequência: %d", rec.Code)
	}
}
