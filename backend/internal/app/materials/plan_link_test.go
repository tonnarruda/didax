package materials_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func insertPlan(t *testing.T, repo *memrepo.Repo, id string, owner lessonplan.Actor, kind lessonplan.Kind) {
	t.Helper()
	p, err := lessonplan.NewPlan(id, owner, lessonplan.OriginManual, lessonplan.Info{Title: "Frações"}, lessonplan.Content{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p.Kind = kind
	if err := repo.Insert(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

// Um plano pode ter vários materiais; o filtro por plano devolve só os dele,
// e o professor associa e desassocia um material criado em Materiais.
func TestMaterialAssociadoAoPlano(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := materials.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}).WithPlans(repo)
	prof := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	insertPlan(t, repo, "plan_a", prof, lessonplan.KindLesson)

	fromPlan, err := svc.CreateFromHandoff(ctx, prof, materials.HandoffSeed{SourcePlanID: "plan_a", Title: "Slides"})
	if err != nil {
		t.Fatal(err)
	}
	manual, err := svc.Create(ctx, prof, material.Input{Title: "Ficha", Type: material.TypeWorksheet})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, prof, material.Input{Title: "Outro", Type: material.TypeOther}); err != nil {
		t.Fatal(err)
	}

	planID := "plan_a"
	linked, err := svc.Update(ctx, prof, manual.ID, material.Patch{SourcePlanID: &planID})
	if err != nil || linked.SourcePlanID != "plan_a" {
		t.Fatalf("associar = %+v, %v", linked, err)
	}
	got, err := svc.List(ctx, prof, materials.ListFilter{SourcePlanID: "plan_a"})
	if err != nil || len(got) != 2 {
		t.Fatalf("List(plan_a) = %d itens, %v; quero 2", len(got), err)
	}
	ids := map[string]bool{got[0].ID: true, got[1].ID: true}
	if !ids[fromPlan.ID] || !ids[manual.ID] {
		t.Fatalf("List(plan_a) devolveu %v", ids)
	}

	empty := ""
	if v, err := svc.Update(ctx, prof, manual.ID, material.Patch{SourcePlanID: &empty}); err != nil || v.SourcePlanID != "" {
		t.Fatalf("desassociar = %+v, %v", v, err)
	}
	if got, _ := svc.List(ctx, prof, materials.ListFilter{SourcePlanID: "plan_a"}); len(got) != 1 {
		t.Fatalf("depois de desassociar, List(plan_a) = %d; quero 1", len(got))
	}

	// Editar outro campo não mexe no vínculo.
	title := "Slides revisados"
	if v, err := svc.Update(ctx, prof, fromPlan.ID, material.Patch{Title: &title}); err != nil || v.SourcePlanID != "plan_a" {
		t.Fatalf("editar título = %+v, %v", v, err)
	}
}

// Plano inexistente, anual ou de outro professor é recusado como inexistente.
func TestMaterialNaoAssociaPlanoInvalido(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := materials.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}).WithPlans(repo)
	prof := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	other := lessonplan.Actor{UserID: "usr_2", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	otherSchool := lessonplan.Actor{UserID: "usr_3", TenantID: "sch_2", Role: lessonplan.RoleProfessor}
	insertPlan(t, repo, "plan_other", other, lessonplan.KindLesson)
	insertPlan(t, repo, "plan_annual", prof, lessonplan.KindAnnual)
	insertPlan(t, repo, "plan_school2", otherSchool, lessonplan.KindLesson)

	m, err := svc.Create(ctx, prof, material.Input{Title: "Ficha", Type: material.TypeWorksheet})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"plan_missing", "plan_other", "plan_annual", "plan_school2"} {
		planID := id
		_, err := svc.Update(ctx, prof, m.ID, material.Patch{SourcePlanID: &planID})
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("associar %s: erro = %v; quero validation_failed", id, err)
		}
	}
	if v, _ := svc.Get(ctx, prof, m.ID); v.SourcePlanID != "" {
		t.Fatalf("vínculo gravado apesar da recusa: %q", v.SourcePlanID)
	}
}

// Material criado em Materiais (manual ou com IA) já nasce no plano, com a
// mesma checagem da edição.
func TestMaterialNovoNasceNoPlano(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := materials.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}).WithPlans(repo)
	prof := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	other := lessonplan.Actor{UserID: "usr_2", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	insertPlan(t, repo, "plan_a", prof, lessonplan.KindLesson)
	insertPlan(t, repo, "plan_other", other, lessonplan.KindLesson)

	manual, err := svc.Create(ctx, prof, material.Input{Title: "Ficha", Type: material.TypeWorksheet, SourcePlanID: "plan_a"})
	if err != nil || manual.SourcePlanID != "plan_a" {
		t.Fatalf("Create = %+v, %v", manual, err)
	}
	generated, err := svc.Generate(ctx, prof, materials.GenerateInput{Title: "Água", Type: material.TypeSlides, SourcePlanID: "plan_a"})
	if err != nil || generated.SourcePlanID != "plan_a" {
		t.Fatalf("Generate = %+v, %v", generated, err)
	}
	if _, err := svc.Create(ctx, prof, material.Input{Title: "X", Type: material.TypeOther, SourcePlanID: "plan_other"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create com plano alheio: %v", err)
	}
	if _, err := svc.Generate(ctx, prof, materials.GenerateInput{Title: "X", Type: material.TypeSlides, SourcePlanID: "plan_other"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Generate com plano alheio: %v", err)
	}
	if got, _ := svc.List(ctx, prof, materials.ListFilter{SourcePlanID: "plan_a"}); len(got) != 2 {
		t.Fatalf("List(plan_a) = %d; quero 2", len(got))
	}
}
