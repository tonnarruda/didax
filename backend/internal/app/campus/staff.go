package campus

import (
	"context"

	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// ListTeachers lista os professores da escola.
func (s *Service) ListTeachers(ctx context.Context, actor Actor) ([]identity.User, error) {
	if err := s.allow(actor, access.Teacher, access.View); err != nil {
		return nil, err
	}
	return s.store.ListUsersByRole(ctx, actor.TenantID, identity.RoleProfessor)
}

// InviteTeacher cria o professor pendente e emite o convite.
func (s *Service) InviteTeacher(ctx context.Context, actor Actor, name, email string) (InviteLink, error) {
	if err := s.allow(actor, access.Teacher, access.Manage); err != nil {
		return InviteLink{}, err
	}
	if name == "" || email == "" {
		return InviteLink{}, ErrValidation
	}
	if _, err := s.store.FindUserByTenantEmail(ctx, actor.TenantID, email); err == nil {
		return InviteLink{}, ErrConflict
	}
	return s.ensureAccountInvite(ctx, actor.TenantID, "", name, email, identity.RoleProfessor, nil)
}

// ReissueTeacherInvite gera um convite novo para quem ainda não entrou.
func (s *Service) ReissueTeacherInvite(ctx context.Context, actor Actor, teacherID string) (InviteLink, error) {
	if err := s.allow(actor, access.Teacher, access.Manage); err != nil {
		return InviteLink{}, err
	}
	user, err := s.store.FindUserInTenant(ctx, actor.TenantID, teacherID)
	if err != nil || user.Role != identity.RoleProfessor {
		return InviteLink{}, ErrNotFound
	}
	if user.Status == identity.StatusActive {
		return InviteLink{}, ErrConflict
	}
	return s.ensureAccountInvite(ctx, actor.TenantID, user.ID, user.Name, user.Email, identity.RoleProfessor, nil)
}

// ListCoordinators lista os coordenadores e o recorte de turmas.
func (s *Service) ListCoordinators(ctx context.Context, actor Actor) ([]CoordinatorView, error) {
	if err := s.allow(actor, access.Coordinator, access.View); err != nil {
		if actor.role() != identity.RoleDirector {
			return nil, ErrForbidden
		}
	}
	users, err := s.store.ListUsersByRole(ctx, actor.TenantID, identity.RoleCoordinator)
	if err != nil {
		return nil, err
	}
	out := make([]CoordinatorView, 0, len(users))
	for _, user := range users {
		scope, err := s.store.CoordinatorScope(ctx, actor.TenantID, user.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, CoordinatorView{ID: user.ID, Name: user.Name, Email: user.Email, ClassIDs: scope})
	}
	return out, nil
}

// CoordinatorView é o coordenador com as turmas do recorte.
type CoordinatorView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	ClassIDs []string `json:"class_ids"`
}

// SetCoordinatorClasses define o recorte de turmas do coordenador.
func (s *Service) SetCoordinatorClasses(ctx context.Context, actor Actor, coordinatorID string, classIDs []string) error {
	if err := s.allow(actor, access.Coordinator, access.Manage); err != nil {
		return err
	}
	user, err := s.store.FindUserInTenant(ctx, actor.TenantID, coordinatorID)
	if err != nil || user.Role != identity.RoleCoordinator {
		return ErrNotFound
	}
	for _, classID := range classIDs {
		if _, err := s.store.FindClass(ctx, actor.TenantID, classID); err != nil {
			return ErrNotFound
		}
	}
	if err := s.store.SaveCoordinatorScope(ctx, actor.TenantID, coordinatorID, classIDs); err != nil {
		return err
	}
	classes, err := s.store.ListClasses(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for _, id := range classIDs {
		wanted[id] = true
	}
	now := s.clock.Now()
	for _, class := range classes {
		next := make([]string, 0, len(class.Coordinators))
		for _, id := range class.Coordinators {
			if id != coordinatorID {
				next = append(next, id)
			}
		}
		if wanted[class.ID] {
			next = append(next, coordinatorID)
		}
		class.Coordinators = next
		class.UpdatedAt = now
		if err := s.store.UpdateClass(ctx, class); err != nil {
			return err
		}
	}
	return nil
}

// RolloverPreview monta a prévia do ano seguinte.
func (s *Service) RolloverPreview(ctx context.Context, actor Actor, fromYear int) (RolloverPreview, error) {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return RolloverPreview{}, err
	}
	if fromYear == 0 {
		fromYear = s.clock.Now().Year()
	}
	classes, err := s.ListClasses(ctx, actor, true, fromYear)
	if err != nil {
		return RolloverPreview{}, err
	}
	out := RolloverPreview{FromYear: fromYear, ToYear: fromYear + 1}
	for _, class := range classes {
		if class.PromotedTo != "" {
			continue
		}
		out.Classes = append(out.Classes, RolloverClass{ClassID: class.ID, Name: nextName(class), Grade: nextGrade(class.Grade)})
	}
	return out, nil
}

// RunRollover cria as turmas do ano seguinte.
func (s *Service) RunRollover(ctx context.Context, actor Actor, fromYear int, classes []RolloverClass, copyTeachers, copyStudents, endOld bool) error {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return err
	}
	now := s.clock.Now()
	for _, item := range classes {
		current, err := s.store.FindClass(ctx, actor.TenantID, item.ClassID)
		if err != nil {
			return ErrNotFound
		}
		if current.Year() != fromYear || current.PromotedTo != "" {
			return ErrConflict
		}
		next, err := classroom.New(sys.NewID(), actor.TenantID, item.Name, item.Grade, now)
		if err != nil {
			return wrap(err)
		}
		next.SchoolYear = fromYear + 1
		next.PromotedFrom = current.ID
		if copyTeachers {
			next.Teachers = append([]classroom.Assignment(nil), current.Teachers...)
			next.Coordinators = append([]string(nil), current.Coordinators...)
		}
		if err := s.store.InsertClass(ctx, *next); err != nil {
			return err
		}
		current.PromotedTo = next.ID
		current.UpdatedAt = now
		if endOld {
			_ = current.SetStatus(classroom.StatusEnded, now)
		}
		if err := s.store.UpdateClass(ctx, current); err != nil {
			return err
		}
		if copyStudents {
			enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
			if err != nil {
				return err
			}
			for _, en := range enrollments {
				if en.ClassID != current.ID || !en.IsActive() {
					continue
				}
				if err := en.End(student.ReasonYearClosed, now); err != nil {
					return err
				}
				if err := s.store.UpdateEnrollment(ctx, en); err != nil {
					return err
				}
				follow := en
				follow.ID = sys.NewID()
				follow.ClassID = next.ID
				follow.SchoolYear = next.Year()
				follow.Status = student.EnrollmentActive
				follow.StartedAt = now
				follow.EndedAt = time.Time{}
				follow.EndReason = ""
				if err := s.store.InsertEnrollment(ctx, follow); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func nextGrade(grade string) string {
	if grade == "5º ano" {
		return "6º ano"
	}
	if grade == "4º ano" {
		return "5º ano"
	}
	return grade
}

func nextName(class classroom.Class) string {
	if class.Name == "5º A" {
		return "6º A"
	}
	return class.Name
}
