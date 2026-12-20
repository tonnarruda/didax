package memory

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// ListUsersByRole lista as contas da escola com o papel pedido.
func (s *Store) ListUsersByRole(_ context.Context, tenantID string, role identity.Role) ([]identity.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []identity.User{}
	for _, user := range s.users {
		if user.TenantID == tenantID && user.Role == role {
			out = append(out, user)
		}
	}
	return out, nil
}

// InsertClass grava a turma da escola.
func (s *Store) InsertClass(_ context.Context, value classroom.Class) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !sys.ValidID(value.ID) || !sys.ValidID(value.TenantID) {
		return fmt.Errorf("id da turma deve ser UUID")
	}
	s.classes[value.ID] = value
	return nil
}

// UpdateClass substitui a turma.
func (s *Store) UpdateClass(_ context.Context, value classroom.Class) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.classes[value.ID]; !ok {
		return ErrNotFound
	}
	s.classes[value.ID] = value
	return nil
}

// FindClass busca a turma dentro da escola.
func (s *Store) FindClass(_ context.Context, tenantID, id string) (classroom.Class, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.classes[id]
	if !ok || value.TenantID != tenantID {
		return classroom.Class{}, ErrNotFound
	}
	return value, nil
}

// ListClasses lista as turmas da escola.
func (s *Store) ListClasses(_ context.Context, tenantID string) ([]classroom.Class, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []classroom.Class{}
	for _, value := range s.classes {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// InsertStudent grava o aluno.
func (s *Store) InsertStudent(_ context.Context, value student.Student) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.students[value.ID] = value
	return nil
}

// UpdateStudent substitui o aluno.
func (s *Store) UpdateStudent(_ context.Context, value student.Student) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.students[value.ID]; !ok {
		return ErrNotFound
	}
	s.students[value.ID] = value
	return nil
}

// FindStudent busca o aluno na escola.
func (s *Store) FindStudent(_ context.Context, tenantID, id string) (student.Student, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.students[id]
	if !ok || value.TenantID != tenantID {
		return student.Student{}, ErrNotFound
	}
	return value, nil
}

// ListStudents lista os alunos da escola.
func (s *Store) ListStudents(_ context.Context, tenantID string) ([]student.Student, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []student.Student{}
	for _, value := range s.students {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// InsertEnrollment grava a matrícula.
func (s *Store) InsertEnrollment(_ context.Context, value student.Enrollment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enrollments[value.ID] = value
	return nil
}

// UpdateEnrollment substitui a matrícula.
func (s *Store) UpdateEnrollment(_ context.Context, value student.Enrollment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.enrollments[value.ID]; !ok {
		return ErrNotFound
	}
	s.enrollments[value.ID] = value
	return nil
}

// FindEnrollment busca a matrícula na escola.
func (s *Store) FindEnrollment(_ context.Context, tenantID, id string) (student.Enrollment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.enrollments[id]
	if !ok || value.TenantID != tenantID {
		return student.Enrollment{}, ErrNotFound
	}
	return value, nil
}

// ListEnrollments lista as matrículas da escola.
func (s *Store) ListEnrollments(_ context.Context, tenantID string) ([]student.Enrollment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []student.Enrollment{}
	for _, value := range s.enrollments {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// SaveTerm grava o ano letivo.
func (s *Store) SaveTerm(_ context.Context, value term.Term) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.terms[fmt.Sprintf("%s:%d", value.TenantID, value.Year)] = value
	return nil
}

// FindTerm busca o ano letivo.
func (s *Store) FindTerm(_ context.Context, tenantID string, year int) (term.Term, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.terms[fmt.Sprintf("%s:%d", tenantID, year)]
	if !ok {
		return term.Term{}, ErrNotFound
	}
	return value, nil
}

// SaveAttendance grava a chamada, substituindo a mesma turma, disciplina e data.
func (s *Store) SaveAttendance(_ context.Context, value attendance.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, current := range s.attendance {
		if current.TenantID == value.TenantID && current.ClassID == value.ClassID && current.Subject == value.Subject && current.Date == value.Date {
			value.ID = current.ID
			value.CreatedAt = current.CreatedAt
			delete(s.attendance, id)
			break
		}
	}
	s.attendance[value.ID] = value
	return nil
}

// ListAttendance lista as chamadas da turma.
func (s *Store) ListAttendance(_ context.Context, tenantID, classID string) ([]attendance.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []attendance.Session{}
	for _, value := range s.attendance {
		if value.TenantID == tenantID && value.ClassID == classID {
			out = append(out, value)
		}
	}
	return out, nil
}

func closureKey(tenantID, classID, periodID, subject string) string {
	return tenantID + ":" + classID + ":" + periodID + ":" + subject
}

// SaveClosure grava o fechamento do diário.
func (s *Store) SaveClosure(_ context.Context, value gradebook.Closure) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closures[closureKey(value.TenantID, value.ClassID, value.PeriodID, value.Subject)] = value
	return nil
}

// FindClosure busca o fechamento do diário.
func (s *Store) FindClosure(_ context.Context, tenantID, classID, periodID, subject string) (gradebook.Closure, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.closures[closureKey(tenantID, classID, periodID, subject)]
	if !ok {
		return gradebook.Closure{}, ErrNotFound
	}
	return value, nil
}

// InsertObservation grava a observação.
func (s *Store) InsertObservation(_ context.Context, value observation.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.observations[value.ID] = value
	return nil
}

// UpdateObservation substitui a observação.
func (s *Store) UpdateObservation(_ context.Context, value observation.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.observations[value.ID]; !ok {
		return ErrNotFound
	}
	s.observations[value.ID] = value
	return nil
}

// FindObservation busca a observação na escola.
func (s *Store) FindObservation(_ context.Context, tenantID, id string) (observation.Observation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.observations[id]
	if !ok || value.TenantID != tenantID {
		return observation.Observation{}, ErrNotFound
	}
	return value, nil
}

// ListObservations lista as observações do aluno na turma.
func (s *Store) ListObservations(_ context.Context, tenantID, classID, studentID string) ([]observation.Observation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []observation.Observation{}
	for _, value := range s.observations {
		if value.TenantID == tenantID && value.ClassID == classID && value.StudentID == studentID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeleteObservation apaga a observação da escola.
func (s *Store) DeleteObservation(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.observations[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.observations, id)
	return nil
}

// SaveCoordinatorScope grava o recorte de turmas do coordenador.
func (s *Store) SaveCoordinatorScope(_ context.Context, tenantID, coordinatorID string, classIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.coordScope[tenantID+":"+coordinatorID] = append([]string(nil), classIDs...)
	return nil
}

// CoordinatorScope devolve o recorte. Vazio significa a escola inteira.
func (s *Store) CoordinatorScope(_ context.Context, tenantID, coordinatorID string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]string(nil), s.coordScope[tenantID+":"+coordinatorID]...), nil
}
