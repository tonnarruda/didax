package mongo_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
)

// F2-07: a foto do diagnóstico da recuperação sobrevive ao banco inteira, e
// a avaliação comum continua sem ela.
func TestRecoverySnapshotRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	rec := &assessment.Recovery{
		ClassID: "cls_7a", Subject: "Ciências", Period: "2026-4", SkillCodes: []string{"EF07CI02"},
		Students: []assessment.RecoveryStudent{
			{StudentID: "s1", SkillCode: "EF07CI02", Status: diagnosis.StatusDifficulty, Confidence: diagnosis.ConfidenceHigh, Percent: 12.5, Questions: 6, Assessments: 3},
			{StudentID: "s2", SkillCode: "EF07CI02", Status: diagnosis.StatusHypothesis, Confidence: diagnosis.ConfidenceMedium, Percent: 55.6, Questions: 4, Assessments: 2},
		},
		Criteria:    diagnosis.Criteria{MinQuestions: 3, MinAssessments: 2, DifficultyBelow: 45, HypothesisBelow: 65, HighQuestions: 6, HighAssessments: 3},
		DiagnosedAt: t0,
	}
	for _, a := range []*assessment.Assessment{
		{ID: "asm_rec", TenantID: tenant, OwnerID: "u", Title: "Recuperação · EF07CI02", ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s1", "s2"}, Status: assessment.StatusDraft, Recovery: rec, CreatedAt: t0, UpdatedAt: t0},
		{ID: "asm_plain", TenantID: tenant, OwnerID: "u", Title: "Prova", ClassIDs: []string{"cls_7a"}, Status: assessment.StatusDraft, CreatedAt: t0, UpdatedAt: t0},
	} {
		if err := repo.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindAssessmentByID(ctx, tenant, "asm_rec")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Recovery, rec) {
		t.Fatalf("foto =\n %+v\nquer\n %+v", got.Recovery, rec)
	}
	// Editar a atividade (título) não mexe na foto.
	got.Title = "Recuperação de calor"
	if err := repo.UpdateAssessment(ctx, got); err != nil {
		t.Fatal(err)
	}
	again, err := repo.FindAssessmentByID(ctx, tenant, "asm_rec")
	if err != nil || !reflect.DeepEqual(again.Recovery, rec) {
		t.Fatalf("depois de editar = %+v, %v", again.Recovery, err)
	}
	plain, err := repo.FindAssessmentByID(ctx, tenant, "asm_plain")
	if err != nil || plain.Recovery != nil || plain.IsRecovery() {
		t.Fatalf("avaliação comum = %+v, %v", plain.Recovery, err)
	}
}
