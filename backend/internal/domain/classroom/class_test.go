package classroom_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNewRequiresName(t *testing.T) {
	_, err := classroom.New("cls_1", "sch_a", "usr_ana", "  ", "", "", time.Now())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("quer validation, veio %v", err)
	}
}

func TestNewAndAddStudent(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	c, err := classroom.New("cls_1", "sch_a", "usr_ana", "9º A", "9º ano", "Matemática", now)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "9º A" || len(c.Students) != 0 {
		t.Fatalf("turma inicial inválida: %+v", c)
	}

	st, err := c.AddStudent("stu_1", "Maria Silva", "maria@escola.com", now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Name != "Maria Silva" || st.Email != "maria@escola.com" {
		t.Fatalf("aluno = %+v", st)
	}
	if len(c.Students) != 1 {
		t.Fatalf("len students = %d", len(c.Students))
	}

	if _, err := c.AddStudent("stu_2", "Outro", "maria@escola.com", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("e-mail duplicado: %v", err)
	}
}

func TestRemoveStudent(t *testing.T) {
	now := time.Now().UTC()
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "", "", now)
	_, _ = c.AddStudent("stu_1", "Ana", "", now)
	if err := c.RemoveStudent("stu_1", now); err != nil {
		t.Fatal(err)
	}
	if len(c.Students) != 0 {
		t.Fatal("aluno deveria ter sido removido")
	}
	if err := c.RemoveStudent("stu_1", now); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("quer not_found, veio %v", err)
	}
}

func TestCanManage(t *testing.T) {
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "", "", time.Now())
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{UserID: "usr_bruno", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	if !c.CanManage(ana) {
		t.Error("dona deveria gerenciar")
	}
	if c.CanManage(bruno) {
		t.Error("outro professor não deveria gerenciar")
	}
}
