package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCoverageCollectsPublishedSkillsInBimester(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	svc := New(repo, repo, repo)
	ctx := context.Background()
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}

	p, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{
			Title: "Frações", Subject: "Matemática", Grade: "9º ano",
			ClassIDs: []string{"cls_9a"}, DurationMinutes: 50,
		},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Skills: []lessonplan.BNCCRef{{Code: "EF09MA05", Description: "Frações"}},
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.SubmitForReview(ctx, ana, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.Approve(ctx, coord, p.ID); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Coverage(ctx, coord, "cls_9a", 2026, 2)
	if err != nil {
		t.Fatalf("Coverage: %v", err)
	}
	if got.PlanCount != 1 || got.CoveredCount != 1 || got.Covered[0].Code != "EF09MA05" {
		t.Fatalf("coverage = %+v", got)
	}
	other, err := svc.Coverage(ctx, coord, "cls_8b", 2026, 2)
	if err != nil {
		t.Fatal(err)
	}
	if other.PlanCount != 0 || other.CoveredCount != 0 {
		t.Fatalf("outra turma = %+v", other)
	}
}

func TestCoverageRejectsInvalidBimester(t *testing.T) {
	svc := New(memrepo.New(), memrepo.New(), memrepo.New())
	_, err := svc.Coverage(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleCoordinator}, "", 2026, 5)
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("bimester inválido = %v", err)
	}
}

func TestBimesterRange(t *testing.T) {
	from, to, err := BimesterRange(2026, 1)
	if err != nil || !from.Equal(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)) || !to.Equal(time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("1º = %v %v %v", from, to, err)
	}
	if _, _, err := BimesterRange(2026, 0); err == nil {
		t.Fatal("bimester 0 deveria falhar")
	}
}
