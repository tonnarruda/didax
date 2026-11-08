package httpapi_test

import (
	"net/http"
	"testing"
)

func TestReturnPlanRequiresCommentHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	coord := map[string]string{
		"X-Didax-User":   "usr_coord",
		"X-Didax-Name":   "Coord. Célia",
		"X-Didax-Role":   "coordenador",
		"X-Didax-Tenant": "sch_a",
	}
	rec := a.doAs(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/return", map[string]any{}, coord)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("return vazio = %d — %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/return", map[string]any{"comment": "inclua a BNCC"}, coord)
	if rec.Code != http.StatusOK {
		t.Fatalf("return = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["status"] != "draft" || body["review_comment"] != "inclua a BNCC" {
		t.Fatalf("body = %v", body)
	}
}

func TestApproveWithCommentHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	coord := map[string]string{
		"X-Didax-User":   "usr_coord",
		"X-Didax-Name":   "Coord. Célia",
		"X-Didax-Role":   "coordenador",
		"X-Didax-Tenant": "sch_a",
	}
	if rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/submit", nil); rec.Code != http.StatusOK {
		t.Fatalf("submit = %d — %s", rec.Code, rec.Body)
	}
	rec := a.doAs(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/approve", map[string]any{"comment": "ok"}, coord)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["status"] != "published" || body["review_comment"] != "ok" {
		t.Fatalf("body = %v", body)
	}
}

func TestHandoffPersistHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/ai/generate_assessment", nil)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("handoff = %d — %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodGet, "/v1/handoffs/avaliacoes", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get handoff = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	seed, _ := body["seed"].(map[string]any)
	if seed["source_plan_id"] != p["id"] {
		t.Fatalf("seed = %v", body)
	}
}

func TestBNCCCoverageRoute(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/reports/bncc-coverage?year=2026&bimester=2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("coverage = %d — %s", rec.Code, rec.Body)
	}
}

func TestMarkNotificationReadHTTP(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Reunião", "kind": "reuniao",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("create event = %d — %s", rec.Code, rec.Body)
	}
	eventID := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodPatch, "/v1/notifications/event-"+eventID+"/read", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("mark read = %d — %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodGet, "/v1/notifications", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d — %s", rec.Code, rec.Body)
	}
}

func TestHandoffSlidesPersistHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/ai/generate_slides", nil)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("generate_slides = %d — %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodGet, "/v1/handoffs/slides", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get handoff slides = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["module"] != "slides" {
		t.Fatalf("module = %v", body["module"])
	}
	seed, _ := body["seed"].(map[string]any)
	if seed["source_plan_id"] != p["id"] {
		t.Fatalf("seed = %v", body)
	}
}

func TestCoordinatorPendingApprovalsHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	coord := map[string]string{
		"X-Didax-User":   "usr_coord",
		"X-Didax-Name":   "Coord. Célia",
		"X-Didax-Role":   "coordenador",
		"X-Didax-Tenant": "sch_a",
	}
	// BACKLOG P0-4: antes de enviar, o rascunho não aparece para a coordenação.
	if pending, _ := decode(t, a.doAs(http.MethodGet, "/v1/coordenador/home", nil, coord))["pending_approvals"].([]any); len(pending) != 0 {
		t.Fatalf("rascunho não enviado na fila: %v", pending)
	}
	sub := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/submit", nil)
	if sub.Code != http.StatusOK || decode(t, sub)["submitted_at"] == nil {
		t.Fatalf("enviar = %d — %s", sub.Code, sub.Body)
	}
	if again := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/submit", nil); again.Code != http.StatusConflict {
		t.Fatalf("reenviar sem devolutiva = %d", again.Code)
	}
	if byCoord := a.doAs(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/submit", nil, coord); byCoord.Code == http.StatusOK {
		t.Fatal("coordenação não envia plano do professor")
	}
	rec := a.doAs(http.MethodGet, "/v1/coordenador/home", nil, coord)
	if rec.Code != http.StatusOK {
		t.Fatalf("coord home = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	pending, _ := body["pending_approvals"].([]any)
	if len(pending) != 1 {
		t.Fatalf("pending_approvals = %v, quer 1 rascunho", body["pending_approvals"])
	}
	item, _ := pending[0].(map[string]any)
	for _, key := range []string{"id", "title", "subject", "grade", "owner_id", "updated_at"} {
		if _, ok := item[key]; !ok {
			t.Fatalf("pending[0] sem %s: %v", key, item)
		}
	}
	if item["id"] != p["id"] {
		t.Fatalf("pending[0] = %v", item)
	}
}

func TestStudentHomeTodayShapeAfterApproveHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	coord := map[string]string{
		"X-Didax-User":   "usr_coord",
		"X-Didax-Name":   "Coord. Célia",
		"X-Didax-Role":   "coordenador",
		"X-Didax-Tenant": "sch_a",
	}
	student := map[string]string{
		"X-Didax-User":   "stu_e582edf5eced3b15",
		"X-Didax-Name":   "Ana Beatriz",
		"X-Didax-Role":   "aluno",
		"X-Didax-Tenant": "sch_a",
	}
	if rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/submit", nil); rec.Code != http.StatusOK {
		t.Fatalf("submit = %d — %s", rec.Code, rec.Body)
	}
	rec := a.doAs(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/approve", map[string]any{"comment": "ok"}, coord)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve = %d — %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/aluno/home", nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("aluno home = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	today, _ := body["today"].(map[string]any)
	for _, key := range []string{"plans", "materials", "homework", "assessments", "events"} {
		if _, ok := today[key]; !ok {
			t.Fatalf("today sem %s: %v", key, today)
		}
	}
}

func TestBNCCCoverageShapeHTTP(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/reports/bncc-coverage?year=2026&bimester=2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("coverage = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	for _, key := range []string{"covered", "covered_count", "plan_count"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("coverage sem %s: %v", key, body)
		}
	}
}

func TestHandoffSeedShapeHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/ai/generate_assessment", nil)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("handoff = %d — %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodGet, "/v1/handoffs/avaliacoes", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get handoff = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	seed, _ := body["seed"].(map[string]any)
	for _, key := range []string{"source_plan_id", "title", "subject", "grade", "duration_minutes", "objectives", "outline", "syllabus"} {
		if _, ok := seed[key]; !ok {
			t.Fatalf("seed sem %s: %v", key, seed)
		}
	}
}
