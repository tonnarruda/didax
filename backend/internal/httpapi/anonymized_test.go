package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Decisão de 2026-12-04: a turma diz quem foi anonimizado, para as telas o
// tirarem das listas de ação (destinatários, intervenção).
func TestClassMarksAnonymizedStudent(t *testing.T) {
	var repo *memrepo.Repo
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, _ *sys.FixedClock, _ *httpapi.Deps) { repo = r })
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Lucas"})
	a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Marina"})
	c, err := repo.FindClassByID(context.Background(), "sch_a", classID)
	if err != nil {
		t.Fatal(err)
	}
	c.Students[0].Name = "Aluno removido 7F3A"
	if err := repo.UpdateClass(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	got := decode(t, a.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)
	marks := map[string]any{}
	for _, s := range got {
		m := s.(map[string]any)
		marks[m["name"].(string)] = m["anonymized"]
	}
	if marks["Aluno removido 7F3A"] != true || marks["Marina"] != nil {
		t.Fatalf("marcas = %v", marks)
	}
}
