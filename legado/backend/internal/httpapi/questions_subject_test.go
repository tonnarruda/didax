package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func teacherAs(id, name string) map[string]string {
	return map[string]string{httpapi.HeaderUser: id, httpapi.HeaderName: name, httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}
}

// Banco por disciplina: quem dá Português vê as questões de Português da
// escola ("Língua Portuguesa" conta como Português), sem poder editar nem
// excluir as dos colegas; quem não dá a disciplina não vê.
func TestQuestionBankBySubject(t *testing.T) {
	var repo *memrepo.Repo
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, _ *sys.FixedClock, deps *httpapi.Deps) {
		repo = r
		deps.Questions.WithSubjectSharing(r, r)
		deps.Quizzes.WithQuestionAccess(deps.Questions)
	})
	_ = repo.InsertUser(context.Background(), &domainid.User{ID: "usr_ana", Name: "Prof. Ana", Email: "ana@x.com", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusActive})
	ana, igor, bia := teacherAs("usr_ana", "Prof. Ana"), teacherAs("usr_igor", "Igor"), teacherAs("usr_bia", "Bia")
	for _, c := range []struct {
		who     map[string]string
		subject string
	}{{ana, "Língua Portuguesa"}, {igor, "Português"}, {bia, "Matemática"}} {
		if rec := a.doAs(http.MethodPost, "/v1/classes", map[string]any{"name": "Turma " + c.subject, "subject": c.subject, "grade": "1º ano"}, c.who); rec.Code != http.StatusCreated {
			t.Fatalf("turma = %d %s", rec.Code, rec.Body)
		}
	}
	rec := a.doAs(http.MethodPost, "/v1/questions", map[string]any{
		"prompt": "A PALAVRA ABELHA COMEÇA COM QUAL LETRA?", "type": "mcq", "choices": []string{"A", "E"}, "answer": "A",
		"difficulty": "easy", "subject": "Língua Portuguesa", "grade": "1º ano",
	}, ana)
	if rec.Code != http.StatusCreated {
		t.Fatalf("questão = %d %s", rec.Code, rec.Body)
	}
	qid := decode(t, rec)["id"].(string)

	// Igor (Português) vê a questão da Ana, como de outra pessoa.
	items := decode(t, a.doAs(http.MethodGet, "/v1/questions", nil, igor))["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("Igor vê %d questões", len(items))
	}
	got := items[0].(map[string]any)
	if got["mine"] != false || got["owner_name"] != "Prof. Ana" {
		t.Fatalf("questão do Igor = %v", got)
	}
	if rec := a.doAs(http.MethodGet, "/v1/questions/"+qid, nil, igor); rec.Code != http.StatusOK {
		t.Fatalf("Igor abre = %d", rec.Code)
	}
	// Mas não edita nem exclui.
	if rec := a.doAs(http.MethodPatch, "/v1/questions/"+qid, map[string]any{"prompt": "mudei"}, igor); rec.Code != http.StatusForbidden {
		t.Fatalf("Igor edita = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodDelete, "/v1/questions/"+qid, nil, igor); rec.Code != http.StatusForbidden {
		t.Fatalf("Igor exclui = %d", rec.Code)
	}
	// Bia (Matemática) não vê, nem pelo ID.
	if items := decode(t, a.doAs(http.MethodGet, "/v1/questions", nil, bia))["items"].([]any); len(items) != 0 {
		t.Fatalf("Bia vê %d", len(items))
	}
	if rec := a.doAs(http.MethodGet, "/v1/questions/"+qid, nil, bia); rec.Code != http.StatusNotFound {
		t.Fatalf("Bia abre = %d", rec.Code)
	}
	// A dona continua vendo como dela.
	mine := decode(t, a.doAs(http.MethodGet, "/v1/questions", nil, ana))["items"].([]any)
	if len(mine) != 1 || mine[0].(map[string]any)["mine"] != true {
		t.Fatalf("Ana = %v", mine)
	}
	// Igor importa a questão da Ana num quiz dele.
	quiz := decode(t, a.doAs(http.MethodPost, "/v1/quizzes", map[string]any{"title": "Do Igor"}, igor))
	rec = a.doAs(http.MethodPost, "/v1/quizzes/"+quiz["id"].(string)+"/import-questions", map[string]any{"expected_version": quiz["version"], "question_ids": []string{qid}}, igor)
	if rec.Code != http.StatusOK {
		t.Fatalf("Igor importa no quiz = %d %s", rec.Code, rec.Body)
	}
	quiz = decode(t, a.doAs(http.MethodPost, "/v1/quizzes", map[string]any{"title": "Da Bia"}, bia))
	if rec := a.doAs(http.MethodPost, "/v1/quizzes/"+quiz["id"].(string)+"/import-questions", map[string]any{"expected_version": quiz["version"], "question_ids": []string{qid}}, bia); rec.Code != http.StatusNotFound {
		t.Fatalf("Bia importa = %d", rec.Code)
	}
}
