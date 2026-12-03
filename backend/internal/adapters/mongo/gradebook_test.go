package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestFechamentoEFoto(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if _, err := repo.GetClosure(ctx, tenant, "cls", "", "2026-4"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("sem fechamento: %v", err)
	}
	c := &gradebook.Closure{TenantID: tenant, ClassID: "cls", PeriodID: "2026-4", Status: gradebook.StatusOpen}
	if err := c.Close("p", "Prof", t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertClosure(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := c.ReopenPeriod("co", "Coord", "Motivo suficiente", t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertClosure(ctx, c); err != nil {
		t.Fatalf("regravar: %v", err)
	}
	got, err := repo.GetClosure(ctx, tenant, "cls", "", "2026-4")
	if err != nil || got.IsClosed() || got.Version != 1 || len(got.Reopens) != 1 || got.Reopens[0].Reason != "Motivo suficiente" {
		t.Fatalf("closure = %+v, %v", got, err)
	}
	list, err := repo.ListClosures(ctx, tenant, []string{"cls", "outra"})
	if err != nil || len(list) != 1 {
		t.Fatalf("ListClosures = %d, %v", len(list), err)
	}
	avg, score := 7.5, 8.0
	err = repo.InsertResults(ctx, []gradebook.StudentResult{
		{TenantID: tenant, ClassID: "cls", PeriodID: "2026-4", StudentID: "stu", StudentName: "Ana", Average: &avg, Present: 9, Sessions: 10, Version: 1, ClosedAt: t0,
			Items: []gradebook.ResultItem{{AssessmentID: "a", Title: "Prova", Kind: "prova", Counts: true, Weight: 10, Score: &score}, {AssessmentID: "b", Title: "Simulado", Kind: "simulado"}}},
		{TenantID: tenant, ClassID: "cls", PeriodID: "2026-4", StudentID: "outro", Version: 1, ClosedAt: t0},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := repo.ListStudentResults(ctx, tenant, "stu")
	if err != nil || len(res) != 1 || *res[0].Average != 7.5 || len(res[0].Items) != 2 || *res[0].Items[0].Score != 8 || res[0].Items[1].Score != nil {
		t.Fatalf("resultados = %+v, %v", res, err)
	}
}
