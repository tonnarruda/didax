package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
)

// GET /v1/bncc/skills?codes=… devolve a descrição oficial de cada código, para
// a tela mostrar ao passar o mouse sobre o chip da habilidade.
func TestBNCCSkillsByCodes(t *testing.T) {
	a := newAPIWithBNCC(t, bncc.New([]bncc.Skill{
		{Code: "EF05MA03", Description: "Identificar e representar frações."},
		{Code: "EF05MA04", Description: "Identificar frações equivalentes."},
	}))
	rec := a.do(http.MethodGet, "/v1/bncc/skills?codes=ef05ma03,EF05MA04,EF99XX99,EF05MA03", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, %s", rec.Code, rec.Body)
	}
	items := decode(t, rec)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("quer 2 (grafia oficial, sem repetir, sem o inexistente), veio %v", items)
	}
	first := items[0].(map[string]any)
	if first["code"] != "EF05MA03" || first["description"] != "Identificar e representar frações." {
		t.Fatalf("primeiro = %v", first)
	}
	many := strings.TrimSuffix(strings.Repeat("EF05MA03,", 101), ",")
	if rec := a.do(http.MethodGet, "/v1/bncc/skills?codes="+many, nil); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("101 códigos = %d, quer recusa", rec.Code)
	}
}
