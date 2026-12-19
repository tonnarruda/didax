package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// O aluno não vê colegas de turma nem a frequência deles.
func TestAlunoNaoVeColegasNemFrequenciaDeles(t *testing.T) {
	a := newAPI(t)
	cls := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "6º A", "grade": "6º ano", "subject": "Geografia"}))
	classID := cls["id"].(string)
	for _, n := range []string{"Ana", "Bia", "Caio"} {
		a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": n})
	}
	sts := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)
	if len(sts) != 3 {
		t.Fatalf("professor vê %d alunos, quer 3", len(sts))
	}
	ana := sts[0].(map[string]any)["id"].(string)
	marks := []map[string]any{}
	for _, s := range sts {
		marks = append(marks, map[string]any{"student_id": s.(map[string]any)["id"], "present": false})
	}
	marks[0]["present"] = true
	a.do(http.MethodPut, "/v1/classes/"+classID+"/attendance", map[string]any{"date": "2026-05-12", "marks": marks})

	aluno := map[string]string{httpapi.HeaderUser: ana, httpapi.HeaderName: "Ana", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	list := decode(t, a.doAs(http.MethodGet, "/v1/classes", nil, aluno))["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("turmas do aluno = %d", len(list))
	}
	if got := list[0].(map[string]any)["students"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != ana {
		t.Fatalf("listagem expõe colegas: %v", got)
	}
	one := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID, nil, aluno))["students"].([]any)
	if len(one) != 1 || one[0].(map[string]any)["id"] != ana {
		t.Fatalf("detalhe expõe colegas: %v", one)
	}
	att := decode(t, a.doAs(http.MethodGet, "/v1/classes/"+classID+"/attendance", nil, aluno))["items"].([]any)
	if len(att) != 1 {
		t.Fatalf("chamadas = %d", len(att))
	}
	if m := att[0].(map[string]any)["marks"].([]any); len(m) != 1 || m[0].(map[string]any)["student_id"] != ana || m[0].(map[string]any)["present"] != true {
		t.Fatalf("frequência expõe colegas: %v", m)
	}
	// Professor continua vendo tudo.
	prof := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID+"/attendance", nil))["items"].([]any)
	if m := prof[0].(map[string]any)["marks"].([]any); len(m) != 3 {
		t.Fatalf("professor vê %d marcações, quer 3", len(m))
	}
}
