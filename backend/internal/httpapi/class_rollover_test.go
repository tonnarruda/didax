package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-18: a turma tem ano letivo; a lista mostra o ano atual por padrão; a
// administração passa as turmas para o ano seguinte numa ação, copiando
// professores, coordenadores e alunos; as antigas continuam consultáveis, e
// o boletim de cada ano mostra a turma daquele ano.
func TestClassRollover(t *testing.T) {
	a := newAPIWithDeps(t, nil, func(repo *memrepo.Repo, _ *sys.FixedClock, deps *httpapi.Deps) {
		deps.Classes.WithDirectory(repo)
		for _, u := range []identity.User{
			{ID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "ana@x.br"},
			{ID: "usr_coord", Name: "Coord. Célia", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Email: "celia@x.br"},
		} {
			u.CreatedAt = time.Now()
			if err := repo.InsertUser(context.Background(), &u); err != nil {
				t.Fatal(err)
			}
		}
	})
	admin := adminHeaders()
	ana := map[string]string{httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}

	create := func(name, grade string, body map[string]any) map[string]any {
		b := map[string]any{"name": name, "grade": grade, "subject": "Ciências", "teacher_id": "usr_ana"}
		for k, v := range body {
			b[k] = v
		}
		rec := a.doAs(http.MethodPost, "/v1/classes", b, admin)
		if rec.Code != http.StatusCreated {
			t.Fatalf("criar %s = %d %s", name, rec.Code, rec.Body)
		}
		return decode(t, rec)
	}
	c7a := create("7º A", "7º ano", nil)
	if c7a["school_year"].(float64) != 2026 {
		t.Fatalf("turma nova nasce com o ano atual: %v", c7a["school_year"])
	}
	c9a := create("9º A", "9º ano", nil)
	id7a, id9a := c7a["id"].(string), c9a["id"].(string)
	if rec := a.doAs(http.MethodPost, "/v1/classes", map[string]any{"name": "X", "year": 2025}, admin); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("turma em ano passado = %d", rec.Code)
	}
	a.doAs(http.MethodPost, "/v1/classes/"+id7a+"/students", map[string]any{"name": "Lucas", "email": "lucas@x.br"}, admin)
	a.doAs(http.MethodPost, "/v1/classes/"+id7a+"/students", map[string]any{"name": "Marina", "email": "marina@x.br"}, admin)
	a.doAs(http.MethodPut, "/v1/school/coordinators/usr_coord/classes", map[string]any{"class_ids": []string{id7a}}, admin)

	// Só a administração.
	if rec := a.doAs(http.MethodGet, "/v1/school/rollover?from_year=2026", nil, ana); rec.Code != http.StatusForbidden {
		t.Fatalf("professor na virada = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodPost, "/v1/school/rollover", map[string]any{"from_year": 2026, "classes": []map[string]any{{"class_id": id7a, "name": "8º A"}}}, ana); rec.Code != http.StatusForbidden {
		t.Fatalf("professor fazendo a virada = %d", rec.Code)
	}
	// Ano que não dá: de 2024 para 2025 (ano passado).
	if rec := a.doAs(http.MethodGet, "/v1/school/rollover?from_year=2024", nil, admin); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("virada para ano passado = %d", rec.Code)
	}

	prev := decode(t, a.doAs(http.MethodGet, "/v1/school/rollover?from_year=2026", nil, admin))
	items := prev["items"].([]any)
	if prev["to_year"].(float64) != 2027 || len(items) != 2 {
		t.Fatalf("prévia = %v", prev)
	}
	first := items[0].(map[string]any)
	if first["name"] != "7º A" || first["suggested_name"] != "8º A" || first["suggested_grade"] != "8º ano" ||
		first["students"].(float64) != 2 || first["teachers"].(float64) != 1 || first["coordinators"].(float64) != 1 {
		t.Fatalf("item da prévia = %v", first)
	}
	if ninth := items[1].(map[string]any); ninth["ends_stage"] != "fundamental" || ninth["suggested_name"] != "1º EM A" || ninth["suggested_grade"] != "1º ano EM" {
		t.Fatalf("9º ano na prévia = %v", ninth)
	}
	if _, has := first["ends_stage"]; has {
		t.Fatalf("7º ano não fecha etapa: %v", first)
	}

	// A virada da 7º A, numa ação, copiando tudo; o 9º A se forma e fica.
	rec := a.doAs(http.MethodPost, "/v1/school/rollover", map[string]any{
		"from_year": 2026, "classes": []map[string]any{{"class_id": id7a, "name": "8º A", "grade": "8º ano"}},
		"copy_teachers": true, "copy_coordinators": true, "copy_students": true,
	}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("virada = %d %s", rec.Code, rec.Body)
	}
	out := decode(t, rec)
	created := out["created"].([]any)
	if len(created) != 1 || len(out["ended"].([]any)) != 0 {
		t.Fatalf("resultado = %v", out)
	}
	n := created[0].(map[string]any)
	id8a := n["id"].(string)
	if n["name"] != "8º A" || n["school_year"].(float64) != 2027 || n["promoted_from"] != id7a ||
		len(n["students"].([]any)) != 2 || len(n["teachers"].([]any)) != 1 || n["status"] != "active" {
		t.Fatalf("turma nova = %v", n)
	}
	// A coordenadora segue com a turma nova.
	coords := decode(t, a.doAs(http.MethodGet, "/v1/school/coordinators", nil, admin))["items"].([]any)
	if ids := coords[0].(map[string]any)["class_ids"].([]any); len(ids) != 2 {
		t.Fatalf("coordenadora depois da virada = %v", ids)
	}
	// Segunda virada da mesma turma: recusada.
	if rec := a.doAs(http.MethodPost, "/v1/school/rollover", map[string]any{"from_year": 2026, "classes": []map[string]any{{"class_id": id7a, "name": "8º A"}}}, admin); rec.Code != http.StatusConflict {
		t.Fatalf("segunda virada = %d %s", rec.Code, rec.Body)
	}
	// Turma de 2027 não serve de origem para 2026, e o lote é conferido
	// inteiro antes de gravar: o 9º A, válido e na frente, não é passado.
	if rec := a.doAs(http.MethodPost, "/v1/school/rollover", map[string]any{"from_year": 2026, "classes": []map[string]any{
		{"class_id": id9a, "name": "Ensino Médio 1"}, {"class_id": id8a, "name": "9º A"}}}, admin); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("turma do ano errado = %d", rec.Code)
	}
	if got := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+id9a, nil, admin)); got["promoted_to"] != nil {
		t.Fatalf("lote recusado gravou parte: %v", got["promoted_to"])
	}

	// Lista: o ano atual por padrão; o filtro oferece 2026 e 2027.
	list := func(q string) (ids map[string]bool, years []any) {
		d := decode(t, a.doAs(http.MethodGet, "/v1/classes"+q, nil, admin))
		ids = map[string]bool{}
		for _, x := range d["items"].([]any) {
			ids[x.(map[string]any)["id"].(string)] = true
		}
		return ids, d["years"].([]any)
	}
	if ids, years := list(""); len(ids) != 2 || !ids[id7a] || !ids[id9a] || len(years) != 2 || years[0].(float64) != 2027 {
		t.Fatalf("lista padrão (2026) = %v, anos %v", ids, years)
	}
	if ids, _ := list("?year=2027"); len(ids) != 1 || !ids[id8a] {
		t.Fatalf("lista de 2027 = %v", ids)
	}
	if ids, _ := list("?year=all"); len(ids) != 3 {
		t.Fatalf("todas = %v", ids)
	}
	if rec := a.doAs(http.MethodGet, "/v1/classes?year=abc", nil, admin); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ano inválido = %d", rec.Code)
	}

	// Encerrar as de 2026 já passadas: só a 7º A (o 9º A não foi passado).
	rec = a.doAs(http.MethodPost, "/v1/school/rollover", map[string]any{"from_year": 2026, "end_old": true}, admin)
	if ended := decode(t, rec)["ended"].([]any); len(ended) != 1 || ended[0] != id7a {
		t.Fatalf("encerradas = %v", ended)
	}
	// A antiga continua consultável, encerrada e ligada à nova.
	old := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+id7a, nil, admin))
	if old["status"] != "ended" || old["promoted_to"] != id8a || old["school_year"].(float64) != 2026 {
		t.Fatalf("turma antiga = %v", old)
	}

	// Boletim: o aluno está nas duas turmas; cada ano mostra a sua.
	lucas := ""
	for _, s := range n["students"].([]any) {
		if s.(map[string]any)["name"] == "Lucas" {
			lucas = s.(map[string]any)["id"].(string)
		}
	}
	lucasHdr := map[string]string{httpapi.HeaderUser: lucas, httpapi.HeaderName: "Lucas", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	card := func(year string) []string {
		var names []string
		for _, x := range decode(t, a.doAs(http.MethodGet, "/v1/aluno/boletim?year="+year, nil, lucasHdr))["subjects"].([]any) {
			names = append(names, x.(map[string]any)["class_name"].(string))
		}
		return names
	}
	if got := card("2026"); len(got) != 1 || got[0] != "7º A" {
		t.Fatalf("boletim 2026 = %v", got)
	}
	if got := card("2027"); len(got) != 1 || got[0] != "8º A" {
		t.Fatalf("boletim 2027 = %v", got)
	}

	// Histórico: a virada entra com a turma nova.
	hist := decode(t, a.doAs(http.MethodGet, "/v1/school-history?group=turma", nil, admin))
	found := false
	for _, x := range hist["items"].([]any) {
		if x.(map[string]any)["action"] == "turma.virada" {
			found = true
		}
	}
	if !found {
		t.Fatalf("histórico sem a virada: %v", hist)
	}
}
