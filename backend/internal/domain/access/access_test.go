package access

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

func TestDirectorConsultsAndDoesNotCreate(t *testing.T) {
	if Can(identity.RoleDirector, Class, Organize) {
		t.Fatal("diretor não cria turma")
	}
	if Can(identity.RoleDirector, Student, Manage) {
		t.Fatal("diretor não cadastra aluno")
	}
	if !Can(identity.RoleDirector, Class, View) || !Can(identity.RoleDirector, Student, View) || !Can(identity.RoleDirector, Gradebook, View) {
		t.Fatal("diretor consulta turmas, alunos e diário")
	}
}

func TestAdminAndCoordinatorOrganizeSchool(t *testing.T) {
	for _, role := range []identity.Role{identity.RoleAdmin, identity.RoleCoordinator} {
		if !Can(role, Class, Organize) || !Can(role, Student, Manage) || !Can(role, Term, Manage) {
			t.Fatalf("%s monta a estrutura da escola", role)
		}
	}
	if Can(identity.RoleProfessor, Class, Organize) {
		t.Fatal("professor não cria turma")
	}
	if !Can(identity.RoleProfessor, Attendance, Manage) || !Can(identity.RoleProfessor, Observation, Manage) {
		t.Fatal("professor registra frequência e observação")
	}
}
