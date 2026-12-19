package httpapi_test

import (
	"context"
	"net/http"
	"sort"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-01b e D7 (SPEC-025): o que a coordenação vê é uma escolha explícita.
// Com "classes", vê só as turmas que coordena e o conteúdo dos professores
// delas; com "school" (o padrão), a escola toda, tenha ou não turma atribuída.
func TestCoordinatorScope(t *testing.T) {
	a := newAPIWithDeps(t, nil, func(repo *memrepo.Repo, _ *sys.FixedClock, deps *httpapi.Deps) {
		deps.Classes.WithDirectory(repo)
		for _, u := range []identity.User{
			{ID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "ana@x.br"},
			{ID: "usr_beto", Name: "Prof. Beto", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "beto@x.br"},
			{ID: "usr_caio", Name: "Prof. Caio", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "caio@x.br"},
			{ID: "usr_coord", Name: "Coord. Célia", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Email: "celia@x.br"},
		} {
			u.CreatedAt = time.Now()
			if err := repo.InsertUser(context.Background(), &u); err != nil {
				t.Fatal(err)
			}
		}
	})
	prof := func(id, name string) map[string]string {
		return map[string]string{httpapi.HeaderUser: id, httpapi.HeaderName: name, httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	}
	admin, coord := adminHeaders(), coordHeaders()
	type world struct{ class, asm, sub string }
	mk := func(h map[string]string, name string, points float64) world {
		id := decode(t, a.doAs(http.MethodPost, "/v1/classes", map[string]any{"name": name, "subject": "Ciências"}, h))["id"].(string)
		a.doAs(http.MethodPost, "/v1/classes/"+id+"/students", map[string]any{"name": "Aluno " + name}, h)
		stu := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+id, nil, h))["students"].([]any)[0].(map[string]any)["id"].(string)
		asm := decode(t, a.doAs(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova " + name, "subject": "Ciências",
			"class_ids": []string{id}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}, h))["id"].(string)
		a.doAs(http.MethodPost, "/v1/assessments/"+asm+"/publish", nil, h)
		sub := decode(t, a.doAs(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asm, "class_id": id, "student_id": stu, "student_name": "x"}, h))["id"].(string)
		a.doAs(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": points}}}, h)
		return world{id, asm, sub}
	}
	a6 := mk(prof("usr_ana", "Prof. Ana"), "6º A", 4)
	b6 := mk(prof("usr_beto", "Prof. Beto"), "6º B", 5)
	a7 := mk(prof("usr_caio", "Prof. Caio"), "7º A", 3)

	titles := func(path string, h map[string]string, field string) []string {
		var out []string
		for _, x := range decode(t, a.doAs(http.MethodGet, path, nil, h))["items"].([]any) {
			out = append(out, x.(map[string]any)[field].(string))
		}
		sort.Strings(out)
		return out
	}
	// Sem atribuição: a escola toda (ninguém perde acesso no deploy).
	if got := titles("/v1/classes", coord, "name"); len(got) != 3 {
		t.Fatalf("coordenação sem turma atribuída = %v, quer as 3", got)
	}

	// Atribuição em lote: só a administração; coordenador de verdade; turma que existe.
	put := func(h map[string]string, who, reach string, classes ...string) int {
		body := map[string]any{"class_ids": classes}
		if reach != "" {
			body["reach"] = reach
		}
		return a.doAs(http.MethodPut, "/v1/school/coordinators/"+who+"/classes", body, h).Code
	}
	set := func(h map[string]string, who string, classes ...string) int {
		return put(h, who, "classes", classes...)
	}
	// Coordenar uma turma não recorta a visão (D7): continua vendo a escola.
	if code := put(admin, "usr_coord", "", a6.class); code != http.StatusOK {
		t.Fatalf("coordenar a 6º A sem mudar o alcance = %d", code)
	}
	if got := titles("/v1/classes", coord, "name"); len(got) != 3 {
		t.Fatalf("coordena a 6º A e vê a escola = %v, quer as 3", got)
	}
	if me := decode(t, a.doAs(http.MethodGet, "/v1/auth/me", nil, coord)); me["scoped"] == true {
		t.Fatalf("auth/me com alcance escola = %v, sem scoped", me)
	}
	if code := put(admin, "usr_coord", "turmas", a6.class); code != http.StatusUnprocessableEntity {
		t.Fatalf("alcance desconhecido = %d, quer 422", code)
	}
	if code := put(admin, "usr_coord", "classes"); code != http.StatusUnprocessableEntity {
		t.Fatalf("só as turmas dele, sem nenhuma turma = %d, quer 422", code)
	}
	if code := set(coord, "usr_coord", a6.class); code != http.StatusForbidden {
		t.Fatalf("coordenação se atribuindo = %d, quer 403", code)
	}
	if code := set(admin, "usr_ana", a6.class); code != http.StatusUnprocessableEntity {
		t.Fatalf("atribuir turma a professor = %d, quer 422", code)
	}
	if code := set(admin, "usr_coord", "cls_nao_existe"); code != http.StatusNotFound {
		t.Fatalf("turma inexistente = %d, quer 404", code)
	}
	if code := set(admin, "usr_coord", a6.class, b6.class); code != http.StatusOK {
		t.Fatalf("atribuir 6º A e 6º B = %d", code)
	}
	list := decode(t, a.doAs(http.MethodGet, "/v1/school/coordinators", nil, admin))["items"].([]any)
	if len(list) != 1 || len(list[0].(map[string]any)["class_ids"].([]any)) != 2 || list[0].(map[string]any)["reach"] != "classes" {
		t.Fatalf("coordenadores e turmas = %v", list)
	}
	// A direção também atribui (10/12/2026): lista, tira o 6º B e devolve;
	// professor não. A direção continua sem criar turma.
	dir := directorHeaders()
	if code := set(prof("usr_ana", "Prof. Ana"), "usr_coord", a6.class); code != http.StatusForbidden {
		t.Fatalf("professor atribuindo = %d, quer 403", code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/school/coordinators", nil, dir); rec.Code != http.StatusOK {
		t.Fatalf("direção lista a coordenação = %d", rec.Code)
	}
	if code := set(dir, "usr_coord", a6.class); code != http.StatusOK {
		t.Fatalf("direção atribuindo = %d", code)
	}
	if got := decode(t, a.doAs(http.MethodGet, "/v1/school/coordinators", nil, dir))["items"].([]any)[0].(map[string]any)["class_ids"].([]any); len(got) != 1 {
		t.Fatalf("depois da direção: %v, quer só o 6º A", got)
	}
	if code := set(dir, "usr_coord", a6.class, b6.class); code != http.StatusOK {
		t.Fatalf("direção devolvendo o 6º B = %d", code)
	}
	if rec := a.doAs(http.MethodPost, "/v1/classes", map[string]any{"name": "8º A", "subject": "Ciências"}, dir); rec.Code != http.StatusForbidden {
		t.Fatalf("direção criando turma = %d, quer 403", rec.Code)
	}

	// Aceite: turma fora do recorte dá 404; conteúdo dos outros professores some.
	if got := titles("/v1/classes", coord, "name"); len(got) != 2 || got[0] != "6º A" || got[1] != "6º B" {
		t.Fatalf("turmas da coordenação = %v", got)
	}
	if rec := a.doAs(http.MethodGet, "/v1/classes/"+a7.class, nil, coord); rec.Code != http.StatusNotFound {
		t.Fatalf("turma 7º A (não atribuída) = %d, quer 404", rec.Code)
	}
	if got := titles("/v1/assessments", coord, "title"); len(got) != 2 || got[0] != "Prova 6º A" || got[1] != "Prova 6º B" {
		t.Fatalf("avaliações da coordenação = %v", got)
	}
	for path, want := range map[string]int{
		"/v1/assessments/" + a7.asm: http.StatusNotFound, "/v1/corrections/" + a7.sub: http.StatusNotFound,
		"/v1/assessments/" + a6.asm: http.StatusOK, "/v1/corrections/" + b6.sub: http.StatusOK,
	} {
		if rec := a.doAs(http.MethodGet, path, nil, coord); rec.Code != want {
			t.Fatalf("coordenação GET %s = %d, quer %d", path, rec.Code, want)
		}
	}
	if got := decode(t, a.doAs(http.MethodGet, "/v1/corrections", nil, coord))["items"].([]any); len(got) != 2 {
		t.Fatalf("correções da coordenação = %d, quer 2", len(got))
	}
	risk := decode(t, a.doAs(http.MethodGet, "/v1/reports/summary", nil, coord))["at_risk_students"].([]any)
	if len(risk) != 2 {
		t.Fatalf("alunos em risco da coordenação = %d, quer 2 (sem o da 7º A)", len(risk))
	}
	// A sessão avisa a tela que há recorte ("das suas turmas", não "da escola").
	if me := decode(t, a.doAs(http.MethodGet, "/v1/auth/me", nil, coord)); me["scoped"] != true {
		t.Fatalf("auth/me da coordenação com turmas = %v, quer scoped", me)
	}
	if me := decode(t, a.do(http.MethodGet, "/v1/auth/me", nil)); me["scoped"] != nil {
		t.Fatalf("auth/me do professor = %v, sem scoped", me)
	}
	// F1-10: as contagens da coordenação vêm dos indicadores, no recorte dela.
	if ind := decode(t, a.doAs(http.MethodGet, "/v1/analytics", nil, coord)); ind["overview"].(map[string]any)["classes"].(float64) != 2 {
		t.Fatalf("turmas no painel da coordenação = %v", ind["overview"])
	}
	if rec := a.doAs(http.MethodPost, "/v1/classes/"+a7.class+"/students", map[string]any{"name": "Novo"}, coord); rec.Code != http.StatusNotFound {
		t.Fatalf("matricular na 7º A = %d, quer 404", rec.Code)
	}
	if rec := a.doAs(http.MethodPost, "/v1/classes/"+a6.class+"/students", map[string]any{"name": "Novo"}, coord); rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("matricular na 6º A = %d", rec.Code)
	}
	// Direção não tem recorte.
	if got := titles("/v1/classes", directorHeaders(), "name"); len(got) != 3 {
		t.Fatalf("direção = %v, quer as 3", got)
	}
	// Tirar a última turma sem mudar o alcance é recusado: ele não veria
	// nada. Voltar à escola inteira é uma escolha explícita.
	if code := put(admin, "usr_coord", ""); code != http.StatusUnprocessableEntity {
		t.Fatalf("tirar todas mantendo só as turmas dele = %d, quer 422", code)
	}
	if code := put(admin, "usr_coord", "school", a6.class); code != http.StatusOK {
		t.Fatalf("voltar à escola inteira = %d", code)
	}
	if got := titles("/v1/classes", coord, "name"); len(got) != 3 {
		t.Fatalf("de volta à escola inteira = %v, quer as 3", got)
	}
}
