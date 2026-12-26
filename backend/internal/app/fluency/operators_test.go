package fluency_test

import (
	"context"
	"testing"

	app "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type stubUsers struct{ list []*identity.User }

func (s stubUsers) ListUsersByTenant(context.Context, string) ([]*identity.User, error) {
	return s.list, nil
}

func TestOperatorsFromKeepsSchoolOperation(t *testing.T) {
	ops := app.OperatorsFrom(stubUsers{list: []*identity.User{
		{ID: "usr_admin", Role: lessonplan.RoleAdmin},
		{ID: "usr_dir", Role: lessonplan.RoleDirector},
		{ID: "usr_prof", Role: lessonplan.RoleProfessor},
		{ID: "usr_al", Role: lessonplan.RoleStudent},
	}})
	ids, err := ops.SchoolOperators(context.Background(), "sch_a")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "usr_admin" || ids[1] != "usr_dir" {
		t.Fatalf("operação da escola = %v", ids)
	}
}
