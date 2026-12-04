package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F2-08: as rotas de intervenção, com uma intervenção gravada direto no
// repositório (o cálculo do diagnóstico é testado no serviço).
func TestInterventionRoutes(t *testing.T) {
	var repo *memrepo.Repo
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, _ *sys.FixedClock, _ *httpapi.Deps) { repo = r })
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	st := decode(t, a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"}))
	lucas := st["students"].([]any)[0].(map[string]any)["id"].(string)

	// Sem correção: ninguém sinalizado.
	rec := a.do(http.MethodPost, "/v1/interventions", map[string]any{"class_id": classID, "skill_codes": []string{"EF07CI02"}})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "not_flagged") {
		t.Fatalf("sem sinalizados = %d %s", rec.Code, rec.Body)
	}

	it, err := intervention.New("itv_1", "sch_a", &diagnosis.Snapshot{ClassID: classID, Subject: "Ciências", SkillCodes: []string{"EF07CI02"},
		Students: []diagnosis.SnapshotStudent{{StudentID: lucas, SkillCode: "EF07CI02", Status: diagnosis.StatusDifficulty, Percent: 20}}},
		[]string{lucas}, "", "Mãe relatou dificuldade em casa", "usr_ana", "Prof. Ana", "usr_ana", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertIntervention(context.Background(), it); err != nil {
		t.Fatal(err)
	}

	list := decode(t, a.do(http.MethodGet, "/v1/interventions?status=active", nil))["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("lista = %v", list)
	}
	got := list[0].(map[string]any)
	if got["class_name"] != "7º A" || got["can_manage"] != true || got["students"].([]any)[0].(map[string]any)["name"] != "Lucas" {
		t.Fatalf("item = %v", got)
	}
	// F2-09: o detalhe traz o antes e depois; sem atividade, sem evidência depois.
	det := decode(t, a.do(http.MethodGet, "/v1/interventions/itv_1", nil))
	cmp, _ := det["comparison"].(map[string]any)
	if cmp == nil || det["frozen"] != false {
		t.Fatalf("detalhe sem comparação: %v", det)
	}
	ch := cmp["changes"].([]any)[0].(map[string]any)
	if ch["outcome"] != "no_evidence" || ch["missing_questions"] != 3.0 || ch["before"].(map[string]any)["percent"] != 20.0 {
		t.Fatalf("comparação = %v", ch)
	}
	if rec := a.do(http.MethodGet, "/v1/interventions?status=pausada", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("situação inválida = %d", rec.Code)
	}
	// Concluir.
	rec = a.do(http.MethodPatch, "/v1/interventions/itv_1", map[string]any{"status": "done"})
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "done" {
		t.Fatalf("concluir = %d %s", rec.Code, rec.Body)
	}
	// Coordenação vê; direção vê sem conduzir; administração e aluno, não.
	if items := decode(t, a.doAs(http.MethodGet, "/v1/interventions", nil, coordHeaders()))["items"].([]any); len(items) != 1 {
		t.Fatalf("coordenação = %v", items)
	}
	if rec := a.doAs(http.MethodGet, "/v1/interventions/itv_1", nil, directorHeaders()); rec.Code != http.StatusOK || decode(t, rec)["can_manage"] != false {
		t.Fatalf("direção = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPatch, "/v1/interventions/itv_1", map[string]any{"status": "active"}, directorHeaders()); rec.Code != http.StatusForbidden {
		t.Fatalf("direção reabrindo = %d", rec.Code)
	}
	student := map[string]string{httpapi.HeaderUser: lucas, httpapi.HeaderName: "Lucas", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	for name, h := range map[string]map[string]string{"administração": adminHeaders(), "aluno": student} {
		if rec := a.doAs(http.MethodGet, "/v1/interventions", nil, h); rec.Code != http.StatusForbidden {
			t.Fatalf("%s = %d", name, rec.Code)
		}
	}
	// O histórico da escola tem o registro da conclusão, sem as anotações.
	hist := a.doAs(http.MethodGet, "/v1/school-history", nil, adminHeaders())
	if hist.Code != http.StatusOK || !strings.Contains(hist.Body.String(), "intervencao.situacao") || strings.Contains(hist.Body.String(), "dificuldade em casa") {
		t.Fatalf("histórico = %d %s", hist.Code, hist.Body)
	}
	if rec := a.do(http.MethodGet, "/v1/interventions/itv_x", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("inexistente = %d", rec.Code)
	}
}
