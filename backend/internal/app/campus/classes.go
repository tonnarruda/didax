package campus

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// CreateClass cria a turma da escola.
func (s *Service) CreateClass(ctx context.Context, actor Actor, name, grade string, year int) (classroom.Class, error) {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return classroom.Class{}, err
	}
	now := s.clock.Now()
	if year == 0 {
		year = now.Year()
	}
	if year != now.Year() && year != now.Year()+1 {
		return classroom.Class{}, ErrValidation
	}
	class, err := classroom.New(sys.NewID(), actor.TenantID, name, grade, now)
	if err != nil {
		return classroom.Class{}, wrap(err)
	}
	class.SchoolYear = year
	if err := s.store.InsertClass(ctx, *class); err != nil {
		return classroom.Class{}, err
	}
	return *class, nil
}

// ListClasses lista as turmas visíveis ao ator.
func (s *Service) ListClasses(ctx context.Context, actor Actor, archived bool, year int) ([]classroom.Class, error) {
	if err := s.allow(actor, access.Class, access.View); err != nil {
		return nil, err
	}
	items, err := s.store.ListClasses(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	if year == 0 {
		year = s.clock.Now().Year()
	}
	out := make([]classroom.Class, 0, len(items))
	for _, item := range items {
		if item.Year() != year {
			continue
		}
		if !archived && item.Status == classroom.StatusArchived {
			continue
		}
		ok, err := s.seesClass(ctx, actor, item)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, item)
		}
	}
	return out, nil
}

// GetClass devolve a turma se o ator puder vê-la.
func (s *Service) GetClass(ctx context.Context, actor Actor, id string) (classroom.Class, error) {
	if err := s.allow(actor, access.Class, access.View); err != nil {
		return classroom.Class{}, err
	}
	class, err := s.store.FindClass(ctx, actor.TenantID, id)
	if err != nil {
		return classroom.Class{}, ErrNotFound
	}
	ok, err := s.seesClass(ctx, actor, class)
	if err != nil {
		return classroom.Class{}, err
	}
	if !ok {
		return classroom.Class{}, ErrNotFound
	}
	return class, nil
}

// UpdateClass altera nome e série.
func (s *Service) UpdateClass(ctx context.Context, actor Actor, id, name, grade string) (classroom.Class, error) {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return classroom.Class{}, err
	}
	class, err := s.GetClass(ctx, actor, id)
	if err != nil {
		return classroom.Class{}, err
	}
	if err := class.Rename(name, grade, s.clock.Now()); err != nil {
		return classroom.Class{}, wrap(err)
	}
	if err := s.store.UpdateClass(ctx, class); err != nil {
		return classroom.Class{}, err
	}
	return class, nil
}

// SetClassStatus encerra, arquiva ou reabre a turma.
func (s *Service) SetClassStatus(ctx context.Context, actor Actor, id string, status classroom.Status) (classroom.Class, error) {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return classroom.Class{}, err
	}
	class, err := s.GetClass(ctx, actor, id)
	if err != nil {
		return classroom.Class{}, err
	}
	if err := class.SetStatus(status, s.clock.Now()); err != nil {
		return classroom.Class{}, wrap(err)
	}
	if err := s.store.UpdateClass(ctx, class); err != nil {
		return classroom.Class{}, err
	}
	return class, nil
}

// AssignTeacher vincula o professor à disciplina da turma.
func (s *Service) AssignTeacher(ctx context.Context, actor Actor, classID, teacherID, subject string) error {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return err
	}
	if err := class.EnsureActive(); err != nil {
		return ErrConflict
	}
	teacher, err := s.store.FindUserInTenant(ctx, actor.TenantID, teacherID)
	if err != nil || teacher.Role != identity.RoleProfessor {
		return ErrNotFound
	}
	if err := class.Assign(teacherID, subject, s.clock.Now()); err != nil {
		return wrap(err)
	}
	return s.store.UpdateClass(ctx, class)
}

// UnassignTeacher tira a disciplina da turma.
func (s *Service) UnassignTeacher(ctx context.Context, actor Actor, classID, subject string) error {
	if err := s.allow(actor, access.Class, access.Organize); err != nil {
		return err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return err
	}
	if err := class.Unassign(subject, s.clock.Now()); err != nil {
		return wrap(err)
	}
	return s.store.UpdateClass(ctx, class)
}

func (s *Service) seesClass(ctx context.Context, actor Actor, class classroom.Class) (bool, error) {
	if class.TenantID != actor.TenantID {
		return false, nil
	}
	role := actor.role()
	switch role {
	case identity.RoleAdmin, identity.RoleDirector:
		return true, nil
	case identity.RoleProfessor:
		return class.HasTeacher(actor.UserID), nil
	case identity.RoleCoordinator:
		scope, err := s.store.CoordinatorScope(ctx, actor.TenantID, actor.UserID)
		if err != nil {
			return false, err
		}
		if len(scope) == 0 {
			return true, nil
		}
		return class.HasCoordinator(actor.UserID) || contains(scope, class.ID), nil
	case identity.RoleStudent:
		enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
		if err != nil {
			return false, err
		}
		students, err := s.store.ListStudents(ctx, actor.TenantID)
		if err != nil {
			return false, err
		}
		studentID := ""
		for _, item := range students {
			if item.UserID == actor.UserID || item.ID == actor.UserID {
				studentID = item.ID
				break
			}
		}
		for _, item := range enrollments {
			if item.StudentID == studentID && item.ClassID == class.ID && item.IsActive() {
				return true, nil
			}
		}
		return false, nil
	default:
		return false, nil
	}
}

func contains(items []string, id string) bool {
	for _, item := range items {
		if item == id {
			return true
		}
	}
	return false
}

func usernameFromName(name string) string {
	parts := strings.Fields(strings.ToLower(name))
	if len(parts) == 0 {
		return "aluno"
	}
	clean := func(v string) string {
		var b strings.Builder
		for _, r := range v {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	first := clean(parts[0])
	last := clean(parts[len(parts)-1])
	if first == "" {
		return "aluno"
	}
	if last == "" || last == first {
		return first
	}
	return first + "." + last
}
