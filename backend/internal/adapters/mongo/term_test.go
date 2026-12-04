package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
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

// F2-02: ano letivo gravado antes dos critérios do diagnóstico lê o padrão;
// critérios ajustados voltam iguais.
func TestTermDiagnosisCriteria(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	old := term.Default(tenant, 2026)
	old.Diagnosis = diagnosis.Criteria{} // como os registros anteriores
	if err := repo.UpsertTerm(ctx, old); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetTerm(ctx, tenant, 2026)
	if err != nil || got.Diagnosis != diagnosis.DefaultCriteria() {
		t.Fatalf("sem critérios gravados = %+v, %v", got.Diagnosis, err)
	}
	custom := diagnosis.Criteria{MinQuestions: 4, MinAssessments: 3, DifficultyBelow: 45, HypothesisBelow: 65, HighQuestions: 9, HighAssessments: 4}
	got.Diagnosis = custom
	if err := repo.UpsertTerm(ctx, got); err != nil {
		t.Fatal(err)
	}
	if back, err := repo.GetTerm(ctx, tenant, 2026); err != nil || back.Diagnosis != custom {
		t.Fatalf("critérios relidos = %+v, %v", back.Diagnosis, err)
	}
}
