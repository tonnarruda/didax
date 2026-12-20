package campus

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// CreateStudent cadastra o aluno na escola.
func (s *Service) CreateStudent(ctx context.Context, actor Actor, in student.Input) (student.Student, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return student.Student{}, err
	}
	item, err := student.New(sys.NewID(), actor.TenantID, in, s.clock.Now())
	if err != nil {
		return student.Student{}, wrap(err)
	}
	if err := s.store.InsertStudent(ctx, *item); err != nil {
		return student.Student{}, err
	}
	return *item, nil
}

// ListStudents lista o cadastro da escola.
func (s *Service) ListStudents(ctx context.Context, actor Actor) ([]student.Student, error) {
	if err := s.allow(actor, access.Student, access.View); err != nil {
		return nil, err
	}
	items, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	if actor.role() != identity.RoleCoordinator && actor.role() != identity.RoleProfessor {
		return items, nil
	}
	classes, err := s.ListClasses(ctx, actor, true, 0)
	if err != nil {
		return nil, err
	}
	visible := map[string]bool{}
	enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	allowedClass := map[string]bool{}
	for _, class := range classes {
		allowedClass[class.ID] = true
	}
	for _, item := range enrollments {
		if item.IsActive() && allowedClass[item.ClassID] {
			visible[item.StudentID] = true
		}
	}
	out := make([]student.Student, 0, len(items))
	for _, item := range items {
		if actor.role() == identity.RoleCoordinator && !visible[item.ID] {
			// coordenação sem recorte vê todos; com recorte, só os das turmas
			scope, _ := s.store.CoordinatorScope(ctx, actor.TenantID, actor.UserID)
			if len(scope) == 0 {
				out = append(out, item)
			} else if visible[item.ID] {
				out = append(out, item)
			}
			continue
		}
		if actor.role() == identity.RoleProfessor && !visible[item.ID] {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// GetStudent devolve a ficha do aluno.
func (s *Service) GetStudent(ctx context.Context, actor Actor, id string) (student.Student, []student.Enrollment, error) {
	if err := s.allow(actor, access.Student, access.View); err != nil {
		return student.Student{}, nil, err
	}
	item, err := s.store.FindStudent(ctx, actor.TenantID, id)
	if err != nil {
		return student.Student{}, nil, ErrNotFound
	}
	all, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return student.Student{}, nil, err
	}
	history := make([]student.Enrollment, 0)
	for _, en := range all {
		if en.StudentID == id {
			history = append(history, en)
		}
	}
	return item, history, nil
}

// UpdateStudent altera a ficha ou encerra o aluno na escola.
func (s *Service) UpdateStudent(ctx context.Context, actor Actor, id string, in student.Input, status student.Status) (student.Student, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return student.Student{}, err
	}
	item, err := s.store.FindStudent(ctx, actor.TenantID, id)
	if err != nil {
		return student.Student{}, ErrNotFound
	}
	if in.Name != "" || in.Email != "" || in.RegistrationCode != "" {
		if in.Name == "" {
			in.Name = item.Name
		}
		if err := item.Apply(in, s.clock.Now()); err != nil {
			return student.Student{}, wrap(err)
		}
	}
	if status == student.StatusInactive || status == student.StatusActive {
		item.Status = status
		item.UpdatedAt = s.clock.Now()
	}
	if err := s.store.UpdateStudent(ctx, item); err != nil {
		return student.Student{}, err
	}
	return item, nil
}

// Enroll matricula alunos na turma.
func (s *Service) Enroll(ctx context.Context, actor Actor, classID string, studentIDs []string) ([]student.Enrollment, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return nil, err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if err := class.EnsureActive(); err != nil {
		return nil, ErrConflict
	}
	now := s.clock.Now()
	out := make([]student.Enrollment, 0, len(studentIDs))
	for _, studentID := range studentIDs {
		st, err := s.store.FindStudent(ctx, actor.TenantID, studentID)
		if err != nil || !st.IsActive() {
			return nil, ErrNotFound
		}
		if current, ok := s.activeEnrollment(ctx, actor.TenantID, studentID, class.Year()); ok {
			if current.ClassID == classID {
				out = append(out, current)
				continue
			}
			return nil, ErrConflict
		}
		en := student.Enrollment{
			ID: sys.NewID(), TenantID: actor.TenantID, StudentID: studentID, ClassID: classID,
			SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now,
		}
		if err := s.store.InsertEnrollment(ctx, en); err != nil {
			return nil, err
		}
		out = append(out, en)
	}
	return out, nil
}

// Transfer troca a turma do aluno no mesmo ano.
func (s *Service) Transfer(ctx context.Context, actor Actor, enrollmentID, toClassID string) (student.Enrollment, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return student.Enrollment{}, err
	}
	en, err := s.store.FindEnrollment(ctx, actor.TenantID, enrollmentID)
	if err != nil {
		return student.Enrollment{}, ErrNotFound
	}
	dest, err := s.GetClass(ctx, actor, toClassID)
	if err != nil {
		return student.Enrollment{}, err
	}
	if err := dest.EnsureActive(); err != nil {
		return student.Enrollment{}, ErrConflict
	}
	if dest.Year() != en.SchoolYear {
		return student.Enrollment{}, ErrValidation
	}
	now := s.clock.Now()
	if err := en.End(student.ReasonTransferred, now); err != nil {
		return student.Enrollment{}, wrap(err)
	}
	if err := s.store.UpdateEnrollment(ctx, en); err != nil {
		return student.Enrollment{}, err
	}
	next := student.Enrollment{
		ID: sys.NewID(), TenantID: actor.TenantID, StudentID: en.StudentID, ClassID: toClassID,
		SchoolYear: en.SchoolYear, Status: student.EnrollmentActive, StartedAt: now,
	}
	if err := s.store.InsertEnrollment(ctx, next); err != nil {
		return student.Enrollment{}, err
	}
	return next, nil
}

// EndEnrollment encerra a matrícula.
func (s *Service) EndEnrollment(ctx context.Context, actor Actor, enrollmentID string, reason student.EndReason) (student.Enrollment, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return student.Enrollment{}, err
	}
	en, err := s.store.FindEnrollment(ctx, actor.TenantID, enrollmentID)
	if err != nil {
		return student.Enrollment{}, ErrNotFound
	}
	if err := en.End(reason, s.clock.Now()); err != nil {
		return student.Enrollment{}, wrap(err)
	}
	if err := s.store.UpdateEnrollment(ctx, en); err != nil {
		return student.Enrollment{}, err
	}
	return en, nil
}

// InviteStudent cria a conta pendente e emite o convite.
func (s *Service) InviteStudent(ctx context.Context, actor Actor, studentID string) (InviteLink, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return InviteLink{}, err
	}
	st, err := s.store.FindStudent(ctx, actor.TenantID, studentID)
	if err != nil {
		return InviteLink{}, ErrNotFound
	}
	return s.ensureAccountInvite(ctx, actor.TenantID, st.UserID, st.Name, st.Email, identity.RoleStudent, func(userID string) error {
		st.UserID = userID
		st.UpdatedAt = s.clock.Now()
		return s.store.UpdateStudent(ctx, st)
	})
}

// InviteClassStudents convida todos os alunos da turma ainda sem acesso ativo.
func (s *Service) InviteClassStudents(ctx context.Context, actor Actor, classID string) ([]InviteLink, error) {
	if err := s.allow(actor, access.Student, access.Manage); err != nil {
		return nil, err
	}
	if _, err := s.GetClass(ctx, actor, classID); err != nil {
		return nil, err
	}
	enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []InviteLink{}
	for _, en := range enrollments {
		if en.ClassID != classID || !en.IsActive() {
			continue
		}
		invite, err := s.InviteStudent(ctx, actor, en.StudentID)
		if err != nil {
			return nil, err
		}
		out = append(out, invite)
	}
	return out, nil
}

func (s *Service) activeEnrollment(ctx context.Context, tenantID, studentID string, year int) (student.Enrollment, bool) {
	items, err := s.store.ListEnrollments(ctx, tenantID)
	if err != nil {
		return student.Enrollment{}, false
	}
	for _, item := range items {
		if item.StudentID == studentID && item.SchoolYear == year && item.IsActive() {
			return item, true
		}
	}
	return student.Enrollment{}, false
}

func (s *Service) ensureAccountInvite(ctx context.Context, tenantID, userID, name, email string, role identity.Role, bind func(string) error) (InviteLink, error) {
	if userID != "" {
		user, err := s.store.FindUserInTenant(ctx, tenantID, userID)
		if err == nil && user.Status == identity.StatusActive {
			return InviteLink{}, ErrConflict
		}
	} else {
		userID = sys.NewID()
		loginEmail := identity.NormalizeEmail(email)
		username := ""
		if loginEmail == "" {
			username = usernameFromName(name)
			base := username
			for i := 2; ; i++ {
				if _, err := s.store.FindUserByTenantLogin(ctx, tenantID, username); err != nil {
					break
				}
				username = fmt.Sprintf("%s%d", base, i)
			}
		}
		user := identity.User{
			ID: userID, TenantID: tenantID, Email: loginEmail, Username: username,
			Name: name, Role: role, Status: identity.StatusPending,
		}
		if err := s.store.InsertUser(ctx, user); err != nil {
			return InviteLink{}, err
		}
		if bind != nil {
			if err := bind(userID); err != nil {
				return InviteLink{}, err
			}
		}
	}
	issued, err := s.auth.IssueInvite(ctx, tenantID, userID)
	if err != nil {
		return InviteLink{}, err
	}
	user, err := s.store.FindUserInTenant(ctx, tenantID, userID)
	if err != nil {
		return InviteLink{}, err
	}
	return InviteLink{UserID: user.ID, Name: user.Name, Login: user.Login(), Token: issued.Token, ExpiresAt: issued.ExpiresAt}, nil
}
