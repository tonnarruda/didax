package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-02: o segundo professor da turma vê, abre e faz chamada; quem não tem
// vínculo não vê; a turma devolve as disciplinas e os vínculos.
func TestClassWithTwoTeachers(t *testing.T) {
	var repo *memrepo.Repo
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, _ *sys.FixedClock, _ *httpapi.Deps) { repo = r })
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"})

	// Vínculo do segundo professor direto no repositório: a tela de vínculos é a parte 3.
	c, err := repo.FindClassByID(context.Background(), "sch_a", classID)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Assign("usr_beto", "Matemática", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateClass(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	beto := map[string]string{httpapi.HeaderUser: "usr_beto", httpapi.HeaderName: "Prof. Beto", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
	caio := map[string]string{httpapi.HeaderUser: "usr_caio", httpapi.HeaderName: "Prof. Caio", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}

	list := decode(t, a.doAs(http.MethodGet, "/v1/classes", nil, beto))["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != classID {
		t.Fatalf("turmas do Beto = %v", list)
	}
	got := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, beto))
	if got["subject"] != "Ciências, Matemática" || len(got["teachers"].([]any)) != 2 || len(got["subjects"].([]any)) != 2 {
		t.Fatalf("turma = %v", got)
	}
	// my_subjects: cada professor escolhe só a sua disciplina ao criar plano,
	// avaliação ou material; a administração, todas. Antes as telas usavam o
	// rótulo juntado e a disciplina escolhida não casava com a turma.
	mine := func(h map[string]string) string {
		var out []string
		for _, s := range decode(t, a.doAs(http.MethodGet, "/v1/classes", nil, h))["items"].([]any)[0].(map[string]any)["my_subjects"].([]any) {
			out = append(out, s.(string))
		}
		return strings.Join(out, "|")
	}
	if got := mine(beto); got != "Matemática" {
		t.Fatalf("my_subjects do Beto = %q", got)
	}
	if got := mine(anaHeaders()); got != "Ciências" {
		t.Fatalf("my_subjects da Ana = %q", got)
	}
	if got := mine(adminHeaders()); got != "Ciências|Matemática" {
		t.Fatalf("my_subjects da administração = %q", got)
	}
	lucas := got["students"].([]any)[0].(map[string]any)["id"].(string)
	if rec := a.doAs(http.MethodPut, "/v1/classes/"+classID+"/attendance", map[string]any{"date": "2026-05-19",
		"marks": []map[string]any{{"student_id": lucas, "present": true}}}, beto); rec.Code != http.StatusOK {
		t.Fatalf("chamada do segundo professor = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, caio); rec.Code != http.StatusNotFound {
		t.Fatalf("professor sem vínculo abrindo a turma = %d, quer 404", rec.Code)
	}
	if list := decode(t, a.doAs(http.MethodGet, "/v1/classes", nil, caio))["items"].([]any); len(list) != 0 {
		t.Fatalf("turmas do Caio = %v", list)
	}
	// Turma compartilhada: nenhum dos professores exclui sozinho.
	if rec := a.doAs(http.MethodDelete, "/v1/classes/"+classID, nil, beto); rec.Code != http.StatusForbidden {
		t.Fatalf("Beto excluindo turma compartilhada = %d, quer 403", rec.Code)
	}
	if rec := a.do(http.MethodDelete, "/v1/classes/"+classID, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("Ana excluindo turma compartilhada = %d, quer 403", rec.Code)
	}
	// Turma compartilhada: o professor não renomeia a disciplina pela turma;
	// a administração renomeia pelo vínculo (parte 3).
	if rec := a.doAs(http.MethodPatch, "/v1/classes/"+classID, map[string]any{"subject": "Álgebra"}, beto); rec.Code != http.StatusForbidden {
		t.Fatalf("Beto editando turma compartilhada = %d, quer 403", rec.Code)
	}
	if rec := a.doAs(http.MethodPut, "/v1/classes/"+classID+"/teachers", map[string]any{"subject": "Matemática", "teacher_id": "usr_beto", "new_subject": "Álgebra"}, adminHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("administração renomeando a disciplina = %d %s", rec.Code, rec.Body)
	}
	if got := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil)); got["subject"] != "Ciências, Álgebra" {
		t.Fatalf("depois da troca = %v", got["subject"])
	}
	// A chamada que o Beto fez em Matemática seguiu para Álgebra (parte 2).
	if items := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID+"/attendance?subject=Álgebra", nil, beto))["items"].([]any); len(items) != 1 {
		t.Fatalf("chamada depois de renomear a disciplina = %v", items)
	}
}
