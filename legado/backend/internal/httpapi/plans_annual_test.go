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

// multipartGenerate monta o envio com PDF: JSON na parte "payload" e o arquivo
// na parte "book_file" (FR-45).
func multipartGenerate(t *testing.T, a *api, payload map[string]any, fileName, contentType string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	raw, _ := json.Marshal(payload)
	_ = mw.WriteField("payload", string(raw))
	if data != nil {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="book_file"; filename="`+fileName+`"`)
		h.Set("Content-Type", contentType)
		part, _ := mw.CreatePart(h)
		_, _ = part.Write(data)
	}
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

// FR-38..FR-41, FR-46: gerar, ler, editar e filtrar plano anual.
func TestAnnualPlanLifecycle(t *testing.T) {
	a := newAPI(t)
	lesson := a.createPlan()

	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "5º ano", "kind": "anual", "period_kind": "trimestre", "lessons_per_week": 4,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar anual = %d %s", rec.Code, rec.Body)
	}
	plan := decode(t, rec)
	content := plan["content"].(map[string]any)
	annual, ok := content["annual"].(map[string]any)
	if plan["kind"] != "anual" || !ok || annual["period_kind"] != "trimestre" || annual["lessons_per_week"] != float64(4) {
		t.Fatalf("plano anual = kind %v annual %v", plan["kind"], content["annual"])
	}
	periods := annual["periods"].([]any)
	if len(periods) != 3 || periods[0].(map[string]any)["name"] != "1º trimestre" {
		t.Fatalf("períodos = %v", periods)
	}
	if w := plan["wizard_input"].(map[string]any); w["kind"] != "anual" || w["base"] != "zero" {
		t.Fatalf("wizard = %v", w)
	}

	// Editar: o PATCH troca a divisão inteira e gera versão.
	periods[0].(map[string]any)["units"] = []any{map[string]any{
		"title": "Números naturais", "contents": []any{"Leitura"}, "skills": []any{}, "lessons": 20, "methodology": "",
	}}
	rec = a.do(http.MethodPatch, "/v1/lesson-plans/"+plan["id"].(string), map[string]any{
		"expected_version": plan["version"], "content": map[string]any{"annual": annual},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("patch anual = %d %s", rec.Code, rec.Body)
	}
	got := decode(t, rec)
	unit := got["content"].(map[string]any)["annual"].(map[string]any)["periods"].([]any)[0].(map[string]any)["units"].([]any)[0].(map[string]any)
	if unit["title"] != "Números naturais" || got["version"] != float64(2) {
		t.Fatalf("depois do patch: unidade %v versão %v", unit, got["version"])
	}

	// Plano de aula não aceita divisão anual.
	rec = a.do(http.MethodPatch, "/v1/lesson-plans/"+lesson["id"].(string), map[string]any{
		"expected_version": lesson["version"], "content": map[string]any{"annual": annual},
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("aula com divisão anual = %d", rec.Code)
	}

	// Filtro por tipo.
	for kind, want := range map[string]string{"anual": plan["id"].(string), "aula": lesson["id"].(string)} {
		items, _ := decode(t, a.do(http.MethodGet, "/v1/lesson-plans?kind="+kind, nil))["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != want {
			t.Fatalf("kind=%s = %v", kind, items)
		}
	}
	if rec := a.do(http.MethodGet, "/v1/lesson-plans?kind=semestral", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("kind inválido = %d", rec.Code)
	}
}

// FR-45: plano de aula a partir de resumo de livro, por JSON (só texto) e por
// multipart (com PDF). O PDF não volta na resposta, só o nome.
func TestGenerateFromBook(t *testing.T) {
	a := newAPI(t)

	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Português", "grade": "6º ano", "base": "livro", "book_title": "Dom Casmurro", "book_summary": "Bentinho e Capitu.",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("livro por texto = %d %s", rec.Code, rec.Body)
	}
	p := decode(t, rec)
	if w := p["wizard_input"].(map[string]any); w["base"] != "livro" || w["book_summary"] != "Bentinho e Capitu." || p["info"].(map[string]any)["title"] != "Dom Casmurro" {
		t.Fatalf("plano do livro = %v", p)
	}

	pdf := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n%%EOF")
	rec = multipartGenerate(t, a, map[string]any{"subject": "Português", "grade": "6º ano", "base": "livro", "book_title": "Capitães da Areia"},
		"capitaes.pdf", "application/pdf", pdf)
	if rec.Code != http.StatusCreated {
		t.Fatalf("livro por PDF = %d %s", rec.Code, rec.Body)
	}
	w := decode(t, rec)["wizard_input"].(map[string]any)
	if w["book_file_name"] != "capitaes.pdf" {
		t.Fatalf("nome do PDF = %v", w)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatal("o conteúdo do PDF voltou na resposta")
	}

	// Plano anual a partir do PDF também vale.
	rec = multipartGenerate(t, a, map[string]any{"subject": "Português", "grade": "6º ano", "base": "livro", "kind": "anual"},
		"livro.pdf", "application/pdf", pdf)
	if rec.Code != http.StatusCreated || decode(t, rec)["kind"] != "anual" {
		t.Fatalf("anual por PDF = %d %s", rec.Code, rec.Body)
	}
}

func TestGenerateFromBookRejectsBadInput(t *testing.T) {
	a := newAPI(t)
	base := map[string]any{"subject": "Português", "grade": "6º ano", "base": "livro"}

	cases := map[string]*httptest.ResponseRecorder{
		// Base livro sem resumo e sem PDF.
		"sem material": a.do(http.MethodPost, "/v1/lesson-plans/generate", base),
		// Arquivo que diz ser PDF mas é PNG.
		"falso PDF": multipartGenerate(t, a, base, "livro.pdf", "application/pdf", []byte("\x89PNG\r\n\x1a\n0000")),
		// Payload com campo desconhecido continua recusado no multipart.
		"campo desconhecido": multipartGenerate(t, a, map[string]any{"subject": "P", "grade": "6", "base": "livro", "x": 1},
			"livro.pdf", "application/pdf", []byte("%PDF-1.4")),
	}
	for name, rec := range cases {
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, quer 422: %s", name, rec.Code, rec.Body)
		}
	}
	// Maior que 12 MB.
	big := append([]byte("%PDF-1.4\n"), make([]byte, 12<<20)...)
	if rec := multipartGenerate(t, a, base, "grande.pdf", "application/pdf", big); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("PDF de 12 MB+ = %d", rec.Code)
	}
}

// Plano de um período só (2º semestre) e plano do ano sem divisão escolhida:
// period_number vai e volta no JSON.
func TestSinglePeriodAndYearPlanOverHTTP(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "5º ano", "kind": "anual", "period_kind": "semestre", "period_number": 2, "lessons_per_week": 4,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar 2º semestre = %d %s", rec.Code, rec.Body)
	}
	plan := decode(t, rec)
	annual := plan["content"].(map[string]any)["annual"].(map[string]any)
	periods := annual["periods"].([]any)
	if annual["period_kind"] != "semestre" || annual["period_number"] != float64(2) || len(periods) != 1 ||
		periods[0].(map[string]any)["name"] != "2º semestre" {
		t.Fatalf("plano do semestre = %v", annual)
	}
	if w := plan["wizard_input"].(map[string]any); w["period_number"] != float64(2) {
		t.Fatalf("wizard = %v", w)
	}

	rec = a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "5º ano", "kind": "anual", "lessons_per_week": 2,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar ano = %d %s", rec.Code, rec.Body)
	}
	annual = decode(t, rec)["content"].(map[string]any)["annual"].(map[string]any)
	if annual["period_kind"] == "" || annual["period_number"] != float64(0) {
		t.Fatalf("plano do ano = %v", annual)
	}

	// Plano de aula não aceita período.
	rec = a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "5º ano", "theme": "Frações", "period_number": 1,
	})
	if rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest {
		t.Fatalf("aula com período = %d %s", rec.Code, rec.Body)
	}
}
