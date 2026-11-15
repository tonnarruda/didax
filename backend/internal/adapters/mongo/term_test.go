package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

func TestTermEPeriodoDaAvaliacao(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if _, err := repo.GetTerm(ctx, tenant, 2026); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("sem ano: quer not_found, veio %v", err)
	}
	want := term.Default(tenant, 2026)
	want.MinGrade = 7
	if err := repo.UpsertTerm(ctx, want); err != nil {
		t.Fatal(err)
	}
	want.MinAttendance = 80
	if err := repo.UpsertTerm(ctx, want); err != nil {
		t.Fatalf("regravar não pode bater no índice único: %v", err)
	}
	got, err := repo.GetTerm(ctx, tenant, 2026)
	if err != nil || !got.Custom || got.MinGrade != 7 || got.MinAttendance != 80 || len(got.Periods) != 4 || got.Periods[1].Start != "2026-04-16" {
		t.Fatalf("GetTerm = %+v, %v", got, err)
	}

	counts := true
	a := &assessment.Assessment{ID: "asm_p", TenantID: tenant, OwnerID: "u", Title: "Simulado", Status: assessment.StatusDraft,
		Kind: assessment.KindMock, CountsForGrade: &counts, PeriodID: "2026-3", CreatedAt: t0, UpdatedAt: t0}
	if err := repo.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	back, err := repo.FindAssessmentByID(ctx, tenant, "asm_p")
	if err != nil || back.PeriodID != "2026-3" || back.Kind != assessment.KindMock || back.CountsForGrade == nil || !*back.CountsForGrade {
		t.Fatalf("avaliação = %+v, %v", back, err)
	}
}
