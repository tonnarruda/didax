package httpapi_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F-03: as rotas do próximo passo e o que elas recusam. As regras estão em
// domain/nextstep e app/interventions.
func TestNextStepsRoutes(t *testing.T) {
	const path = "/v1/next-steps"
	a := newAPI(t)
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	st := decode(t, a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"}))
	lucas := st["students"].([]any)[0].(map[string]any)["id"].(string)

	// A API de teste já traz outras turmas da professora.
	row := func() map[string]any {
		t.Helper()
		rec := a.do(http.MethodGet, path, nil)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("lista = %d %s", rec.Code, rec.Body)
		}
		for _, x := range decode(t, rec)["items"].([]any) {
			if it := x.(map[string]any); it["class_id"] == classID {
				return it
			}
		}
		t.Fatalf("turma fora da lista: %s", rec.Body)
		return nil
	}
	kind := func() any { return row()["step"].(map[string]any)["kind"] }
	if kind() != "assess" {
		t.Fatalf("sem avaliação = %v", row())
	}

	target := map[string]any{"class_id": classID, "subject": "Ciências", "step": "assess"}
	rec := a.do(http.MethodPost, path+"/snooze", target)
	if rec.Code != http.StatusOK || decode(t, rec)["until"] == nil || kind() != "snoozed" {
		t.Fatalf("adiar = %d %s, passo %v", rec.Code, rec.Body, kind())
	}
	q := url.Values{"class_id": {classID}, "subject": {"Ciências"}, "step": {"assess"}}
	if rec := a.do(http.MethodDelete, path+"/snooze?"+q.Encode(), nil); rec.Code != http.StatusNoContent || kind() != "assess" {
		t.Fatalf("retomar = %d, passo %v", rec.Code, kind())
	}
	target["step"] = "correct"
	if rec := a.do(http.MethodPost, path+"/snooze", target); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "not_snoozable") {
		t.Fatalf("adiar correção = %d %s", rec.Code, rec.Body)
	}
	target["step"] = "assess"

	headers := func(user, role, tenant string) map[string]string {
		return map[string]string{httpapi.HeaderUser: user, httpapi.HeaderName: "X", httpapi.HeaderRole: role, httpapi.HeaderTenant: tenant}
	}
	for _, c := range []struct {
		name         string
		h            map[string]string
		list, snooze int
	}{
		{"aluno", headers(lucas, "aluno", "sch_a"), http.StatusForbidden, http.StatusForbidden},
		{"responsável", headers("usr_resp", "responsavel", "sch_a"), http.StatusForbidden, http.StatusForbidden},
		{"coordenação", coordHeaders(), http.StatusForbidden, http.StatusForbidden},
		{"direção", directorHeaders(), http.StatusForbidden, http.StatusForbidden},
		{"professor de outra turma", headers("usr_beto", "professor", "sch_a"), http.StatusOK, http.StatusNotFound},
		{"professora de outra escola", headers("usr_ana", "professor", "sch_b"), http.StatusOK, http.StatusNotFound},
	} {
		r := a.doAs(http.MethodGet, path, nil, c.h)
		if r.Code != c.list || strings.Contains(r.Body.String(), classID) {
			t.Errorf("%s, lista = %d %s", c.name, r.Code, r.Body)
		}
		if r := a.doAs(http.MethodPost, path+"/snooze", target, c.h); r.Code != c.snooze {
			t.Errorf("%s, adiar = %d %s", c.name, r.Code, r.Body)
		}
	}
}

// Com correção ou com intervenções, a rota responde; sem as duas, não há
// situação a mostrar.
func TestNextStepsModules(t *testing.T) {
	for _, c := range []struct {
		mods []school.Module
		want int
	}{
		{[]school.Module{school.ModuleCorrecao}, http.StatusOK},
		{[]school.Module{school.ModuleIntervencoes}, http.StatusOK},
		{[]school.Module{school.ModulePlanejamento, school.ModuleAvaliacoes, school.ModulePaineis}, http.StatusForbidden},
	} {
		if status, code, _ := newGatedAPI(t, c.mods).call(http.MethodGet, "/v1/next-steps", nil); status != c.want {
			t.Errorf("%v = %d %s, quer %d", c.mods, status, code, c.want)
		}
	}
}
