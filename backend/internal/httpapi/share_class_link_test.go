package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// SPEC-025 TU-07: o plano compartilhado com a turma alcança o professor
// vinculado a ela, mesmo com o token sem a turma; quem só diz ter a turma no
// token, sem o vínculo, não alcança.
func TestShareWithClassFollowsTeacherLink(t *testing.T) {
	a := newAPI(t)
	prof := func(id, classes string) map[string]string {
		return map[string]string{httpapi.HeaderUser: id, httpapi.HeaderName: id, httpapi.HeaderRole: "professor",
			httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: classes}
	}
	rec := a.doAs(http.MethodPost, "/v1/classes", map[string]any{"name": "8º B", "grade": "8º ano", "subject": "Geografia"}, prof("usr_bruno", ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("turma = %d %s", rec.Code, rec.Body)
	}
	classID := decode(t, rec)["id"].(string)
	p := a.createPlan()
	if rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/shares",
		map[string]any{"target": "class", "target_id": classID, "access": "view"}); rec.Code != http.StatusCreated {
		t.Fatalf("compartilhar = %d %s", rec.Code, rec.Body)
	}
	path := "/v1/lesson-plans/" + p["id"].(string)
	if rec := a.doAs(http.MethodGet, path, nil, prof("usr_bruno", "")); rec.Code != http.StatusOK {
		t.Fatalf("professor da turma, token sem a turma = %d; quer 200", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, path, nil, prof("usr_carla", classID)); rec.Code == http.StatusOK {
		t.Fatal("professor fora da turma, com a turma no token, abriu o plano")
	}
}
