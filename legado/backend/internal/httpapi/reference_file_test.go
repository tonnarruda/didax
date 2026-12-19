package httpapi_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func multipartRef(t *testing.T, a *api, payload map[string]any, fileName, contentType string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	raw, _ := json.Marshal(payload)
	_ = mw.WriteField("payload", string(raw))
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="reference_file"; filename="`+fileName+`"`)
	h.Set("Content-Type", contentType)
	part, _ := mw.CreatePart(h)
	_, _ = part.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/v1/lesson-plans/generate", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set(httpapi.HeaderUser, "usr_ana")
	req.Header.Set(httpapi.HeaderRole, "professor")
	req.Header.Set(httpapi.HeaderTenant, "sch_a")
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

// P2.3: material de referência (PDF ou imagem) no plano de aula.
func TestGenerateWithReferenceFile(t *testing.T) {
	a := newAPI(t)
	base := map[string]any{"subject": "Matemática", "grade": "5º ano", "theme": "Frações"}
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

	if rec := multipartRef(t, a, base, "lista.png", "image/png", png); rec.Code != http.StatusCreated {
		t.Fatalf("PNG: %d %s", rec.Code, rec.Body)
	}
	if rec := multipartRef(t, a, base, "lista.pdf", "application/pdf", []byte("%PDF-1.4\n%%EOF")); rec.Code != http.StatusCreated {
		t.Fatalf("PDF: %d %s", rec.Code, rec.Body)
	}

	// Falsificação: texto com extensão de imagem é recusado pelos bytes.
	rec := multipartRef(t, a, base, "lista.png", "image/png", []byte("só texto"))
	if rec.Code != http.StatusUnprocessableEntity || !bytes.Contains(rec.Body.Bytes(), []byte("unsupported_type")) {
		t.Fatalf("texto disfarçado: %d %s", rec.Code, rec.Body)
	}
	// Plano anual usa o PDF do livro, não material de referência.
	annual := map[string]any{"subject": "Matemática", "grade": "5º ano", "kind": "anual", "period_kind": "bimestre", "lessons_per_week": 2}
	rec = multipartRef(t, a, annual, "lista.png", "image/png", png)
	if rec.Code != http.StatusUnprocessableEntity || !bytes.Contains(rec.Body.Bytes(), []byte("only_for_lesson")) {
		t.Fatalf("anual com referência: %d %s", rec.Code, rec.Body)
	}
}
