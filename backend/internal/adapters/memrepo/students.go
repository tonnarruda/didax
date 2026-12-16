package memrepo

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Cadastro único do aluno e matrícula (SPEC-025), em memória.

func cloneStudent(s *student.Student) *student.Student { cp := *s; return &cp }

func cloneEnrollment(e *student.Enrollment) *student.Enrollment { cp := *e; return &cp }

// codeTakenLocked diz se outro aluno da escola já usa o código.
func (r *Repo) codeTakenLocked(s *student.Student) bool {
	key := s.CodeKey()
	if key == "" {
		return false
	}
	for _, o := range r.students {
		if o.TenantID == s.TenantID && o.ID != s.ID && o.CodeKey() == key {
			return true
		}
	}
	return false
}

// InsertStudent grava o aluno.
func (r *Repo) InsertStudent(_ context.Context, s *student.Student) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.students == nil {
		r.students = map[string]*student.Student{}
	}
	key := classKey(s.TenantID, s.ID)
	if _, ok := r.students[key]; ok {
		return lessonplan.Conflict("aluno já existe")
	}
	if r.codeTakenLocked(s) {
		return lessonplan.Conflict("já existe um aluno com este código de matrícula")
	}
	r.students[key] = cloneStudent(s)
	return nil
}

// UpdateStudent substitui o aluno.
func (r *Repo) UpdateStudent(_ context.Context, s *student.Student) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := classKey(s.TenantID, s.ID)
	if _, ok := r.students[key]; !ok {
		return lessonplan.NotFound("aluno não encontrado")
	}
	if r.codeTakenLocked(s) {
		return lessonplan.Conflict("já existe um aluno com este código de matrícula")
	}
	r.students[key] = cloneStudent(s)
	return nil
}

// FindStudent devolve o aluno da escola.
func (r *Repo) FindStudent(_ context.Context, tenantID, id string) (*student.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.students[classKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("aluno não encontrado")
	}
	return cloneStudent(s), nil
}

// FindStudentsByIDs devolve os alunos achados.
func (r *Repo) FindStudentsByIDs(_ context.Context, tenantID string, ids []string) ([]*student.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*student.Student, 0, len(ids))
	for _, id := range ids {
		if s, ok := r.students[classKey(tenantID, id)]; ok {
			out = append(out, cloneStudent(s))
		}
	}
	return out, nil
}

// ListStudents lista os alunos da escola por nome.
func (r *Repo) ListStudents(_ context.Context, tenantID string, f ports.StudentFilter) ([]*student.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	q := student.Key(f.Query)
	var ids map[string]bool
	if f.IDs != nil {
		ids = map[string]bool{}
		for _, id := range f.IDs {
			ids[id] = true
		}
	}
	out := make([]*student.Student, 0)
	for _, s := range r.students {
		if s.TenantID != tenantID || (f.Status != "" && s.Status != f.Status) || (ids != nil && !ids[s.ID]) {
			continue
		}
		if q != "" && !strings.Contains(s.NameKey(), q) && !strings.Contains(s.CodeKey(), q) && !strings.Contains(strings.ToLower(s.Email), q) {
			continue
		}
		out = append(out, cloneStudent(s))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].NameKey() != out[j].NameKey() {
			return out[i].NameKey() < out[j].NameKey()
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// FindStudentByCode acha o aluno pela chave do código.
func (r *Repo) FindStudentByCode(_ context.Context, tenantID, codeKey string) (*student.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, s := range r.students {
		if s.TenantID == tenantID && codeKey != "" && s.CodeKey() == codeKey {
			return cloneStudent(s), nil
		}
	}
	return nil, lessonplan.NotFound("aluno não encontrado")
}

// FindStudentsByNameKey lista os alunos ativos com o mesmo nome.
func (r *Repo) FindStudentsByNameKey(_ context.Context, tenantID, nameKey string) ([]*student.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*student.Student, 0)
	for _, s := range r.students {
		if s.TenantID == tenantID && s.IsActive() && s.NameKey() == nameKey {
			out = append(out, cloneStudent(s))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// InsertEnrollment grava a matrícula; segunda matrícula ativa do aluno no
// mesmo ano é Conflict (o índice único parcial do Mongo, MT-02).
func (r *Repo) InsertEnrollment(_ context.Context, e *student.Enrollment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.insertEnrollmentLocked(e)
}

func (r *Repo) insertEnrollmentLocked(e *student.Enrollment) error {
	if r.enrollments == nil {
		r.enrollments = map[string]*student.Enrollment{}
	}
	if e.IsActive() {
		for _, o := range r.enrollments {
			if o.TenantID == e.TenantID && o.StudentID == e.StudentID && o.SchoolYear == e.SchoolYear && o.IsActive() {
				return lessonplan.Conflict("o aluno já tem matrícula ativa neste ano letivo")
			}
		}
	}
	r.enrollments[classKey(e.TenantID, e.ID)] = cloneEnrollment(e)
	return nil
}

// UpdateEnrollment substitui a matrícula.
func (r *Repo) UpdateEnrollment(_ context.Context, e *student.Enrollment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := classKey(e.TenantID, e.ID)
	if _, ok := r.enrollments[key]; !ok {
		return lessonplan.NotFound("matrícula não encontrada")
	}
	if e.IsActive() {
		for k, o := range r.enrollments {
			if k != key && o.TenantID == e.TenantID && o.StudentID == e.StudentID && o.SchoolYear == e.SchoolYear && o.IsActive() {
				return lessonplan.Conflict("o aluno já tem matrícula ativa neste ano letivo")
			}
		}
	}
	r.enrollments[key] = cloneEnrollment(e)
	return nil
}

// FindEnrollment devolve a matrícula.
func (r *Repo) FindEnrollment(_ context.Context, tenantID, id string) (*student.Enrollment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.enrollments[classKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("matrícula não encontrada")
	}
	return cloneEnrollment(e), nil
}

func sortEnrollments(out []*student.Enrollment) {
	sort.Slice(out, func(i, j int) bool {
		if !out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].StartedAt.After(out[j].StartedAt)
		}
		return out[i].ID > out[j].ID
	})
}

// ListEnrollmentsByClasses devolve as matrículas dessas turmas.
func (r *Repo) ListEnrollmentsByClasses(_ context.Context, tenantID string, classIDs []string) ([]*student.Enrollment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	want := map[string]bool{}
	for _, id := range classIDs {
		want[id] = true
	}
	out := make([]*student.Enrollment, 0)
	for _, e := range r.enrollments {
		if e.TenantID == tenantID && want[e.ClassID] {
			out = append(out, cloneEnrollment(e))
		}
	}
	sortEnrollments(out)
	return out, nil
}

// ListEnrollmentsByStudent devolve o histórico do aluno.
func (r *Repo) ListEnrollmentsByStudent(_ context.Context, tenantID, studentID string) ([]*student.Enrollment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*student.Enrollment, 0)
	for _, e := range r.enrollments {
		if e.TenantID == tenantID && e.StudentID == studentID {
			out = append(out, cloneEnrollment(e))
		}
	}
	sortEnrollments(out)
	return out, nil
}

// ListActiveEnrollments devolve as matrículas ativas da escola.
func (r *Repo) ListActiveEnrollments(_ context.Context, tenantID string) ([]*student.Enrollment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*student.Enrollment, 0)
	for _, e := range r.enrollments {
		if e.TenantID == tenantID && e.IsActive() {
			out = append(out, cloneEnrollment(e))
		}
	}
	sortEnrollments(out)
	return out, nil
}

// hydrateLocked monta Class.Students a partir das matrículas (SPEC-025): a
// matrícula é a fonte; a turma nunca guarda a lista.
func (r *Repo) hydrateLocked(c *classroom.Class) {
	c.Students = []classroom.Student{}
	for _, e := range r.enrollments {
		if e.TenantID != c.TenantID || e.ClassID != c.ID || !e.CountsForClass() {
			continue
		}
		s, ok := r.students[classKey(e.TenantID, e.StudentID)]
		if !ok {
			continue
		}
		c.Students = append(c.Students, classroom.Student{ID: s.ID, Name: s.Name, Email: s.Email, CreatedAt: e.StartedAt})
	}
	sort.Slice(c.Students, func(i, j int) bool {
		a, b := student.Key(c.Students[i].Name), student.Key(c.Students[j].Name)
		if a != b {
			return a < b
		}
		return c.Students[i].ID < c.Students[j].ID
	})
}

// seedStudentsLocked é só do repositório em memória (testes): alunos postos
// em Class.Students na gravação viram cadastro + matrícula ativa, quando
// ainda não têm matrícula nesta turma. O Mongo ignora Class.Students ao
// gravar; em produção quem matricula é o serviço de matrícula.
func (r *Repo) seedStudentsLocked(c *classroom.Class) {
	if len(c.Students) == 0 {
		return
	}
	if r.students == nil {
		r.students = map[string]*student.Student{}
	}
	for _, st := range c.Students {
		known := false
		for _, e := range r.enrollments {
			if e.TenantID == c.TenantID && e.ClassID == c.ID && e.StudentID == st.ID {
				known = true
				break
			}
		}
		if known {
			continue
		}
		key := classKey(c.TenantID, st.ID)
		if _, ok := r.students[key]; !ok {
			r.students[key] = &student.Student{ID: st.ID, TenantID: c.TenantID, Name: st.Name, Email: st.Email,
				Status: student.StatusActive, CreatedAt: st.CreatedAt, UpdatedAt: st.CreatedAt}
		}
		e := &student.Enrollment{ID: "enr_" + c.ID + "_" + st.ID, TenantID: c.TenantID, StudentID: st.ID, ClassID: c.ID,
			SchoolYear: c.Year(), Status: student.EnrollmentActive, StartedAt: st.CreatedAt}
		if err := r.insertEnrollmentLocked(e); err != nil {
			// Fixture com o aluno em duas turmas do mesmo ano (o modelo antigo
			// de uma turma por disciplina): a segunda vira histórico da turma.
			e.Status, e.EndReason = student.EnrollmentEnded, student.ReasonYearClosed
			_ = r.insertEnrollmentLocked(e)
		}
	}
}

// ClassHasRecords diz se a turma tem dado ligado (TU-05).
func (r *Repo) ClassHasRecords(_ context.Context, tenantID, classID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, e := range r.enrollments {
		if e.TenantID == tenantID && e.ClassID == classID {
			return true, nil
		}
	}
	for _, a := range r.attendance {
		if a.TenantID == tenantID && a.ClassID == classID {
			return true, nil
		}
	}
	for _, c := range r.closures {
		if c.TenantID == tenantID && c.ClassID == classID {
			return true, nil
		}
	}
	for _, a := range r.assessments {
		if a.TenantID == tenantID && containsID(a.ClassIDs, classID) {
			return true, nil
		}
	}
	for _, m := range r.materials {
		if m.TenantID == tenantID && containsID(m.ClassIDs, classID) {
			return true, nil
		}
	}
	for _, p := range r.plans {
		if p.TenantID == tenantID && containsID(p.Info.ClassIDs, classID) {
			return true, nil
		}
	}
	for _, ev := range r.events {
		if ev.TenantID == tenantID && ev.ClassID == classID {
			return true, nil
		}
	}
	for _, o := range r.observations {
		if o.TenantID == tenantID && o.ClassID == classID {
			return true, nil
		}
	}
	for _, it := range r.interventions {
		if it.TenantID == tenantID && it.ClassID == classID {
			return true, nil
		}
	}
	return false, nil
}

func containsID(list []string, id string) bool {
	for _, v := range list {
		if v == id {
			return true
		}
	}
	return false
}
