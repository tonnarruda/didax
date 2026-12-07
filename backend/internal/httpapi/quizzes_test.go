package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

var asBia = map[string]string{
	httpapi.HeaderUser: "usr_bia", httpapi.HeaderName: "Prof. Bia",
	httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
}

var asStudent = map[string]string{
	httpapi.HeaderUser: "usr_alu", httpapi.HeaderName: "Aluno",
	httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
}

// SPEC-020 QZ-01, QZ-03, QZ-10: ciclo do editor pela API.
func TestQuizEditorFlow(t *testing.T) {
	a := newAPI(t)

	rec := a.do(http.MethodPost, "/v1/quizzes", nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	created := decode(t, rec)
	id := created["id"].(string)
	if created["ready"] != false || len(created["problems"].([]any)) == 0 {
		t.Fatalf("quiz do zero não pode estar pronto: %v", created)
	}

	rec = a.do(http.MethodPatch, "/v1/quizzes/"+id, map[string]any{
		"expected_version": 1, "title": "Sistema Solar",
		"questions": []map[string]any{
			{"type": "quiz", "prompt": "Maior planeta?", "choices": []string{"Terra", "Júpiter", "Marte", "Vênus"}, "correct": 1, "time_limit": 20},
			{"type": "true_false", "prompt": "O Sol é uma estrela?", "correct": 0, "time_limit": 10},
			{"type": "poll", "prompt": "Qual planeta você visitaria?", "choices": []string{"Marte", "Saturno"}, "time_limit": 30},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body.String())
	}
	body := decode(t, rec)
	if body["ready"] != true || body["version"].(float64) != 2 {
		t.Fatalf("depois do patch: %v", body)
	}
	qs := body["questions"].([]any)
	if qs[2].(map[string]any)["correct"] != nil {
		t.Fatalf("enquete devolveu correta: %v", qs[2])
	}
	if tf := qs[1].(map[string]any)["choices"].([]any); tf[0] != "Verdadeiro" {
		t.Fatalf("verdadeiro ou falso: %v", tf)
	}

	// Outra aba com a versão velha: 409.
	rec = a.do(http.MethodPatch, "/v1/quizzes/"+id, map[string]any{"expected_version": 1, "title": "x"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("versão velha: %d %s", rec.Code, rec.Body.String())
	}
	// Sem versão: 422.
	rec = a.do(http.MethodPatch, "/v1/quizzes/"+id, map[string]any{"title": "x"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem versão: %d", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/quizzes/"+id+"/duplicate", nil)
	if rec.Code != http.StatusCreated || decode(t, rec)["title"] != "Cópia de Sistema Solar" {
		t.Fatalf("duplicate: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.do(http.MethodDelete, "/v1/quizzes/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("trash: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.do(http.MethodGet, "/v1/quizzes?trashed=1", nil)
	if items := decode(t, rec)["items"].([]any); len(items) != 1 {
		t.Fatalf("lixeira: %v", items)
	}
	rec = a.do(http.MethodPost, "/v1/quizzes/"+id+"/restore", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("restore: %d", rec.Code)
	}
	rec = a.do(http.MethodGet, "/v1/quizzes?q=solar", nil)
	if items := decode(t, rec)["items"].([]any); len(items) != 2 {
		t.Fatalf("busca: %v", items)
	}
}

// QZ-01: outro professor e aluno não chegam ao quiz (o documento tem gabarito).
func TestQuizAccessHTTP(t *testing.T) {
	a := newAPI(t)
	id := decode(t, a.do(http.MethodPost, "/v1/quizzes", map[string]any{"title": "Da Ana"}))["id"].(string)
	if rec := a.doAs(http.MethodGet, "/v1/quizzes/"+id, nil, asBia); rec.Code != http.StatusNotFound {
		t.Fatalf("Bia: %d", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/quizzes/"+id, nil, asStudent); rec.Code != http.StatusNotFound {
		t.Fatalf("aluno: %d", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/quizzes", nil, asStudent); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno lista: %d", rec.Code)
	}
}

// QZ-04: imagem crua, conferida pelos bytes, lida só pelo dono.
func TestQuizImageHTTP(t *testing.T) {
	a := newAPI(t)
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)
	req := httptest.NewRequest(http.MethodPost, "/v1/quiz-images", bytes.NewReader(png))
	for k, v := range map[string]string{
		httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana",
		httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
	} {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", "image/png")
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	imgID := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodGet, "/v1/quiz-images/"+imgID, nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), png) {
		t.Fatalf("get: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := a.doAs(http.MethodGet, "/v1/quiz-images/"+imgID, nil, asBia); rec.Code != http.StatusNotFound {
		t.Fatalf("Bia lendo: %d", rec.Code)
	}
}
