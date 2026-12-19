package classroom

import (
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
)

func TestYear(t *testing.T) {
	// 01/01/2026 02:00 UTC ainda é 31/12/2025 em São Paulo.
	edge := time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC)
	legacy := &Class{CreatedAt: edge}
	if legacy.Year() != 2025 {
		t.Fatalf("turma sem ano: %d, quer 2025 (fuso da escola)", legacy.Year())
	}
	legacy.SchoolYear = 2027
	if legacy.Year() != 2027 {
		t.Fatalf("o ano gravado vale: %d", legacy.Year())
	}
	c, err := New("cls_1", "t", "", "7º A", "7º ano", "", edge)
	if err != nil || c.SchoolYear != 2025 {
		t.Fatalf("turma nova nasce com o ano: %+v %v", c, err)
	}
}

func TestValidYear(t *testing.T) {
	for y, ok := range map[int]bool{2025: false, 2026: true, 2027: true, 2028: false} {
		if err := ValidYear(y, 2026); (err == nil) != ok {
			t.Errorf("ano %d: %v", y, err)
		}
	}
}

func TestNextGradeAndName(t *testing.T) {
	cases := map[string]string{
		"7º ano": "8º ano", "1ª série": "2ª série", "Infantil": "Infantil", " 5º ano ": "6º ano",
		"9º ano": "1º ano EM", "3ª série": "3ª série", "2ª série": "3ª série", "3º ano": "4º ano",
		"Infantil 5": "1º ano", "Berçário": "Maternal I", "1º ano EM": "2º ano EM", "3º ano EM": "3º ano EM",
	}
	for in, want := range cases {
		if got := NextGrade(in); got != want {
			t.Errorf("NextGrade(%q) = %q, quer %q", in, got, want)
		}
	}
	names := []struct{ name, grade, want string }{
		{"7º A", "7º ano", "8º A"},
		{"9º A", "9º ano", "1º EM A"},
		{"9º ano B", "9º ano", "1º ano EM B"},
		{"9A", "9º ano", "1º EM A"},
		{"Infantil 5 A", "Infantil 5", "1º ano A"},
		{"Maternal I", "Maternal I", "Maternal II"},
		{"1º ano EM A", "1º ano EM", "2º ano EM A"},
		{"3º ano EM A", "3º ano EM", "3º ano EM A"},
		{"Turma Azul", "9º ano", "Turma Azul"},
		{"3ª série A", "3ª série", "3ª série A"},
		{"3º A", "3º ano", "4º A"},
	}
	for _, c := range names {
		if got := NextName(c.name, c.grade); got != c.want {
			t.Errorf("NextName(%q, %q) = %q, quer %q", c.name, c.grade, got, c.want)
		}
	}
	stages := map[string]Stage{
		"9º ano": StageFundamental, "9° ano": StageFundamental, "3ª série": StageMedio, "3º ano EM": StageMedio,
		"3º ano do Ensino Médio": StageMedio, "3º ano": StageNone, "1ª série": StageNone, "5º ano": StageNone, "Infantil": StageNone,
	}
	for g, want := range stages {
		if got := EndsStage(g); got != want {
			t.Errorf("EndsStage(%q) = %q, quer %q", g, got, want)
		}
	}
}

func TestPromote(t *testing.T) {
	t0 := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	old, _ := New("cls_old", "t", "usr_ana", "7º A", "7º ano", "Ciências", t0)
	old.Coordinators = []string{"usr_celia"}
	old.Weekdays, old.StartTime = []int{1, 3}, "07:30"
	old.Students = []Student{
		{ID: "stu_1", Name: "Bruno", CreatedAt: t0},
		{ID: "stu_2", Name: privacy.Alias("t", "stu_2"), CreatedAt: t0},
	}
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	if _, err := old.Promote("cls_x", "8º A", "8º ano", 2028, PromoteOptions{}, now); code(err) != lessonplan.CodeValidation {
		t.Fatalf("ano que não é o seguinte: %v", err)
	}
	next, err := old.Promote("cls_new", "8º A", "8º ano", 2027, PromoteOptions{Teachers: true, Coordinators: true, Students: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	if next.SchoolYear != 2027 || next.PromotedFrom != "cls_old" || old.PromotedTo != "cls_new" ||
		next.Name != "8º A" || next.Grade != "8º ano" || next.StartTime != "07:30" || len(next.Weekdays) != 2 {
		t.Fatalf("turma nova: %+v", next)
	}
	if len(next.Teachers) != 1 || next.Teachers[0].Subject != "Ciências" || len(next.Coordinators) != 1 {
		t.Fatalf("equipe: %+v %+v", next.Teachers, next.Coordinators)
	}
	if len(next.Students) != 1 || next.Students[0].ID != "stu_1" || !next.Students[0].CreatedAt.Equal(now) {
		t.Fatalf("alunos (anonimizado fica): %+v", next.Students)
	}
	// Copiar não compartilha a lista: mexer na nova não mexe na antiga.
	next.Weekdays[0] = 5
	if old.Weekdays[0] != 1 {
		t.Fatal("grade de horários compartilhada")
	}
	if _, err := old.Promote("cls_again", "8º A", "8º ano", 2027, PromoteOptions{}, now); code(err) != lessonplan.CodeConflict {
		t.Fatalf("segunda virada: %v", err)
	}
	bare, _ := New("cls_b", "t", "usr_ana", "6º B", "6º ano", "Ciências", t0)
	empty, err := bare.Promote("cls_b2", "7º B", "7º ano", 2027, PromoteOptions{}, now)
	if err != nil || len(empty.Teachers) != 0 || len(empty.Coordinators) != 0 || len(empty.Students) != 0 {
		t.Fatalf("sem opções a turma nasce vazia: %+v %v", empty, err)
	}
}

func code(err error) lessonplan.Code {
	var e *lessonplan.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func TestGradeOrder(t *testing.T) {
	if !(GradeOrder("Infantil 5") < GradeOrder("1º ano") && GradeOrder("9º ano") < GradeOrder("1º ano EM") &&
		GradeOrder("3º ano EM") < GradeOrder("Turma livre")) {
		t.Fatal("ordem das séries")
	}
}
