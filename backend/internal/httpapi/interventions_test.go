package httpapi_test

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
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
	if sk, _ := got["skills"].([]any); len(sk) != 1 || sk[0].(map[string]any)["code"] != got["skill_codes"].([]any)[0] {
		t.Fatalf("skills = %v", got["skills"])
	}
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

// F-02 (2.7): quem lê os alunos sem intervenção, e o que a rota recusa. O
// recurso não contratado está em TestModuleRoutesBlockedPerModule.
func TestPendingInterventionsRoute(t *testing.T) {
	const path = "/v1/interventions/pending"
	a := newAPI(t)
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	st := decode(t, a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"}))
	lucas := st["students"].([]any)[0].(map[string]any)["id"].(string)
	// Duas provas de duas questões, tudo errado: dificuldade.
	for _, title := range []string{"P1", "P2"} {
		items := []map[string]any{}
		for range 2 {
			items = append(items, map[string]any{"prompt": "x", "type": "open", "points": 1, "skill_codes": []string{"EF07CI02"}})
		}
		asm := decode(t, a.do(http.MethodPost, "/v1/assessments", map[string]any{"title": title, "subject": "Ciências", "class_ids": []string{classID}, "items": items}))["id"].(string)
		if rec := a.do(http.MethodPost, "/v1/assessments/"+asm+"/publish", nil); rec.Code != http.StatusOK {
			t.Fatalf("publicar = %d %s", rec.Code, rec.Body)
		}
		sub := decode(t, a.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": classID, "student_id": lucas, "student_name": "Lucas"}))["id"].(string)
		rec := a.do(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{
			{"item_index": 0, "points": 0}, {"item_index": 1, "points": 0}}})
		if rec.Code != http.StatusOK {
			t.Fatalf("corrigir = %d %s", rec.Code, rec.Body)
		}
	}

	headers := func(user, role, tenant string) map[string]string {
		return map[string]string{httpapi.HeaderUser: user, httpapi.HeaderName: "X", httpapi.HeaderRole: role, httpapi.HeaderTenant: tenant}
	}
	rec := a.do(http.MethodGet, path, nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("professora = %d %q %s", rec.Code, rec.Header().Get("Cache-Control"), rec.Body)
	}
	got := decode(t, rec)
	if got["state"] != "pending" || got["students"] != 1.0 || got["can_create"] != true || !strings.Contains(rec.Body.String(), "Lucas") {
		t.Fatalf("professora = %s", rec.Body)
	}
	if tot := decode(t, a.do(http.MethodGet, path+"/total", nil)); tot["students"] != got["students"] || tot["state"] != got["state"] {
		t.Fatalf("total = %v, lista = %s", tot, rec.Body)
	}
	for name, h := range map[string]map[string]string{"coordenação": coordHeaders(), "direção": directorHeaders()} {
		r := a.doAs(http.MethodGet, path+"?class_id="+classID, nil, h)
		if r.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", name, r.Code, r.Body)
		}
		if got := decode(t, r); got["students"] != 1.0 || got["can_create"] != (name == "coordenação") {
			t.Errorf("%s = %s", name, r.Body)
		}
	}

	for _, c := range []struct {
		name, query string
		h           map[string]string
		want        int
	}{
		{"aluno", "", headers(lucas, "aluno", "sch_a"), http.StatusForbidden},
		{"responsável", "", headers("usr_resp", "responsavel", "sch_a"), http.StatusForbidden},
		{"administração", "", adminHeaders(), http.StatusForbidden},
		{"professor de outra turma, sem filtro", "", headers("usr_beto", "professor", "sch_a"), http.StatusOK},
		{"professor de outra turma, pela turma", "?class_id=" + classID, headers("usr_beto", "professor", "sch_a"), http.StatusNotFound},
		{"direção de outra escola, sem filtro", "", headers("usr_dir_b", "diretor", "sch_b"), http.StatusOK},
		{"direção de outra escola, pela turma", "?class_id=" + classID, headers("usr_dir_b", "diretor", "sch_b"), http.StatusNotFound},
	} {
		r := a.doAs(http.MethodGet, path+c.query, nil, c.h)
		if r.Code != c.want || strings.Contains(r.Body.String(), "Lucas") || strings.Contains(r.Body.String(), lucas) {
			t.Errorf("%s = %d, quer %d (%s)", c.name, r.Code, c.want, r.Body)
		}
		if c.want == http.StatusOK && decode(t, r)["state"] != "insufficient_data" {
			t.Errorf("%s: %s", c.name, r.Body)
		}
	}
}

// F02-9: a escola só com o Core vê o total e nada que identifique aluno,
// turma ou habilidade; a lista continua bloqueada.
func TestPendingTotalOnCore(t *testing.T) {
	const path = "/v1/interventions/pending/total"
	g := newGatedAPI(t, school.CoreModules())
	rec := g.doAs(http.MethodGet, path, nil, coordHeaders())
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("total = %d %s", rec.Code, rec.Body)
	}
	keys := []string{}
	for k := range decode(t, rec) {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if got := strings.Join(keys, " "); got != "state students students_conclusive students_enrolled updated_at" {
		t.Fatalf("campos = %s", got)
	}
	if status, code, _ := g.call(http.MethodGet, "/v1/interventions/pending", coordHeaders()); status != http.StatusForbidden || code != "module_disabled" {
		t.Fatalf("lista no Core = %d %s", status, code)
	}
	for name, h := range map[string]map[string]string{"responsável": guardianHeaders, "administração": schoolAdminHeaders} {
		if status, _, _ := g.call(http.MethodGet, path, h); status != http.StatusForbidden {
			t.Errorf("%s = %d", name, status)
		}
	}
}
