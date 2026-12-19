package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// F1-01b: a coordenação com turmas atribuídas lista só os planos dos
// professores delas, no Mongo e na memória (as duas têm que concordar).
func TestPlanListRespectsCoordinatorScope(t *testing.T) {
	ctx := context.Background()
	mongoRepo := setup(t)
	mem := memrepo.New()
	for _, p := range []*lessonplan.Plan{newPlan("pl_ana", "usr_ana", "Plano da Ana"), newPlan("pl_caio", "usr_caio", "Plano do Caio")} {
		p.AwaitingReview = true // rascunho não enviado a coordenação não vê
		if err := mongoRepo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
		if err := mem.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	scoped := lessonplan.Actor{UserID: "usr_coord", Name: "Coord.", Role: lessonplan.RoleCoordinator, TenantID: tenant,
		Scope: &lessonplan.ViewScope{Classes: map[string]bool{"cls_9a": true}, Teachers: map[string]bool{"usr_ana": true}}}
	open := scoped
	open.Scope = nil
	for name, repo := range map[string]interface {
		List(context.Context, lessonplan.Actor, lessonplan.Query) (*lessonplan.Page, error)
	}{"mongo": mongoRepo, "memória": mem} {
		page, err := repo.List(ctx, scoped, lessonplan.Query{}.Normalize())
		if err != nil || len(page.Items) != 1 || page.Items[0].ID != "pl_ana" {
			t.Fatalf("%s, com recorte: %+v, %v", name, page, err)
		}
		page, _ = repo.List(ctx, open, lessonplan.Query{}.Normalize())
		if len(page.Items) != 2 {
			t.Fatalf("%s, sem recorte: %d planos, quer 2", name, len(page.Items))
		}
	}
	caio := newPlan("x", "usr_caio", "x")
	ana := newPlan("y", "usr_ana", "y")
	ana.AwaitingReview = true
	if caio.Can(scoped, lessonplan.CapView) || !ana.Can(scoped, lessonplan.CapApprove) {
		t.Fatal("Plan.Can: fora do recorte não vê; dentro, aprova")
	}
}

// A regra "rascunho só aparece para a coordenação depois de enviado para
// aprovação" existe em duas formas: Plan.Can (Go) e listFilter (consulta
// Mongo). Vale para coordenação e direção. Não dá para fundir as duas sem paginar em memória, então este teste
// as amarra: para cada combinação de status e envio, Plan.Can, o Mongo e o
// memrepo têm que dar a mesma resposta, para a coordenação e para a direção.
func TestCoordinationDraftVisibilityMatchesCan(t *testing.T) {
	ctx := context.Background()
	mongoRepo := setup(t)
	mem := memrepo.New()

	type state struct {
		status   lessonplan.Status
		awaiting bool
	}
	states := map[string]state{
		"pl_rascunho":    {lessonplan.StatusDraft, false},
		"pl_aprovacao":   {lessonplan.StatusDraft, true},
		"pl_publicado":   {lessonplan.StatusPublished, false},
		"pl_arquivado":   {lessonplan.StatusArchived, false},
		"pl_lixeira":     {lessonplan.StatusTrashed, false},
		"pl_pub_marcado": {lessonplan.StatusPublished, true}, // marca velha não reabre nada
	}
	plans := map[string]*lessonplan.Plan{}
	for id, st := range states {
		p := newPlan(id, "usr_ana", id)
		p.Status, p.AwaitingReview = st.status, st.awaiting
		plans[id] = p
		if err := mongoRepo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
		if err := mem.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	all := lessonplan.Query{Statuses: []lessonplan.Status{
		lessonplan.StatusDraft, lessonplan.StatusPublished, lessonplan.StatusArchived, lessonplan.StatusTrashed,
	}}.Normalize()

	for _, role := range []lessonplan.Role{lessonplan.RoleCoordinator, lessonplan.RoleDirector} {
		actor := lessonplan.Actor{UserID: "usr_x", Name: "X", Role: role, TenantID: tenant}
		for name, repo := range map[string]interface {
			List(context.Context, lessonplan.Actor, lessonplan.Query) (*lessonplan.Page, error)
		}{"mongo": mongoRepo, "memória": mem} {
			page, err := repo.List(ctx, actor, all)
			if err != nil {
				t.Fatal(err)
			}
			listed := map[string]bool{}
			for _, p := range page.Items {
				listed[p.ID] = true
			}
			for id, p := range plans {
				if can := p.Can(actor, lessonplan.CapView); can != listed[id] {
					t.Errorf("%s/%s/%s: Plan.Can=%v, listado=%v", role, name, id, can, listed[id])
				}
			}
		}
	}

	coord := lessonplan.Actor{UserID: "usr_c", Name: "C", Role: lessonplan.RoleCoordinator, TenantID: tenant}
	if plans["pl_rascunho"].Can(coord, lessonplan.CapView) || !plans["pl_aprovacao"].Can(coord, lessonplan.CapApprove) {
		t.Fatal("coordenação: rascunho não enviado fica oculto; enviado, aprova")
	}
	dir := lessonplan.Actor{UserID: "usr_d", Name: "D", Role: lessonplan.RoleDirector, TenantID: tenant}
	admin := lessonplan.Actor{UserID: "usr_a", Name: "A", Role: lessonplan.RoleAdmin, TenantID: tenant}
	if plans["pl_rascunho"].Can(dir, lessonplan.CapView) || !plans["pl_aprovacao"].Can(dir, lessonplan.CapView) {
		t.Fatal("direção: rascunho não enviado fica oculto; enviado, lê")
	}
	if !plans["pl_rascunho"].Can(admin, lessonplan.CapView) {
		t.Fatal("administrador continua vendo tudo")
	}
}
