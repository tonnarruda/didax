package corrections_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCreateListGetGradeESuggestFeedback(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	value, err := svc.Create(context.Background(), actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if values, err := svc.List(context.Background(), actor, corrections.ListFilter{AssessmentID: "asm_1"}); err != nil || len(values) != 1 {
		t.Fatalf("List() = %+v, %v", values, err)
	}
	if _, err := svc.Get(context.Background(), actor, value.ID); err != nil {
		t.Fatal(err)
	}
	graded, err := svc.Grade(context.Background(), actor, value.ID, 9, "Muito bom")
	if err != nil || graded.Status != correction.StatusGraded {
		t.Fatalf("Grade() = %+v, %v", graded, err)
	}
	feedback, err := svc.SuggestFeedback(context.Background(), actor, value.ID)
	if err != nil || feedback == "" {
		t.Fatalf("SuggestFeedback() = %q, %v", feedback, err)
	}
}

func TestCoordinatorListsTenantCorrections(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}

	created, err := svc.Create(ctx, ana, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(ctx, coord, corrections.ListFilter{})
	if err != nil || len(items) != 1 {
		t.Fatalf("List(coord) = %+v, %v", items, err)
	}
	got, err := svc.Get(ctx, coord, created.ID)
	if err != nil || got.StudentName != "Aluno" {
		t.Fatalf("Get(coord) = %+v, %v", got, err)
	}
	if _, err := svc.Create(ctx, coord, correction.Input{AssessmentID: "asm_1", StudentID: "stu_2", StudentName: "X"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Create(coord) = %v", err)
	}
}

func TestGradeForbiddenForCoordinator(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	created, err := svc.Create(ctx, ana, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Grade(ctx, coord, created.ID, 8, "ok"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Grade(coord) = %v", err)
	}
}

func TestGetNotFoundForOtherOwner(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{UserID: "usr_bruno", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, ana, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, bruno, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() = %v", err)
	}
}

func TestSuggestFeedbackNilAI(t *testing.T) {
	svc := corrections.New(memrepo.New(), nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SuggestFeedback(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("SuggestFeedback() = %v", err)
	}
}

func TestGradeRejectsInvalidScore(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Grade(ctx, actor, created.ID, 11, "nota inválida"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Grade() = %v", err)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	_, err := svc.Create(context.Background(), actor, correction.Input{AssessmentID: "asm_1", StudentName: "  "})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}
