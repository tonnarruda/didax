package httpapi_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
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

// SPEC-020 QZ-06 pela API: gera e grava; com ?stream=1 o progresso chega por
// pergunta e o resultado é o quiz.
func TestQuizGenerateHTTP(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/quizzes/generate", map[string]any{"theme": "Frações", "grade": "5º ano", "count": 5})
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar: %d %s", rec.Code, rec.Body.String())
	}
	body := decode(t, rec)
	if body["ready"] != true || body["question_count"].(float64) != 5 {
		t.Fatalf("quiz gerado: %v", body)
	}
	rec = a.do(http.MethodPost, "/v1/quizzes/generate?stream=1", map[string]any{"theme": "Frações", "grade": "5º ano", "count": 5})
	out := rec.Body.String()
	if !strings.Contains(out, "event: progress") || !strings.Contains(out, `"done":5,"retry":false,"total":5`) || !strings.Contains(out, "event: result") {
		t.Fatalf("stream: %s", out)
	}
	if rec := a.do(http.MethodPost, "/v1/quizzes/generate", map[string]any{"grade": "5º ano"}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem tema: %d", rec.Code)
	}
}

// QZ-06: briefing em multipart com PDF de apoio; arquivo que não é PDF de
// verdade é recusado.
func TestQuizGenerateMultipartHTTP(t *testing.T) {
	a := newAPI(t)
	send := func(file []byte) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("payload", `{"theme":"Planetas","grade":"6º ano","count":5}`)
		fw, _ := mw.CreateFormFile("reference_file", "apostila.pdf")
		_, _ = fw.Write(file)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/v1/quizzes/generate", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		for k, v := range map[string]string{
			httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana",
			httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
		} {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		return rec
	}
	if rec := send([]byte("%PDF-1.4\n% apostila de teste\n")); rec.Code != http.StatusCreated {
		t.Fatalf("com PDF: %d %s", rec.Code, rec.Body.String())
	}
	if rec := send([]byte("isto não é um PDF")); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("arquivo falso: %d %s", rec.Code, rec.Body.String())
	}
}

// QZ-07 pela API: a proposta volta com base_version e não é gravada.
func TestQuizAIEditHTTP(t *testing.T) {
	a := newAPI(t)
	id := readyQuizID(t, a)
	rec := a.do(http.MethodPost, "/v1/quizzes/"+id+"/ai-edit", map[string]any{"instruction": "Deixe mais difícil"})
	if rec.Code != http.StatusOK {
		t.Fatalf("ai-edit: %d %s", rec.Code, rec.Body.String())
	}
	body := decode(t, rec)
	proposal := body["proposal"].(map[string]any)
	if body["base_version"].(float64) != 1 || len(proposal["questions"].([]any)) != 3 {
		t.Fatalf("proposta: %v", body)
	}
	saved := decode(t, a.do(http.MethodGet, "/v1/quizzes/"+id, nil))
	if len(saved["questions"].([]any)) != 2 {
		t.Fatal("a proposta foi gravada sem confirmação")
	}
}

// QZ-09: o quiz baixa direto em PDF, como a prova; o nome vem em ASCII.
func TestQuizExportPDFHTTP(t *testing.T) {
	a := newAPI(t)
	id := decode(t, a.do(http.MethodPost, "/v1/quizzes", map[string]any{
		"title": "Frações 6º",
		"questions": []map[string]any{
			{"type": "quiz", "prompt": "1/2 + 1/2?", "choices": []string{"1", "2"}, "correct": 0, "time_limit": 20},
			{"type": "poll", "prompt": "Gostou?", "choices": []string{"Sim", "Não"}, "time_limit": 10},
		},
	}))["id"].(string)
	rec := a.do(http.MethodGet, "/v1/quizzes/"+id+"/export.pdf", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="fracoes-6.pdf"` {
		t.Fatalf("Content-Disposition = %q", got)
	}
	if rec := a.doAs(http.MethodGet, "/v1/quizzes/"+id+"/export.pdf", nil, asBia); rec.Code != http.StatusNotFound {
		t.Fatalf("Bia baixando: %d", rec.Code)
	}
}
