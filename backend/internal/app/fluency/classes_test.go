package fluency_test

import (
	"context"
	"testing"

	app "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

type stubFinder struct{ c *classroom.Class }

func (s stubFinder) FindClassByID(context.Context, string, string) (*classroom.Class, error) {
	return s.c, nil
}

func TestClassesFromChecksTeacherAndStudent(t *testing.T) {
	acc := app.ClassesFrom(stubFinder{c: &classroom.Class{
		Teachers: []classroom.Assignment{{TeacherID: "usr_prof"}},
		Students: []classroom.Student{{ID: "usr_al"}},
	}})
	ok, err := acc.TeacherHasClass(context.Background(), "sch_a", "usr_prof", "cls")
	if err != nil || !ok {
		t.Fatalf("professor da turma: %v %v", ok, err)
	}
	ok, err = acc.StudentInClass(context.Background(), "sch_a", "usr_outro", "cls")
	if err != nil || ok {
		t.Fatalf("aluno de fora: %v %v", ok, err)
	}
	ids, err := acc.TeachersOfClass(context.Background(), "sch_a", "cls")
	if err != nil || len(ids) != 1 || ids[0] != "usr_prof" {
		t.Fatalf("docentes da turma: %v %v", ids, err)
	}
}
