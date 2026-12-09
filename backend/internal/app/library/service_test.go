package library

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func TestSearchReturnsEmptyUnifiedList(t *testing.T) {
	repo := memrepo.New()
	items, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, LibraryQuery{Limit: 10})
	if err != nil {
		t.Fatalf("Search() erro = %v", err)
	}
	if items == nil || len(items) != 0 {
		t.Fatalf("items = %#v", items)
	}
}

func TestSearchRejectsInvalidLimit(t *testing.T) {
	repo := memrepo.New()
	if _, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, LibraryQuery{Limit: 101}); err == nil {
		t.Fatal("Search() deveria rejeitar limite inválido")
	}
}

func TestSearchRejectsInvalidType(t *testing.T) {
	repo := memrepo.New()
	_, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, LibraryQuery{Type: "invalid", Limit: 10})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Search() = %v", err)
	}
}

func TestSearchReturnsUnifiedResults(t *testing.T) {
	repo := memrepo.New()
	ctx := context.Background()
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Role: lessonplan.RoleProfessor}
	now := time.Now()

	mat, err := material.New("mat_1", "sch_1", "usr_1", material.Input{Title: "Slides", Type: material.TypeSlides, Subject: "Mat"}, material.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertMaterial(ctx, mat); err != nil {
		t.Fatal(err)
	}
	asm, err := assessment.New("asm_1", "sch_1", "usr_1", assessment.Input{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	}, assessment.OriginManual, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertAssessment(ctx, asm); err != nil {
		t.Fatal(err)
	}

	items, err := New(repo, repo, repo).Search(ctx, actor, LibraryQuery{Limit: 10})
	if err != nil || len(items) != 2 {
		t.Fatalf("Search() = %+v, %v", items, err)
	}
	if items[0].Type != "assessment" || items[1].Type != "material" {
		t.Fatalf("ordenação por UpdatedAt = %+v", items)
	}

	byType, err := New(repo, repo, repo).Search(ctx, actor, LibraryQuery{Type: "material", Limit: 10})
	if err != nil || len(byType) != 1 || byType[0].Type != "material" {
		t.Fatalf("filtro type = %+v, %v", byType, err)
	}
}

func TestSearchIncludesPlans(t *testing.T) {
	repo := memrepo.New()
	ctx := context.Background()
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	now := time.Now()
	plan, err := lessonplan.NewPlan("p_1", actor, lessonplan.OriginManual, lessonplan.Info{Title: "Plano de Frações", Subject: "Mat", Grade: "5º ano"}, lessonplan.Content{}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(ctx, plan); err != nil {
		t.Fatal(err)
	}
	items, err := New(repo, repo, repo).Search(ctx, actor, LibraryQuery{Type: "plan", Limit: 10})
	if err != nil || len(items) != 1 || items[0].Type != "plan" {
		t.Fatalf("Search(plan) = %+v, %v", items, err)
	}
}

func TestSearchRejectsInvalidActor(t *testing.T) {
	repo := memrepo.New()
	_, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", Role: lessonplan.RoleProfessor}, LibraryQuery{Limit: 10})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Search() = %v", err)
	}
}

func TestSearchUsesDefaultLimit(t *testing.T) {
	repo := memrepo.New()
	items, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, LibraryQuery{})
	if err != nil || items == nil {
		t.Fatalf("Search() = %+v, %v", items, err)
	}
}

// A coordenação acha na busca as avaliações e os materiais da escola que já vê
// nos módulos, não só os que ela mesma criou; o professor continua vendo só os
// dele.
func TestSearchFollowsModuleScope(t *testing.T) {
	repo := memrepo.New()
	ctx := context.Background()
	now := time.Now()
	asm, err := assessment.New("asm_1", "sch_1", "usr_prof", assessment.Input{
		Title: "Prova de frações", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	}, assessment.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertAssessment(ctx, asm); err != nil {
		t.Fatal(err)
	}
	mat, err := material.New("mat_1", "sch_1", "usr_prof", material.Input{Title: "Slides", Type: material.TypeSlides}, material.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertMaterial(ctx, mat); err != nil {
		t.Fatal(err)
	}

	coord := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}
	items, err := New(repo, repo, repo).Search(ctx, coord, LibraryQuery{Limit: 10})
	if err != nil || len(items) != 2 {
		t.Fatalf("coordenação: Search() = %+v, %v", items, err)
	}
	if items[0].Status == "" {
		t.Fatalf("status ausente: %+v", items[0])
	}

	other := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_outro", Role: lessonplan.RoleProfessor}
	items, err = New(repo, repo, repo).Search(ctx, other, LibraryQuery{Limit: 10})
	if err != nil || len(items) != 0 {
		t.Fatalf("outro professor não vê conteúdo alheio: %+v, %v", items, err)
	}
}
