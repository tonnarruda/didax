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

func TestNewStartsWithoutStudents(t *testing.T) {
	c, err := classroom.New("cls_1", "sch_a", "usr_ana", "9º A", "9º ano", "Matemática", time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC))
	if err != nil || c.Name != "9º A" || len(c.Students) != 0 {
		t.Fatalf("turma inicial = %+v, %v", c, err)
	}
}

// SPEC-025 TU-02: montar a turma é da gestão; matricular, da gestão também;
// arquivar, só da administração. O professor opera (CanManage), não monta.
func TestOrganizeEnrollArchive(t *testing.T) {
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "", "", time.Now())
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	adm := lessonplan.Actor{UserID: "usr_adm", TenantID: "sch_a", Role: lessonplan.RoleAdmin}
	coord := lessonplan.Actor{UserID: "usr_c", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	dir := lessonplan.Actor{UserID: "usr_d", TenantID: "sch_a", Role: lessonplan.RoleDirector}
	scoped := coord
	scoped.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_outra": true}}
	cases := []struct {
		name                  string
		actor                 lessonplan.Actor
		edit, enroll, archive bool
	}{
		{"professor", ana, false, false, false},
		{"administração", adm, true, true, true},
		{"coordenação sem recorte", coord, true, true, false},
		{"coordenação fora do recorte", scoped, false, false, false},
		{"direção", dir, false, true, false},
	}
	for _, tc := range cases {
		if c.CanEdit(tc.actor) != tc.edit || c.CanEnroll(tc.actor) != tc.enroll || c.CanArchive(tc.actor) != tc.archive {
			t.Errorf("%s: edit=%v enroll=%v archive=%v", tc.name, c.CanEdit(tc.actor), c.CanEnroll(tc.actor), c.CanArchive(tc.actor))
		}
	}
	other := adm
	other.TenantID = "sch_b"
	if c.CanEdit(other) || c.CanEnroll(other) || c.CanArchive(other) {
		t.Error("outra escola não mexe na turma")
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
	// F0-05, decisão de 2026-12-03: administração gerencia qualquer turma da
	// escola; coordenação vê, mas não gerencia; outra escola, nunca.
	if !c.CanManage(lessonplan.Actor{UserID: "usr_adm", TenantID: "sch_a", Role: lessonplan.RoleAdmin}) {
		t.Error("administração deveria gerenciar turma de outro professor")
	}
	if c.CanManage(lessonplan.Actor{UserID: "usr_c", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}) {
		t.Error("coordenação não gerencia turma")
	}
	if c.CanManage(lessonplan.Actor{UserID: "usr_adm", TenantID: "sch_b", Role: lessonplan.RoleAdmin}) {
		t.Error("administração de outra escola não gerencia")
	}
}

func TestHasStudent(t *testing.T) {
	now := time.Now().UTC()
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "", "", now)
	if c.HasStudent("stu_1") {
		t.Fatal("turma vazia não deveria ter aluno")
	}
	c.Students = append(c.Students, classroom.Student{ID: "stu_1", Name: "Maria"})
	if !c.HasStudent("stu_1") {
		t.Fatal("deveria encontrar stu_1")
	}
	if c.HasStudent("stu_2") {
		t.Fatal("stu_2 não está matriculado")
	}
	var nilClass *classroom.Class
	if nilClass.HasStudent("stu_1") {
		t.Fatal("nil não deveria ter aluno")
	}
}

func TestCanView(t *testing.T) {
	now := time.Now().UTC()
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "", "", now)
	c.Students = append(c.Students, classroom.Student{ID: "stu_1", Name: "Maria"})
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{UserID: "usr_bruno", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	stu := lessonplan.Actor{UserID: "stu_1", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	other := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_b", Role: lessonplan.RoleProfessor}
	if !c.CanView(ana) || !c.CanView(coord) || !c.CanView(stu) {
		t.Fatal("dono, coordenador e aluno matriculado deveriam ver")
	}
	if c.CanView(bruno) || c.CanView(other) {
		t.Fatal("outro professor ou tenant não deveriam ver")
	}
	var nilClass *classroom.Class
	if nilClass.CanView(ana) {
		t.Fatal("nil não deveria ser visível")
	}
}

func TestRename(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "Turma", "8º", "Geo", now)
	if err := c.Rename("Nova Turma", "9º", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if c.Name != "Nova Turma" || c.Grade != "9º" || c.SubjectLabel() != "Geo" {
		t.Fatalf("Rename() = %+v", c)
	}
	if err := c.Rename("  ", "", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Rename vazio = %v", err)
	}
}

func TestSetSchedule(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "9º A", "9º ano", "Matemática", now)
	if c.LessonStart() != classroom.DefaultStartTime {
		t.Fatalf("horário padrão = %q", c.LessonStart())
	}
	if err := c.SetSchedule([]int{3, 1, 3}, " 08:10 ", now); err != nil {
		t.Fatal(err)
	}
	if len(c.Weekdays) != 2 || c.Weekdays[0] != 1 || c.Weekdays[1] != 3 || c.LessonStart() != "08:10" {
		t.Fatalf("grade = %v %q, quer [1 3] 08:10", c.Weekdays, c.StartTime)
	}
	for name, tc := range map[string]struct {
		days  []int
		start string
		field string
	}{
		"dia 7":      {[]int{7}, "", "weekdays"},
		"dia -1":     {[]int{-1}, "", "weekdays"},
		"hora 24:00": {[]int{1}, "24:00", "start_time"},
		"hora 8h":    {[]int{1}, "8h", "start_time"},
	} {
		err := c.SetSchedule(tc.days, tc.start, now)
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: quer validation, veio %v", name, err)
		}
	}
	// Falsificação: a grade inválida não sobrescreveu a válida.
	if len(c.Weekdays) != 2 || c.StartTime != "08:10" {
		t.Fatalf("grade mudou após erro: %v %q", c.Weekdays, c.StartTime)
	}
}

// F1-02: turma com vários professores, um por disciplina.
func TestAssignments(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	c, err := classroom.New("cls_1", "sch_a", "usr_ana", "7º A", "7º ano", "Ciências", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Assign("usr_beto", "Matemática", now); err != nil {
		t.Fatal(err)
	}
	if err := c.Assign("usr_ana", "Geografia", now); err != nil {
		t.Fatalf("o mesmo professor em outra disciplina: %v", err)
	}
	for _, dup := range []struct{ teacher, subject string }{
		{"usr_caio", "ciências "},  // disciplina já tem professor (sem diferenciar maiúscula/espaço)
		{"usr_beto", "Matemática"}, // vínculo repetido
	} {
		if err := c.Assign(dup.teacher, dup.subject, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
			t.Fatalf("duplicado %v = %v, quer conflito", dup, err)
		}
	}
	if !c.HasTeacher("usr_beto") || c.HasTeacher("usr_caio") || c.SubjectLabel() != "Ciências, Matemática, Geografia" {
		t.Fatalf("vínculos = %+v", c.Teachers)
	}
	if got := c.SubjectsOf("usr_ana"); len(got) != 2 || c.TeacherOf("matemática") != "usr_beto" {
		t.Fatalf("disciplinas da Ana = %v", got)
	}
	if err := c.SetTeacher("usr_caio", "Matemática", now); err != nil || c.TeacherOf("Matemática") != "usr_caio" || c.HasTeacher("usr_beto") {
		t.Fatalf("troca de professor: %v %+v", err, c.Teachers)
	}
	if err := c.RenameSubject("Geografia", "Ciências", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("renomear para disciplina existente = %v", err)
	}
	if err := c.Unassign("Geografia", now); err != nil || len(c.Teachers) != 2 {
		t.Fatalf("tirar disciplina: %v %+v", err, c.Teachers)
	}
	if err := c.Assign("", "Artes", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem professor = %v", err)
	}
}

// F1-02: "dono da turma" virou "tem vínculo".
func TestAccessByAssignment(t *testing.T) {
	now := time.Now()
	c, _ := classroom.New("cls_1", "sch_a", "usr_ana", "7º A", "7º ano", "Ciências", now)
	_ = c.Assign("usr_beto", "Matemática", now)
	beto := lessonplan.Actor{UserID: "usr_beto", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Name: "Beto"}
	caio := lessonplan.Actor{UserID: "usr_caio", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Name: "Caio"}
	if !c.CanView(beto) || !c.CanManage(beto) {
		t.Fatal("o segundo professor tem que ver e gerenciar a turma")
	}
	if c.CanView(caio) || c.CanManage(caio) {
		t.Fatal("professor sem vínculo não vê a turma")
	}
	other := beto
	other.TenantID = "sch_b"
	if c.CanView(other) {
		t.Fatal("outra escola não vê a turma")
	}
}
