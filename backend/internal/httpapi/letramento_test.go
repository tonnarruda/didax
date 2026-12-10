package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appletramento "github.com/tonnarruda/didax/backend/internal/app/letramento"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func letramentoAs(role, user string) map[string]string {
	return map[string]string{httpapi.HeaderUser: user, httpapi.HeaderName: user, httpapi.HeaderRole: role, httpapi.HeaderTenant: "sch_a"}
}

// Letramento por professor: sem limite todos criam; com limite, só os
// escolhidos pela direção ou coordenação. Professor não escolhe; aluno segue
// respondendo as tarefas publicadas.
func TestLetramentoPorProfessor(t *testing.T) {
	var repo *memrepo.Repo
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		repo = r
		svc := appletramento.New(r, r, r, clock)
		deps.Letramento = svc
		deps.Fluency.WithLetramento(svc)
	})
	ctx := context.Background()
	sc, _ := school.New("sch_a", "Escola A", time.Now())
	sc.Modules = school.WithFluency([]school.Module{})
	if err := repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	for _, u := range []domainid.User{
		{ID: "usr_ana", Name: "Ana (Português)", Email: "ana@escola.com", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusActive},
		{ID: "usr_bia", Name: "Bia (Matemática)", Email: "bia@escola.com", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusActive},
	} {
		u := u
		if err := repo.InsertUser(ctx, &u); err != nil {
			t.Fatal(err)
		}
	}
	task := map[string]any{"title": "Ditado", "subject": "Língua Portuguesa", "grade": "9º ano", "modality": "dictation", "words": []string{"casa", "bola", "sol"}}
	ana, bia := letramentoAs("professor", "usr_ana"), letramentoAs("professor", "usr_bia")
	coord, dir := letramentoAs("coordenador", "usr_coord"), letramentoAs("diretor", "usr_dir")

	// Sem limite: como antes, todo professor cria.
	if rec := a.doAs(http.MethodPost, "/v1/fluency-tasks", task, bia); rec.Code != http.StatusCreated {
		t.Fatalf("sem limite, Bia = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPut, "/v1/fluency/teachers", map[string]any{"teacher_ids": []string{"usr_ana"}}, coord); rec.Code != http.StatusConflict {
		t.Fatalf("escolher sem limite = %d %s", rec.Code, rec.Body)
	}

	// O contrato cobre 1 professor; ninguém escolhido ainda.
	sc, _ = repo.FindSchool(ctx, "sch_a")
	_ = sc.SetFluencyLimit(1)
	_ = repo.UpdateSchool(ctx, sc)
	rec := a.doAs(http.MethodGet, "/v1/fluency/access", nil, ana)
	if m := decode(t, rec); m["restricted"] != true || m["allowed"] != false {
		t.Fatalf("acesso da Ana antes da escolha = %v", m)
	}
	if rec := a.doAs(http.MethodPost, "/v1/fluency-tasks", task, ana); rec.Code != http.StatusForbidden {
		t.Fatalf("Ana sem escolha = %d", rec.Code)
	}

	// Professor não escolhe; a coordenação vê a lista com a sugestão.
	if rec := a.doAs(http.MethodGet, "/v1/fluency/teachers", nil, ana); rec.Code != http.StatusForbidden {
		t.Fatalf("professor lista = %d", rec.Code)
	}
	if rec := a.doAs(http.MethodPut, "/v1/fluency/teachers", map[string]any{"teacher_ids": []string{"usr_ana"}}, ana); rec.Code != http.StatusForbidden {
		t.Fatalf("professor escolhe = %d", rec.Code)
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/teachers", nil, coord)
	if rec.Code != http.StatusOK || len(decode(t, rec)["teachers"].([]any)) != 2 {
		t.Fatalf("coordenação lista = %d %s", rec.Code, rec.Body)
	}

	// Dois para um lugar: recusado. A direção escolhe a Ana.
	if rec := a.doAs(http.MethodPut, "/v1/fluency/teachers", map[string]any{"teacher_ids": []string{"usr_ana", "usr_bia"}}, dir); rec.Code == http.StatusOK {
		t.Fatal("2 professores num limite de 1")
	}
	if rec := a.doAs(http.MethodPut, "/v1/fluency/teachers", map[string]any{"teacher_ids": []string{"usr_xyz"}}, dir); rec.Code == http.StatusOK {
		t.Fatal("professor de fora aceito")
	}
	rec = a.doAs(http.MethodPut, "/v1/fluency/teachers", map[string]any{"teacher_ids": []string{"usr_ana"}}, dir)
	if rec.Code != http.StatusOK || decode(t, rec)["chosen"].(float64) != 1 {
		t.Fatalf("direção escolhe = %d %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency-tasks", task, ana)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Ana escolhida = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPost, "/v1/fluency-tasks/"+decode(t, rec)["id"].(string)+"/publish", nil, ana); rec.Code != http.StatusOK {
		t.Fatalf("Ana publica = %d %s", rec.Code, rec.Body)
	}
	if rec := a.doAs(http.MethodPost, "/v1/fluency-tasks", task, bia); rec.Code != http.StatusForbidden {
		t.Fatalf("Bia fora da escolha = %d", rec.Code)
	}
	// Bia continua vendo a tarefa que criou antes do limite.
	rec = a.doAs(http.MethodGet, "/v1/fluency-tasks", nil, bia)
	if rec.Code != http.StatusOK || len(decode(t, rec)["items"].([]any)) == 0 {
		t.Fatalf("Bia perde as tarefas antigas: %d %s", rec.Code, rec.Body)
	}
	// Coordenação e direção só consultam: o acesso delas não é limitado.
	if m := decode(t, a.doAs(http.MethodGet, "/v1/fluency/access", nil, coord)); m["allowed"] != true {
		t.Fatalf("coordenação = %v", m)
	}
}
