package mongo_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

// F2-06: a lista de alunos da atividade direcionada sobrevive ao banco, e a
// ausência dela continua sendo a turma inteira.
func TestTargetedStudentIDsRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	for _, a := range []*assessment.Assessment{
		{ID: "asm_t", TenantID: tenant, OwnerID: "u", Title: "Recuperação", ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s1", "s2"}, Status: assessment.StatusDraft, CreatedAt: t0, UpdatedAt: t0},
		{ID: "asm_all", TenantID: tenant, OwnerID: "u", Title: "Prova", ClassIDs: []string{"cls_7a"}, Status: assessment.StatusDraft, CreatedAt: t0, UpdatedAt: t0},
	} {
		if err := repo.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindAssessmentByID(ctx, tenant, "asm_t")
	if err != nil || len(got.StudentIDs) != 2 || !got.VisibleTo("s2") || got.VisibleTo("s3") {
		t.Fatalf("direcionada = %+v, %v", got.StudentIDs, err)
	}
	all, err := repo.FindAssessmentByID(ctx, tenant, "asm_all")
	if err != nil || all.Targeted() || !all.VisibleTo("s3") {
		t.Fatalf("turma inteira = %+v, %v", all.StudentIDs, err)
	}
	m := &material.Material{ID: "mat_t", TenantID: tenant, OwnerID: "u", Title: "Lista", Type: material.TypeWorksheet, ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s1"}, Status: material.StatusDraft, CreatedAt: t0, UpdatedAt: t0}
	if err := repo.InsertMaterial(ctx, m); err != nil {
		t.Fatal(err)
	}
	gm, err := repo.FindMaterialByID(ctx, tenant, "mat_t")
	if err != nil || len(gm.StudentIDs) != 1 || gm.VisibleTo("s2") {
		t.Fatalf("material = %+v, %v", gm.StudentIDs, err)
	}
}
