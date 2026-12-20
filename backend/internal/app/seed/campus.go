package seed

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// CampusStore grava a estrutura demo da escola.
type CampusStore interface {
	FindSchoolBySlug(ctx context.Context, slug string) (school.School, error)
	UpdateSchool(ctx context.Context, value school.School) error
	FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error)
	ListClasses(ctx context.Context, tenantID string) ([]classroom.Class, error)
	InsertClass(ctx context.Context, value classroom.Class) error
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	InsertStudent(ctx context.Context, value student.Student) error
	UpdateStudent(ctx context.Context, value student.Student) error
	ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error)
	InsertEnrollment(ctx context.Context, value student.Enrollment) error
}

// EnsureDemoCampus cria a turma e o aluno demo se a escola ainda não tiver turma.
func EnsureDemoCampus(ctx context.Context, store CampusStore) error {
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		return err
	}
	classes, err := store.ListClasses(ctx, demo.ID)
	if err != nil {
		return err
	}
	if len(classes) == 0 {
		teacher, err := store.FindUserByTenantEmail(ctx, demo.ID, "ana@escola.didax")
		if err != nil {
			return err
		}
		now := time.Now()
		class, err := classroom.New(sys.NewID(), demo.ID, "5º A", "5º ano", now)
		if err != nil {
			return err
		}
		if err := class.Assign(teacher.ID, "Língua Portuguesa", now); err != nil {
			return err
		}
		if err := store.InsertClass(ctx, *class); err != nil {
			return err
		}
		st, err := student.New(sys.NewID(), demo.ID, student.Input{Name: "Lívia Dias", Email: "livia.dias@escola.didax"}, now)
		if err != nil {
			return err
		}
		if err := store.InsertStudent(ctx, *st); err != nil {
			return err
		}
		if err := store.InsertEnrollment(ctx, student.Enrollment{
			ID: sys.NewID(), TenantID: demo.ID, StudentID: st.ID, ClassID: class.ID,
			SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now,
		}); err != nil {
			return err
		}
		classes = []classroom.Class{*class}
	}
	return linkDemoStudent(ctx, store, demo.ID, classes[0])
}

func linkDemoStudent(ctx context.Context, store CampusStore, tenantID string, class classroom.Class) error {
	aluno, err := store.FindUserByTenantEmail(ctx, tenantID, "aluno@escola.didax")
	if err != nil {
		return err
	}
	students, err := store.ListStudents(ctx, tenantID)
	if err != nil {
		return err
	}
	var linked student.Student
	for _, item := range students {
		if item.UserID == aluno.ID {
			linked = item
			break
		}
		if item.Email == aluno.Email {
			linked = item
		}
	}
	now := time.Now()
	if linked.ID == "" {
		created, err := student.New(sys.NewID(), tenantID, student.Input{Name: aluno.Name, Email: aluno.Email}, now)
		if err != nil {
			return err
		}
		created.UserID = aluno.ID
		if err := store.InsertStudent(ctx, *created); err != nil {
			return err
		}
		linked = *created
	} else if linked.UserID != aluno.ID {
		linked.UserID = aluno.ID
		linked.UpdatedAt = now
		if err := store.UpdateStudent(ctx, linked); err != nil {
			return err
		}
	}
	enrollments, err := store.ListEnrollments(ctx, tenantID)
	if err != nil {
		return err
	}
	for _, item := range enrollments {
		if item.StudentID == linked.ID && item.ClassID == class.ID && item.Status == student.EnrollmentActive {
			return nil
		}
	}
	return store.InsertEnrollment(ctx, student.Enrollment{
		ID: sys.NewID(), TenantID: tenantID, StudentID: linked.ID, ClassID: class.ID,
		SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now,
	})
}

// EnsureDemoGuardian vincula o responsável demo ao aluno demo.
func EnsureDemoGuardian(ctx context.Context, store interface {
	FindSchoolBySlug(ctx context.Context, slug string) (school.School, error)
	FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error)
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	ListGuardianLinks(ctx context.Context, tenantID string) ([]guardian.Link, error)
	InsertGuardianLink(ctx context.Context, value guardian.Link) error
}) error {
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		return err
	}
	resp, err := store.FindUserByTenantEmail(ctx, demo.ID, "responsavel@escola.didax")
	if err != nil {
		return err
	}
	students, err := store.ListStudents(ctx, demo.ID)
	if err != nil {
		return err
	}
	var target student.Student
	for _, item := range students {
		if item.Email == "aluno@escola.didax" || item.Name == "Aluno Demo" {
			target = item
			break
		}
	}
	if target.ID == "" && len(students) > 0 {
		target = students[0]
	}
	if target.ID == "" {
		return nil
	}
	links, err := store.ListGuardianLinks(ctx, demo.ID)
	if err != nil {
		return err
	}
	for _, link := range links {
		if link.GuardianID == resp.ID && link.StudentID == target.ID && link.Active() {
			return nil
		}
	}
	item, err := guardian.NewLink(sys.NewID(), demo.ID, resp.ID, target.ID, time.Now())
	if err != nil {
		return err
	}
	return store.InsertGuardianLink(ctx, *item)
}

// EnsureDemoCredits grava a franquia da escola demo quando ainda está zerada.
func EnsureDemoCredits(ctx context.Context, store CampusStore) error {
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		return err
	}
	if demo.CreditQuota > 0 {
		return nil
	}
	demo.CreditQuota = 1000
	demo.CreditMode = "shadow"
	return store.UpdateSchool(ctx, demo)
}

// EnsureDemoLiteracy liga a produção textual da escola demo.
func EnsureDemoLiteracy(ctx context.Context, store CampusStore) error {
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		return err
	}
	if demo.LiteracyWriting {
		return nil
	}
	demo.LiteracyWriting = true
	return store.UpdateSchool(ctx, demo)
}
