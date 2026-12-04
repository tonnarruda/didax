package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F2-05: ciclo da observação pela API, com os papéis e o histórico sem o texto.
func TestObservationsHTTP(t *testing.T) {
	a := newAPI(t)
	cls := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))
	classID := cls["id"].(string)
	rec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lia Souza"})
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("aluno = %d, %s", rec.Code, rec.Body)
	}
	studentID := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
	base := "/v1/classes/" + classID + "/students/" + studentID + "/observations"
	const secret = "Relata dificuldade para dormir"

	rec = a.do(http.MethodPost, base, map[string]any{"text": secret, "skill_code": "ef07ci02"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d, %s", rec.Code, rec.Body)
	}
	created := decode(t, rec)
	if created["mine"] != true || created["skill_code"] != "EF07CI02" || created["author_name"] != "Prof. Ana" {
		t.Fatalf("criada = %v", created)
	}
	id := created["id"].(string)

	rec = a.do(http.MethodGet, base, nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("listar = %d, cache %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if items := decode(t, rec)["items"].([]any); len(items) != 1 {
		t.Fatalf("itens = %v", items)
	}
	// Coordenação lê, mas não edita o que não escreveu.
	if rec := a.doAs(http.MethodGet, base, nil, coordHeaders()); rec.Code != http.StatusOK || decode(t, rec)["items"].([]any)[0].(map[string]any)["mine"] != false {
		t.Fatalf("coordenação lê = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodPatch, "/v1/observations/"+id, map[string]any{"text": "outro"}, coordHeaders()); rec.Code != http.StatusForbidden {
		t.Fatalf("coordenação edita = %d", rec.Code)
	}
	// Direção e administração não acessam.
	for _, role := range []string{"diretor", "administrador"} {
		h := map[string]string{httpapi.HeaderUser: "usr_x", httpapi.HeaderName: "X", httpapi.HeaderRole: role, httpapi.HeaderTenant: "sch_a"}
		if rec := a.doAs(http.MethodGet, base, nil, h); rec.Code != http.StatusForbidden {
			t.Errorf("%s lê = %d, quer 403", role, rec.Code)
		}
	}
	if rec := a.do(http.MethodPatch, "/v1/observations/"+id, map[string]any{"text": "  "}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("texto vazio = %d", rec.Code)
	}
	if rec := a.do(http.MethodPatch, "/v1/observations/"+id, map[string]any{"text": "Dormindo melhor"}); rec.Code != http.StatusOK {
		t.Fatalf("editar = %d, %s", rec.Code, rec.Body)
	}
	if rec := a.do(http.MethodDelete, "/v1/observations/"+id, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("apagar = %d", rec.Code)
	}

	// Histórico: cada acesso tem linha; o texto não aparece.
	admin := map[string]string{httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir.", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a"}
	rec = a.doAs(http.MethodGet, "/v1/school-history", nil, admin)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Contains(body, "dormir") || strings.Contains(body, "Dormindo") {
		t.Fatalf("histórico = %d; texto vazou? %v", rec.Code, strings.Contains(body, "dormir"))
	}
	for _, action := range []string{"observacao.registrar", "observacao.ler", "observacao.alterar", "observacao.excluir"} {
		if !strings.Contains(body, action) {
			t.Errorf("histórico sem %s", action)
		}
	}
}
