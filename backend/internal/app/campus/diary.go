package campus

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// GetTerm devolve o ano letivo, criando o padrão se ainda não houver.
func (s *Service) GetTerm(ctx context.Context, actor Actor, year int) (term.Term, error) {
	if err := s.allow(actor, access.Term, access.View); err != nil {
		return term.Term{}, err
	}
	if year == 0 {
		year = s.clock.Now().Year()
	}
	item, err := s.store.FindTerm(ctx, actor.TenantID, year)
	if err == nil {
		return item, nil
	}
	def := term.Default(actor.TenantID, year)
	return *def, nil
}

// SaveTerm grava os períodos do ano letivo.
func (s *Service) SaveTerm(ctx context.Context, actor Actor, value term.Term) error {
	if err := s.allow(actor, access.Term, access.Manage); err != nil {
		return err
	}
	value.TenantID = actor.TenantID
	if err := value.Validate(); err != nil {
		return wrap(err)
	}
	value.UpdatedAt = s.clock.Now()
	return s.store.SaveTerm(ctx, value)
}

// SaveAttendance grava a chamada da disciplina.
func (s *Service) SaveAttendance(ctx context.Context, actor Actor, classID, subject, date string, marks []AttendanceMark) error {
	if err := s.allow(actor, access.Attendance, access.Manage); err != nil {
		return err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return err
	}
	if actor.role() == identity.RoleProfessor && !class.Teaches(actor.UserID, subject) && !(subject == "" && class.HasTeacher(actor.UserID)) {
		return ErrForbidden
	}
	clean := make([]attendance.Mark, len(marks))
	for i, mark := range marks {
		clean[i] = attendance.Mark{StudentID: mark.StudentID, Present: mark.Present}
	}
	session, err := attendance.New(sys.NewID(), actor.TenantID, classID, subject, actor.UserID, date, clean, s.clock.Now())
	if err != nil {
		return wrap(err)
	}
	return s.store.SaveAttendance(ctx, *session)
}

// ListAttendance lista as chamadas da turma.
func (s *Service) ListAttendance(ctx context.Context, actor Actor, classID string) ([]attendance.Session, error) {
	if err := s.allow(actor, access.Attendance, access.View); err != nil {
		if actor.role() != identity.RoleDirector {
			return nil, err
		}
	}
	if _, err := s.GetClass(ctx, actor, classID); err != nil {
		return nil, err
	}
	return s.store.ListAttendance(ctx, actor.TenantID, classID)
}

// Gradebook monta o diário da disciplina no período.
func (s *Service) Gradebook(ctx context.Context, actor Actor, classID, periodID, subject string) (GradebookView, error) {
	if err := s.allow(actor, access.Gradebook, access.View); err != nil {
		return GradebookView{}, err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return GradebookView{}, err
	}
	if actor.role() == identity.RoleProfessor && subject != "" && !class.Teaches(actor.UserID, subject) {
		return GradebookView{}, ErrForbidden
	}
	status := string(gradebook.StatusOpen)
	if closure, err := s.store.FindClosure(ctx, actor.TenantID, classID, periodID, subject); err == nil && closure.IsClosed() {
		status = string(gradebook.StatusClosed)
	}
	students, err := s.roster(ctx, actor.TenantID, classID)
	if err != nil {
		return GradebookView{}, err
	}
	sessions, err := s.store.ListAttendance(ctx, actor.TenantID, classID)
	if err != nil {
		return GradebookView{}, err
	}
	view := GradebookView{ClassID: classID, Subject: subject, PeriodID: periodID, Status: status}
	for _, st := range students {
		row := GradebookStudent{StudentID: st.ID, Name: st.Name}
		for _, session := range sessions {
			if subject != "" && session.Subject != subject {
				continue
			}
			for _, mark := range session.Marks {
				if mark.StudentID != st.ID {
					continue
				}
				row.Sessions++
				if mark.Present {
					row.Present++
				}
			}
		}
		if row.Sessions > 0 {
			pct := float64(row.Present) * 100 / float64(row.Sessions)
			row.Attendance = &pct
		}
		view.Students = append(view.Students, row)
	}
	return view, nil
}

// CloseGradebook fecha o período da disciplina.
func (s *Service) CloseGradebook(ctx context.Context, actor Actor, classID, periodID, subject string) error {
	if err := s.allow(actor, access.Gradebook, access.Close); err != nil {
		return err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return err
	}
	if actor.role() == identity.RoleProfessor && !class.Teaches(actor.UserID, subject) {
		return ErrForbidden
	}
	closure, err := s.store.FindClosure(ctx, actor.TenantID, classID, periodID, subject)
	if err != nil {
		closure = gradebook.Closure{TenantID: actor.TenantID, ClassID: classID, Subject: subject, PeriodID: periodID, Status: gradebook.StatusOpen}
	}
	if err := closure.Close(actor.UserID, actor.Name, s.clock.Now()); err != nil {
		return wrap(err)
	}
	return s.store.SaveClosure(ctx, closure)
}

// ReopenGradebook reabre o período com motivo.
func (s *Service) ReopenGradebook(ctx context.Context, actor Actor, classID, periodID, subject, reason string) error {
	if err := s.allow(actor, access.Gradebook, access.Reopen); err != nil {
		return err
	}
	if _, err := s.GetClass(ctx, actor, classID); err != nil {
		return err
	}
	closure, err := s.store.FindClosure(ctx, actor.TenantID, classID, periodID, subject)
	if err != nil {
		return ErrNotFound
	}
	if err := closure.ReopenPeriod(actor.UserID, actor.Name, reason, s.clock.Now()); err != nil {
		return wrap(err)
	}
	return s.store.SaveClosure(ctx, closure)
}

// AddObservation registra a observação do aluno.
func (s *Service) AddObservation(ctx context.Context, actor Actor, classID, studentID, text string) (observation.Observation, error) {
	if err := s.allow(actor, access.Observation, access.Manage); err != nil {
		return observation.Observation{}, err
	}
	class, err := s.GetClass(ctx, actor, classID)
	if err != nil {
		return observation.Observation{}, err
	}
	if actor.role() == identity.RoleProfessor && !class.HasTeacher(actor.UserID) {
		return observation.Observation{}, ErrForbidden
	}
	item, err := observation.New(sys.NewID(), actor.TenantID, classID, studentID, observation.Author{
		ID: actor.UserID, Name: actor.Name, Role: actor.role(),
	}, text, s.clock.Now())
	if err != nil {
		return observation.Observation{}, wrap(err)
	}
	if err := s.store.InsertObservation(ctx, *item); err != nil {
		return observation.Observation{}, err
	}
	return *item, nil
}

// ListObservations lista as observações do aluno na turma.
func (s *Service) ListObservations(ctx context.Context, actor Actor, classID, studentID string) ([]observation.Observation, error) {
	if err := s.allow(actor, access.Observation, access.View); err != nil {
		return nil, err
	}
	if _, err := s.GetClass(ctx, actor, classID); err != nil {
		return nil, err
	}
	return s.store.ListObservations(ctx, actor.TenantID, classID, studentID)
}

func (s *Service) roster(ctx context.Context, tenantID, classID string) ([]studentRow, error) {
	enrollments, err := s.store.ListEnrollments(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := []studentRow{}
	for _, en := range enrollments {
		if en.ClassID != classID || !en.IsActive() {
			continue
		}
		st, err := s.store.FindStudent(ctx, tenantID, en.StudentID)
		if err != nil {
			continue
		}
		out = append(out, studentRow{ID: st.ID, Name: st.Name})
	}
	return out, nil
}

type studentRow struct {
	ID   string
	Name string
}
