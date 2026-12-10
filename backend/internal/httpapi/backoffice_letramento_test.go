package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// A equipe Didax define o limite do contrato e também escolhe os
// professores; tudo vai para a auditoria do backoffice.
func TestBackofficeLetramento(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	ctx := context.Background()
	sc, _ := school.New("sch_l1", "Escola Letramento", time.Now())
	sc.Modules = school.WithFluency([]school.Module{})
	if err := h.repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"usr_p1", "usr_p2"} {
		u := domainid.User{ID: id, Name: id, Email: id + "@escola.com", Role: lessonplan.RoleProfessor, TenantID: sc.ID, Status: domainid.StatusActive}
		if err := h.repo.InsertUser(ctx, &u); err != nil {
			t.Fatal(err)
		}
	}
	base := "/v1/backoffice/schools/" + sc.ID + "/letramento"
	rec := doJSON(h.handler, http.MethodGet, base, nil, nil, op)
	if m := decodeMap(t, rec); rec.Code != http.StatusOK || m["limit"].(float64) != 0 || m["enabled"] != true {
		t.Fatalf("quadro = %d %v", rec.Code, m)
	}
	if rec = doJSON(h.handler, http.MethodPatch, base+"/limit", map[string]any{"fluency_limit": 1}, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("limite = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPut, base+"/teachers", map[string]any{"teacher_ids": []string{"usr_p2"}}, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["chosen"].(float64) != 1 {
		t.Fatalf("escolher = %d %s", rec.Code, rec.Body)
	}
	got, _ := h.repo.FindSchool(ctx, sc.ID)
	if !got.FluencyAllowed("usr_p2") || got.FluencyAllowed("usr_p1") {
		t.Fatalf("lista gravada = %v", got.FluencyTeachers)
	}
	// Token de escola não entra.
	if rec = doJSON(h.handler, http.MethodPatch, base+"/limit", map[string]any{"fluency_limit": 50}, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de escola muda o limite = %d", rec.Code)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, op)
	seen := map[string]bool{}
	for _, e := range decodeMap(t, rec)["items"].([]any) {
		seen[e.(map[string]any)["action"].(string)] = true
	}
	if !seen["letramento.limite"] || !seen["letramento.professores"] {
		t.Fatalf("auditoria = %v", seen)
	}
}
