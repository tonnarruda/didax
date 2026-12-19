package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func TestSecurityHeadersOnPublicRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.doAs(http.MethodGet, "/v1/healthz", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d", rec.Code)
	}
	h := rec.Header()
	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	}
	for k, v := range want {
		if got := h.Get(k); got != v {
			t.Errorf("%s = %q, quer %q", k, got, v)
		}
	}
	if csp := h.Get("Content-Security-Policy"); csp == "" {
		t.Error("CSP ausente")
	} else if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Errorf("CSP pouco restritiva: %q", csp)
	}
	if h.Get("Strict-Transport-Security") != "" {
		t.Error("HSTS não deve ir em ambiente local")
	}
}

func TestHSTSOnlyWhenEnabled(t *testing.T) {
	a := newAPI(t)
	a.srv.ConfigureSecurity(true, true)
	rec := a.doAs(http.MethodGet, "/v1/healthz", nil, nil)
	if got := rec.Header().Get("Strict-Transport-Security"); got != "max-age=31536000; includeSubDomains" {
		t.Errorf("HSTS = %q", got)
	}
}

func TestDocsDisabledReturns404(t *testing.T) {
	a := newAPI(t)
	a.srv.ConfigureSecurity(false, false)
	a.handler = a.srv.Handler()

	for _, path := range []string{"/docs", "/docs/", "/v1/openapi.yaml"} {
		rec := a.doAs(http.MethodGet, path, nil, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, quer 404", path, rec.Code)
		}
	}
}

func TestAIRateLimitBySubAndTenant(t *testing.T) {
	a := newAPI(t)
	a.srv.SetAIRateLimit(1, time.Minute)

	body := map[string]any{
		"subject": "Matemática", "grade": "9º ano", "theme": "Frações",
	}
	first := a.do(http.MethodPost, "/v1/lesson-plans/generate", body)
	if first.Code != http.StatusCreated {
		t.Fatalf("1ª generate = %d, corpo: %s", first.Code, first.Body)
	}
	second := a.do(http.MethodPost, "/v1/lesson-plans/generate", body)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("2ª generate = %d, quer 429, corpo: %s", second.Code, second.Body)
	}
	if errorCode(t, second) != "rate_limited" {
		t.Errorf("code = %s, quer rate_limited", errorCode(t, second))
	}

	other := a.doAs(http.MethodPost, "/v1/lesson-plans/generate", body, map[string]string{
		httpapi.HeaderUser:    "usr_coord",
		httpapi.HeaderName:    "Coord. Célia",
		httpapi.HeaderRole:    "coordenador",
		httpapi.HeaderTenant:  "sch_a",
		httpapi.HeaderClasses: "",
	})
	if other.Code == http.StatusTooManyRequests {
		t.Fatal("outro sub não deveria herdar a cota")
	}
}

func TestAIQuotaBySchool(t *testing.T) {
	a := newAPI(t)
	a.srv.SetAIRateLimit(100, time.Minute)
	a.srv.SetAISchoolQuota(1, time.Minute)

	body := map[string]any{
		"subject": "Matemática", "grade": "9º ano", "theme": "Frações",
	}
	first := a.do(http.MethodPost, "/v1/lesson-plans/generate", body)
	if first.Code != http.StatusCreated {
		t.Fatalf("1ª generate = %d, corpo: %s", first.Code, first.Body)
	}
	other := a.doAs(http.MethodPost, "/v1/lesson-plans/generate", body, map[string]string{
		httpapi.HeaderUser:    "usr_bruno",
		httpapi.HeaderName:    "Prof. Bruno",
		httpapi.HeaderRole:    "professor",
		httpapi.HeaderTenant:  "sch_a",
		httpapi.HeaderClasses: "",
	})
	if other.Code != http.StatusTooManyRequests {
		t.Fatalf("2ª generate noutro sub = %d, quer 429, corpo: %s", other.Code, other.Body)
	}
	if errorCode(t, other) != "rate_limited" {
		t.Errorf("code = %s, quer rate_limited", errorCode(t, other))
	}

	otherSchool := a.doAs(http.MethodPost, "/v1/lesson-plans/generate", body, map[string]string{
		httpapi.HeaderUser:   "usr_ana",
		httpapi.HeaderName:   "Ana",
		httpapi.HeaderRole:   "professor",
		httpapi.HeaderTenant: "sch_b",
	})
	if otherSchool.Code == http.StatusTooManyRequests {
		t.Fatal("outra escola não deveria herdar a cota")
	}
}

func TestStudentCannotDrainSchoolAIQuota(t *testing.T) {
	// A5: a cota da escola era debitada antes de checar o papel. Chamadas de
	// aluno (todas 403) esgotavam a cota e bloqueavam os professores.
	a := newAPI(t)
	a.srv.SetAIRateLimit(1000, time.Minute)
	a.srv.SetAISchoolQuota(3, time.Minute)
	student := map[string]string{
		httpapi.HeaderUser: "stu_bia", httpapi.HeaderName: "Bia", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "",
	}
	body := map[string]any{"subject": "Matemática", "grade": "9º ano", "theme": "Frações"}

	for i := 0; i < 10; i++ {
		rec := a.doAs(http.MethodPost, "/v1/lesson-plans/generate", body, student)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("aluno gerando plano = %d, quer 403", rec.Code)
		}
	}
	// Aluno não usa o Tuco (SPEC-018 CR-16): 403 sem consumir a cota.
	for i := 0; i < 5; i++ {
		if rec := a.doAs(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"text": "oi"}, student); rec.Code != http.StatusForbidden {
			t.Fatalf("aluno no chat = %d, quer 403", rec.Code)
		}
	}
	if rec := a.doAs(http.MethodGet, "/v1/ai/threads/current/messages", nil, student); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno lendo o chat = %d, quer 403", rec.Code)
	}

	for i := 0; i < 3; i++ {
		if rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", body); rec.Code != http.StatusCreated {
			t.Fatalf("professora, geração %d = %d; a cota foi consumida por aluno. corpo: %s", i+1, rec.Code, rec.Body)
		}
	}
}

// Handoff de slides gera com IA e consome a cota; handoff de folha não chama
// a IA e não consome.
func TestHandoffDeSlidesConsomeCotaDeIA(t *testing.T) {
	a := newAPI(t)
	a.srv.SetAIRateLimit(1, time.Minute)

	worksheet := map[string]any{"source_plan_id": "p_1", "title": "Água", "type": "worksheet", "body": "texto", "idempotency_key": "k_ws"}
	if rec := a.do(http.MethodPost, "/v1/materials/from-handoff", worksheet); rec.Code != http.StatusCreated {
		t.Fatalf("handoff de folha = %d, corpo: %s", rec.Code, rec.Body)
	}
	slides := map[string]any{"source_plan_id": "p_1", "title": "Água", "type": "slides", "outline": []string{"Ciclo"}, "idempotency_key": "k_s1"}
	first := a.do(http.MethodPost, "/v1/materials/from-handoff", slides)
	if first.Code != http.StatusCreated {
		t.Fatalf("1º handoff de slides = %d, corpo: %s", first.Code, first.Body)
	}
	var created struct {
		Slides []struct {
			Layout string `json:"layout"`
		} `json:"slides"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &created); err != nil || len(created.Slides) == 0 || created.Slides[0].Layout != "cover" {
		t.Fatalf("handoff de slides sem slides gerados: %v, %s", err, first.Body)
	}
	slides["idempotency_key"] = "k_s2"
	if second := a.do(http.MethodPost, "/v1/materials/from-handoff", slides); second.Code != http.StatusTooManyRequests {
		t.Fatalf("2º handoff de slides = %d, quer 429", second.Code)
	}
}

// Aluno abre pela API o material publicado da turma, sem notas nem gabarito,
// e não consegue alterá-lo.
func TestAlunoAbreMaterialPublicadoHTTP(t *testing.T) {
	a := newAPI(t)
	cls := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "5º A", "subject": "Matemática", "grade": "5º ano"}))
	classID := cls["id"].(string)
	rec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria Silva"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("aluno = %d — %s", rec.Code, rec.Body)
	}
	studentID := decode(t, rec)["students"].([]any)[0].(map[string]any)["id"].(string)

	rec = a.do(http.MethodPost, "/v1/materials", map[string]any{
		"title": "Frações", "type": "slides", "class_ids": []string{classID},
		"slides": []map[string]any{{"layout": "quiz", "title": "Quanto?", "bullets": []string{"1", "2"}, "answer": 2, "notes": "segredo do professor"}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("material = %d — %s", rec.Code, rec.Body)
	}
	matID := decode(t, rec)["id"].(string)
	student := map[string]string{
		httpapi.HeaderUser: studentID, httpapi.HeaderName: "Maria Silva",
		httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}
	if rec := a.doAs(http.MethodGet, "/v1/materials/"+matID, nil, student); rec.Code != http.StatusNotFound {
		t.Fatalf("rascunho para o aluno = %d; quer 404", rec.Code)
	}
	if rec := a.do(http.MethodPost, "/v1/materials/"+matID+"/publish", nil); rec.Code != http.StatusOK {
		t.Fatalf("publish = %d — %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodGet, "/v1/materials/"+matID, nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("aluno abre = %d — %s", rec.Code, rec.Body)
	}
	if body := rec.Body.String(); strings.Contains(body, "segredo do professor") || strings.Contains(body, `"answer":2`) {
		t.Fatalf("aluno recebeu nota ou gabarito: %s", body)
	}
	if rec := a.doAs(http.MethodPatch, "/v1/materials/"+matID, map[string]any{"title": "x"}, student); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno editou: %d", rec.Code)
	}
}
