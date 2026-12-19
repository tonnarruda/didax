package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
)

// F2-05: ida e volta, ordem (mais nova primeiro), recorte por turma e aluno,
// e isolamento entre escolas.
func TestObservationsRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	prof := lessonplan.Actor{UserID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: tenant}
	add := func(id, class, student, text string, at time.Time) *observation.Observation {
		o, err := observation.New(id, tenant, class, student, prof, text, "ef07ci02", at)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertObservation(ctx, o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	first := add("obs_1", "cls_7a", "s1", "primeira", t0)
	add("obs_2", "cls_7a", "s1", "segunda", t0.Add(time.Hour))
	add("obs_3", "cls_7a", "s2", "de outro aluno", t0)
	add("obs_4", "cls_7b", "s1", "de outra turma", t0)
	list, err := repo.ListObservations(ctx, tenant, "cls_7a", "s1")
	if err != nil || len(list) != 2 || list[0].Text != "segunda" || list[1].SkillCode != "EF07CI02" || list[1].AuthorName != "Prof. Ana" {
		t.Fatalf("lista = %+v, %v", list, err)
	}
	if err := first.Edit("primeira, revisada", "", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateObservation(ctx, first); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindObservationByID(ctx, tenant, "obs_1")
	if err != nil || got.Text != "primeira, revisada" || got.SkillCode != "" || !got.CreatedAt.Equal(t0) {
		t.Fatalf("depois de editar = %+v, %v", got, err)
	}
	if _, err := repo.FindObservationByID(ctx, "sch_outra", "obs_1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola: %v", err)
	}
	if err := repo.DeleteObservation(ctx, tenant, "obs_1"); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteObservation(ctx, tenant, "obs_1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("apagar de novo: %v", err)
	}
}
