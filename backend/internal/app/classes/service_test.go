package classes_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func newSvc(t *testing.T) (*classes.Service, lessonplan.Actor) {
	t.Helper()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	svc := classes.New(memrepo.New(), clock, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{
		UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}
	return svc, actor
}

func TestCreateListAddRemoveStudent(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()

	c, err := svc.Create(ctx, ana, classes.CreateInput{Name: "9º A", Grade: "9º ano", Subject: "Matemática"})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" || c.Name != "9º A" {
		t.Fatalf("turma = %+v", c)
	}

	list, err := svc.List(ctx, ana)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v err=%v", list, err)
	}

	c, err = svc.AddStudent(ctx, ana, c.ID, classes.AddStudentInput{Name: "Maria", Email: "maria@escola.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Students) != 1 || c.Students[0].Name != "Maria" {
		t.Fatalf("students = %+v", c.Students)
	}

	got, err := svc.Get(ctx, ana, c.ID)
	if err != nil || len(got.Students) != 1 {
		t.Fatalf("get = %+v err=%v", got, err)
	}

	c, err = svc.RemoveStudent(ctx, ana, c.ID, c.Students[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Students) != 0 {
		t.Fatal("aluno deveria ter sido removido")
	}

	if err := svc.Delete(ctx, ana, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, ana, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("quer not_found após delete, veio %v", err)
	}
}

func TestOtherProfessorCannotAccess(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	c, err := svc.Create(ctx, ana, classes.CreateInput{Name: "Turma Ana"})
	if err != nil {
		t.Fatal(err)
	}
	bruno := lessonplan.Actor{
		UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}
	if _, err := svc.Get(ctx, bruno, c.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("bruno não deveria ver: %v", err)
	}
}

func TestUpsertAndListAttendance(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	class, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = svc.AddStudent(ctx, actor, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID
	session, err := svc.UpsertAttendance(ctx, actor, class.ID, classes.AttendanceInput{
		Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: stuID, Present: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.Date != "2026-07-30" {
		t.Fatalf("sessão = %+v", session)
	}
	items, err := svc.ListAttendance(ctx, actor, class.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListAttendance() = %+v, %v", items, err)
	}
}

func TestUpsertAttendanceRejectsUnknownStudent(t *testing.T) {
	svc, actor := newSvc(t)
	ctx := context.Background()
	class, err := svc.Create(ctx, actor, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.UpsertAttendance(ctx, actor, class.ID, classes.AttendanceInput{
		Date: "2026-07-30", Marks: []attendance.Mark{{StudentID: "stu_fantasma", Present: true}},
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("esperava validation, veio %v", err)
	}
}

func TestCoordinatorCannotCreateClass(t *testing.T) {
	svc, _ := newSvc(t)
	coord := lessonplan.Actor{
		UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a",
	}
	_, err := svc.Create(context.Background(), coord, classes.CreateInput{Name: "X"})
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("esperava forbidden, veio %v", err)
	}
}

func TestCoordinatorListsTenantClasses(t *testing.T) {
	svc, ana := newSvc(t)
	ctx := context.Background()
	if _, err := svc.Create(ctx, ana, classes.CreateInput{Name: "9º A"}); err != nil {
		t.Fatal(err)
	}
	coord := lessonplan.Actor{
		UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a",
	}
	list, err := svc.List(ctx, coord)
	if err != nil || len(list) != 1 {
		t.Fatalf("List(coord) = %+v, %v", list, err)
	}
	got, err := svc.Get(ctx, coord, list[0].ID)
	if err != nil || got.Name != "9º A" {
		t.Fatalf("Get(coord) = %+v, %v", got, err)
	}
}
