// Package access concentra as permissões da estrutura da escola.
package access

import "github.com/tonnarruda/didax/backend/internal/domain/identity"

// Resource é o recurso protegido.
type Resource string

const (
	Class       Resource = "class"
	Student     Resource = "student"
	Term        Resource = "term"
	Attendance  Resource = "attendance"
	Gradebook   Resource = "gradebook"
	Observation Resource = "observation"
	Teacher     Resource = "teacher"
	Coordinator Resource = "coordinator"
)

// Action é o que se faz com o recurso.
type Action string

const (
	View     Action = "view"
	Manage   Action = "manage"
	Organize Action = "organize"
	Close    Action = "close"
	Reopen   Action = "reopen"
)

// Can diz se o papel faz a ação. Diretor consulta e não cria.
func Can(role identity.Role, resource Resource, action Action) bool {
	switch resource {
	case Class:
		return classCan(role, action)
	case Student:
		return studentCan(role, action)
	case Term:
		return termCan(role, action)
	case Attendance:
		return attendanceCan(role, action)
	case Gradebook:
		return gradebookCan(role, action)
	case Observation:
		return observationCan(role, action)
	case Teacher:
		return teacherCan(role, action)
	case Coordinator:
		return role == identity.RoleAdmin && (action == View || action == Manage)
	default:
		return false
	}
}

func classCan(role identity.Role, action Action) bool {
	switch action {
	case View:
		return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleDirector || role == identity.RoleAdmin || role == identity.RoleStudent
	case Organize:
		return role == identity.RoleAdmin || role == identity.RoleCoordinator
	default:
		return false
	}
}

func studentCan(role identity.Role, action Action) bool {
	switch action {
	case View:
		return role == identity.RoleCoordinator || role == identity.RoleDirector || role == identity.RoleAdmin || role == identity.RoleProfessor
	case Manage:
		return role == identity.RoleAdmin || role == identity.RoleCoordinator
	default:
		return false
	}
}

func termCan(role identity.Role, action Action) bool {
	switch action {
	case View:
		return role != identity.RoleGuardian && role != ""
	case Manage:
		return role == identity.RoleAdmin || role == identity.RoleCoordinator
	default:
		return false
	}
}

func attendanceCan(role identity.Role, action Action) bool {
	switch action {
	case View, Manage:
		return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
	default:
		return false
	}
}

func gradebookCan(role identity.Role, action Action) bool {
	switch action {
	case View:
		return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleDirector || role == identity.RoleAdmin
	case Close:
		return role == identity.RoleProfessor || role == identity.RoleAdmin
	case Reopen:
		return role == identity.RoleCoordinator || role == identity.RoleAdmin
	default:
		return false
	}
}

func observationCan(role identity.Role, action Action) bool {
	switch action {
	case View, Manage:
		return role == identity.RoleProfessor || role == identity.RoleCoordinator
	default:
		return false
	}
}

func teacherCan(role identity.Role, action Action) bool {
	switch action {
	case View:
		return role == identity.RoleAdmin || role == identity.RoleCoordinator || role == identity.RoleDirector
	case Manage:
		return role == identity.RoleAdmin || role == identity.RoleCoordinator
	default:
		return false
	}
}
