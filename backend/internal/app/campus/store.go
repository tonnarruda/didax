package campus

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// Store persiste a estrutura da escola, sempre com tenant.
type Store interface {
	InsertUser(ctx context.Context, value identity.User) error
	FindUserInTenant(ctx context.Context, tenantID, id string) (identity.User, error)
	FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error)
	FindUserByTenantLogin(ctx context.Context, tenantID, login string) (identity.User, error)
	ListUsersByRole(ctx context.Context, tenantID string, role identity.Role) ([]identity.User, error)
	UpdateUser(ctx context.Context, value identity.User) error

	InsertClass(ctx context.Context, value classroom.Class) error
	UpdateClass(ctx context.Context, value classroom.Class) error
	FindClass(ctx context.Context, tenantID, id string) (classroom.Class, error)
	ListClasses(ctx context.Context, tenantID string) ([]classroom.Class, error)

	InsertStudent(ctx context.Context, value student.Student) error
	UpdateStudent(ctx context.Context, value student.Student) error
	FindStudent(ctx context.Context, tenantID, id string) (student.Student, error)
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)

	InsertEnrollment(ctx context.Context, value student.Enrollment) error
	UpdateEnrollment(ctx context.Context, value student.Enrollment) error
	FindEnrollment(ctx context.Context, tenantID, id string) (student.Enrollment, error)
	ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error)

	SaveTerm(ctx context.Context, value term.Term) error
	FindTerm(ctx context.Context, tenantID string, year int) (term.Term, error)

	SaveAttendance(ctx context.Context, value attendance.Session) error
	ListAttendance(ctx context.Context, tenantID, classID string) ([]attendance.Session, error)

	SaveClosure(ctx context.Context, value gradebook.Closure) error
	FindClosure(ctx context.Context, tenantID, classID, periodID, subject string) (gradebook.Closure, error)

	InsertObservation(ctx context.Context, value observation.Observation) error
	UpdateObservation(ctx context.Context, value observation.Observation) error
	FindObservation(ctx context.Context, tenantID, id string) (observation.Observation, error)
	ListObservations(ctx context.Context, tenantID, classID, studentID string) ([]observation.Observation, error)
	DeleteObservation(ctx context.Context, tenantID, id string) error

	SaveCoordinatorScope(ctx context.Context, tenantID, coordinatorID string, classIDs []string) error
	CoordinatorScope(ctx context.Context, tenantID, coordinatorID string) ([]string, error)
}
