package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/saeb"
)

// SPEC-022 SA-01: GET /v1/saeb/descriptors com o catálogo real.
func TestSaebDescriptorsHTTP(t *testing.T) {
	a := newAPI(t)
	// Sem catálogo: lista vazia, não erro.
	rec := a.do(http.MethodGet, "/v1/saeb/descriptors?subject=Matem%C3%A1tica&grade=5%C2%BA%20ano", nil)
	if rec.Code != http.StatusOK || len(decode(t, rec)["items"].([]any)) != 0 {
		t.Fatalf("sem catálogo = %d, %s", rec.Code, rec.Body)
	}

	cat, _, err := saeb.LoadFirst("../../data/saeb.json")
	if err != nil {
		t.Fatal(err)
	}
	a.srv.SetSaebCatalog(cat)

	rec = a.do(http.MethodGet, "/v1/saeb/descriptors?subject=Matem%C3%A1tica&grade=4%C2%BA%20ano&limit=200", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("busca = %d, %s", rec.Code, rec.Body)
	}
	items := decode(t, rec)["items"].([]any)
	if len(items) == 0 {
		t.Fatal("4º ano de Matemática sem descritor")
	}
	first := items[0].(map[string]any)
	if first["grade"].(float64) != 5 || first["official_code"] != true || first["knowledge_axis"] == "" {
		t.Fatalf("descritor = %v, quer matriz do 5º com código oficial", first)
	}

	rec = a.do(http.MethodGet, "/v1/saeb/descriptors?codes=5n1.1,9CH-B3,nao-existe", nil)
	items = decode(t, rec)["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["code"] != "5N1.1" || items[1].(map[string]any)["official_code"] != false {
		t.Fatalf("por código = %v", items)
	}

	if rec := a.do(http.MethodGet, "/v1/saeb/descriptors?q=x&limit=0", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("limite inválido = %d, quer 422", rec.Code)
	}
}

// SA-03: GET /v1/assessments/{id}/saeb-results.
func TestAssessmentSaebResultsHTTP(t *testing.T) {
	a := newAPI(t)
	asm := decode(t, a.do(http.MethodPost, "/v1/assessments", assessmentPayload()))
	id := asm["id"].(string)
	items := asm["items"].([]any)
	if _, ok := items[0].(map[string]any)["saeb_codes"].([]any); !ok {
		t.Fatalf("item sem saeb_codes na resposta: %v", items[0])
	}
	rec := a.do(http.MethodGet, "/v1/assessments/"+id+"/saeb-results", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("saeb-results = %d, %s", rec.Code, rec.Body)
	}
	if got := decode(t, rec); got["assessment_id"] != id {
		t.Fatalf("corpo = %v", got)
	}
	if rec := a.do(http.MethodGet, "/v1/assessments/nao-existe/saeb-results", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("avaliação inexistente = %d, quer 404", rec.Code)
	}
}
