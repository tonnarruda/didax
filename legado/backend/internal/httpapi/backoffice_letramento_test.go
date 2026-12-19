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

// SPEC-023 D-07: a equipe Didax liga a Produção Textual escola por escola, e
// só com o Letramento contratado. A troca vai para a auditoria.
func TestBackofficeLiteracyWritingFlag(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	ctx := context.Background()
	with, _ := school.New("sch_w1", "Com Letramento", time.Now())
	with.Modules = school.WithFluency([]school.Module{})
	without, _ := school.New("sch_w2", "Sem Letramento", time.Now())
	without.Modules = []school.Module{}
	for _, sc := range []*school.School{with, without} {
		if err := h.repo.InsertSchool(ctx, sc); err != nil {
			t.Fatal(err)
		}
	}
	url := func(id string) string { return "/v1/backoffice/schools/" + id + "/letramento/writing" }

	rec := doJSON(h.handler, http.MethodPatch, url(with.ID), map[string]any{"enabled": true}, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["writing_enabled"] != true {
		t.Fatalf("ligar com contrato = %d %s", rec.Code, rec.Body)
	}
	if got, _ := h.repo.FindSchool(ctx, with.ID); !got.LiteracyWritingOn() {
		t.Fatal("flag não foi gravada")
	}
	if rec = doJSON(h.handler, http.MethodPatch, url(without.ID), map[string]any{"enabled": true}, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ligar sem contrato = %d %s, quer 422", rec.Code, rec.Body)
	}
	if rec = doJSON(h.handler, http.MethodPatch, url(with.ID), map[string]any{}, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem o campo enabled = %d, quer 422", rec.Code)
	}
	if rec = doJSON(h.handler, http.MethodPatch, url(with.ID), map[string]any{"enabled": false}, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de escola mexe na flag = %d", rec.Code)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, op)
	seen := false
	for _, e := range decodeMap(t, rec)["items"].([]any) {
		if e.(map[string]any)["action"] == "letramento.producao_textual" {
			seen = true
		}
	}
	if !seen {
		t.Fatal("a troca da flag não foi para a auditoria")
	}
}

// SPEC-023 OB-03: concordância professor × IA por escola, só para operador.
func TestBackofficeLiteracyAgreement(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	sc, _ := school.New("sch_ag", "Escola", time.Now())
	if err := h.repo.InsertSchool(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	url := "/v1/backoffice/schools/sch_ag/letramento/agreement"
	rec := doJSON(h.handler, http.MethodGet, url, nil, nil, op)
	if m := decodeMap(t, rec); rec.Code != http.StatusOK || m["results"].(float64) != 0 || m["rate"].(float64) != 0 {
		t.Fatalf("sem correções = %d %s", rec.Code, rec.Body)
	}
	if rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/nao_existe/letramento/agreement", nil, nil, op); rec.Code != http.StatusNotFound {
		t.Fatalf("escola inexistente = %d", rec.Code)
	}
	if rec = doJSON(h.handler, http.MethodGet, url, nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de escola = %d", rec.Code)
	}
}
