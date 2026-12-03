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
	if caio.Can(scoped, lessonplan.CapView) || !newPlan("y", "usr_ana", "y").Can(scoped, lessonplan.CapApprove) {
		t.Fatal("Plan.Can: fora do recorte não vê; dentro, aprova")
	}
}
