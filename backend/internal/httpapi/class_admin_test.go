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

// F1-02 parte 3 (meio-termo, decisão de 2026-12-03): o professor cria a
// turma e edita só a que é só dele; turma compartilhada, nome e alunos ficam
// com a administração (a coordenação continua matriculando); vincular
// professores é sempre da administração.
func TestClassAdministration(t *testing.T) {
	a := newAPIWithDeps(t, nil, func(repo *memrepo.Repo, _ *sys.FixedClock, deps *httpapi.Deps) {
		deps.Classes.WithDirectory(repo)
		for _, u := range []identity.User{
			{ID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "ana@x.br"},
			{ID: "usr_beto", Name: "Prof. Beto", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "beto@x.br"},
			{ID: "usr_off", Name: "Prof. Desativado", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Email: "off@x.br", Status: identity.StatusDisabled},
			{ID: "usr_outra", Name: "Prof. Outra Escola", Role: lessonplan.RoleProfessor, TenantID: "sch_b", Email: "outra@x.br"},
			{ID: "usr_coord", Name: "Coord. Célia", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Email: "celia@x.br"},
		} {
			u.CreatedAt = time.Now()
			if err := repo.InsertUser(context.Background(), &u); err != nil {
				t.Fatal(err)
			}
		}
	})
	admin, beto := adminHeaders(), map[string]string{httpapi.HeaderUser: "usr_beto", httpapi.HeaderName: "Prof. Beto", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}

	// Administração cria a turma já com a professora.
	rec := a.doAs(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências", "teacher_id": "usr_ana"}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("administração criando turma = %d %s", rec.Code, rec.Body)
	}
	created := decode(t, rec)
	classID := created["id"].(string)
	if tt := created["teachers"].([]any); len(tt) != 1 || tt[0].(map[string]any)["teacher_id"] != "usr_ana" || tt[0].(map[string]any)["teacher_name"] != "Prof. Ana" {
		t.Fatalf("vínculo na criação = %v (a administração não pode virar professora)", tt)
	}
	// Turma só da Ana: ela edita e matricula.
	if p := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["permissions"].(map[string]any); p["edit"] != true || p["enroll"] != true || p["teachers"] != false {
		t.Fatalf("permissões da Ana (única professora) = %v", p)
	}
	if rec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"}); rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("Ana matriculando na turma só dela = %d %s", rec.Code, rec.Body)
	}

	// Vínculos: só a administração; professor de verdade, ativo, da escola.
	assign := func(h map[string]string, teacher, subject string) int {
		return a.doAs(http.MethodPost, "/v1/classes/"+classID+"/teachers", map[string]any{"teacher_id": teacher, "subject": subject}, h).Code
	}
	if code := assign(beto, "usr_beto", "Matemática"); code != http.StatusForbidden {
		t.Fatalf("professor se vinculando = %d, quer 403", code)
	}
	for teacher, why := range map[string]string{"usr_off": "desativado", "usr_outra": "de outra escola", "usr_coord": "não é professor", "usr_nada": "não existe"} {
		if code := assign(admin, teacher, "Artes"); code != http.StatusUnprocessableEntity {
			t.Fatalf("vincular professor %s = %d, quer 422", why, code)
		}
	}
	if code := assign(admin, "usr_beto", "Matemática"); code != http.StatusOK {
		t.Fatalf("administração vinculando o Beto = %d", code)
	}
	if code := assign(admin, "usr_ana", "matemática"); code != http.StatusConflict {
		t.Fatalf("disciplina repetida = %d, quer 409", code)
	}

	// Agora compartilhada: nenhum professor edita nem matricula sozinho.
	if p := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["permissions"].(map[string]any); p["edit"] != false || p["enroll"] != false {
		t.Fatalf("permissões da Ana em turma compartilhada = %v", p)
	}
	if rec := a.do(http.MethodPatch, "/v1/classes/"+classID, map[string]any{"name": "7º A (manhã)"}); rec.Code != http.StatusForbidden {
		t.Fatalf("Ana renomeando turma compartilhada = %d, quer 403", rec.Code)
	}
	if rec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Bia"}); rec.Code != http.StatusForbidden {
		t.Fatalf("Ana matriculando em turma compartilhada = %d, quer 403", rec.Code)
	}
	// Coordenação continua matriculando; administração edita.
	if rec := a.doAs(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Bia"}, coordHeaders()); rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("coordenação matriculando = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPatch, "/v1/classes/"+classID, map[string]any{"name": "7º A (manhã)"}, admin); rec.Code != http.StatusOK {
		t.Fatalf("administração renomeando a turma = %d %s", rec.Code, rec.Body)
	}
	// Troca e remoção de professor.
	if rec := a.doAs(http.MethodPut, "/v1/classes/"+classID+"/teachers", map[string]any{"subject": "Matemática", "teacher_id": "usr_ana"}, admin); rec.Code != http.StatusOK {
		t.Fatalf("trocar professor = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodDelete, "/v1/classes/"+classID+"/teachers?subject=Matem%C3%A1tica", nil, admin); rec.Code != http.StatusOK {
		t.Fatalf("tirar disciplina = %d %s", rec.Code, rec.Body)
	}
	if got := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil)); got["subject"] != "Ciências" || got["permissions"].(map[string]any)["edit"] != true {
		t.Fatalf("de volta a uma disciplina = %v / %v", got["subject"], got["permissions"])
	}

	// Lista de professores para a tela: administração e coordenação.
	items := decode(t, a.doAs(http.MethodGet, "/v1/school/teachers", nil, admin))["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["name"] != "Prof. Ana" || items[1].(map[string]any)["name"] != "Prof. Beto" {
		t.Fatalf("professores ativos da escola = %v", items)
	}
	if rec := a.do(http.MethodGet, "/v1/school/teachers", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professor lendo a lista = %d, quer 403", rec.Code)
	}
}
