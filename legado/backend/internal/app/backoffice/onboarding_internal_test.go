package backoffice

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SPEC-024 T-10: a etapa do onboarding avança sozinha a cada passo da escola
// (direção aceita, turma com disciplina e professor ativo, primeiro plano com IA).
func TestOnboardingStageAdvances(t *testing.T) {
	invitedDirector := &domainid.User{ID: "usr_d", Role: lessonplan.RoleDirector, Status: domainid.StatusPending}
	teacher := &domainid.User{ID: "usr_p", Role: lessonplan.RoleProfessor, Status: domainid.StatusActive}
	users := []*domainid.User{invitedDirector, teacher}

	if got := onboardingStage(users, nil, false); got != OnboardingDirection {
		t.Fatalf("direção só convidada = %s, quer %s", got, OnboardingDirection)
	}

	director := *invitedDirector
	director.Status = domainid.StatusActive
	users = []*domainid.User{&director, teacher}
	if got := onboardingStage(users, nil, false); got != OnboardingStructure {
		t.Fatalf("direção aceitou, sem turma = %s, quer %s", got, OnboardingStructure)
	}

	// Turma sem disciplina, ou com professor que não está ativo, ainda não é estrutura.
	noSubject := []*classroom.Class{{Teachers: []classroom.Assignment{{TeacherID: "usr_p"}}}}
	if got := onboardingStage(users, noSubject, false); got != OnboardingStructure {
		t.Fatalf("turma sem disciplina = %s, quer %s", got, OnboardingStructure)
	}
	inactiveTeacher := []*classroom.Class{{Teachers: []classroom.Assignment{{TeacherID: "usr_outro", Subject: "Matemática"}}}}
	if got := onboardingStage(users, inactiveTeacher, false); got != OnboardingStructure {
		t.Fatalf("turma com professor não ativo = %s, quer %s", got, OnboardingStructure)
	}

	// SPEC-025 BO-03: turma com professor, mas sem aluno matriculado, ainda é estrutura.
	noStudents := []*classroom.Class{{Teachers: []classroom.Assignment{{TeacherID: "usr_p", Subject: "Matemática"}}}}
	if got := onboardingStage(users, noStudents, false); got != OnboardingStructure {
		t.Fatalf("turma sem aluno = %s, quer %s", got, OnboardingStructure)
	}
	classes := []*classroom.Class{{Teachers: []classroom.Assignment{{TeacherID: "usr_p", Subject: "Matemática"}},
		Students: []classroom.Student{{ID: "stu_1", Name: "Ana"}}}}
	if got := onboardingStage(users, classes, false); got != OnboardingAI {
		t.Fatalf("turma pronta, sem plano = %s, quer %s", got, OnboardingAI)
	}
	if got := onboardingStage(users, classes, true); got != OnboardingInUse {
		t.Fatalf("primeiro plano com IA = %s, quer %s", got, OnboardingInUse)
	}
}
