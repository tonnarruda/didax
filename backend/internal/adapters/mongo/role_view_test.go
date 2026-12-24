package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// O filtro do Mongo concorda com Plan.Can: o papel de professor (admin) lista
// os planos de todos; o professor, só os dele.
func TestRoleViewListsEveryPlanMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	prof := func(id string) lessonplan.Actor {
		return lessonplan.Actor{UserID: id, Name: id, Role: lessonplan.RoleProfessor, TenantID: tenant}
	}
	for _, id := range []string{"usr_ana", "usr_beto"} {
		p, err := lessonplan.NewPlan("lpl_"+id, prof(id), lessonplan.OriginManual, lessonplan.Info{Title: id}, lessonplan.Content{}, time.Now().UTC())
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	other := prof(lessonplan.RoleViewID(lessonplan.RoleProfessor, "outra"))
	other.TenantID = "outra"
	for _, c := range []struct {
		actor lessonplan.Actor
		want  int
	}{{prof("usr_ana"), 1}, {prof(lessonplan.RoleViewID(lessonplan.RoleProfessor, tenant)), 2}, {other, 0}} {
		page, err := repo.List(ctx, c.actor, lessonplan.Query{}.Normalize())
		if err != nil || len(page.Items) != c.want {
			t.Errorf("%s = %d, quer %d (%v)", c.actor.UserID, len(page.Items), c.want, err)
		}
	}
}
