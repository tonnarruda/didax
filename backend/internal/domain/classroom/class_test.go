package classroom

import (
	"testing"
	"time"
)

func TestNewRequiresName(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if _, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", "  ", "5º ano", now); err == nil {
		t.Fatal("turma sem nome deveria falhar")
	}
}

func TestClassBelongsToSchoolAndTeacherJoinsBySubject(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	class, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	if class.TenantID != "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22" {
		t.Fatalf("turma precisa pertencer à escola, tenant=%s", class.TenantID)
	}
	teacher := "c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	if err := class.Assign(teacher, "Língua Portuguesa", now); err != nil {
		t.Fatal(err)
	}
	if !class.HasTeacher(teacher) || !class.Teaches(teacher, "língua portuguesa") {
		t.Fatal("professor entra na turma pelo vínculo e pela disciplina")
	}
	if err := class.Assign("d3eebc99-9c0b-4ef8-bb6d-6bb9bd380a44", "Língua Portuguesa", now); err == nil {
		t.Fatal("a mesma disciplina não pode ter dois professores")
	}
}

func TestCloseAndReopenClass(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	class, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := class.SetStatus(StatusEnded, now); err != nil {
		t.Fatal(err)
	}
	if class.IsActive() {
		t.Fatal("turma encerrada não fica ativa")
	}
	if err := class.EnsureActive(); err == nil {
		t.Fatal("turma encerrada recusa alteração de estrutura")
	}
}
