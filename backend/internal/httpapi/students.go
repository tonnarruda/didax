package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
)

// Cadastro único do aluno, matrícula e convite de professor pela escola
// (SPEC-025 AL, MT, AA, PF).

type studentRowResponse struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	RegistrationCode string `json:"registration_code"`
	Email            string `json:"email"`
	Status           string `json:"status"`
	Anonymized       bool   `json:"anonymized,omitempty"`
	// Access: none, pending, active, disabled.
	Access string `json:"access"`
	// Enrollment é a matrícula ativa no ano; null sem turma.
	Enrollment *enrollmentResponse `json:"enrollment"`
	CreatedAt  time.Time           `json:"created_at"`
}

type enrollmentResponse struct {
	ID         string     `json:"id"`
	StudentID  string     `json:"student_id"`
	ClassID    string     `json:"class_id"`
	ClassName  string     `json:"class_name"`
	SchoolYear int        `json:"school_year"`
	Status     string     `json:"status"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at"`
	EndReason  string     `json:"end_reason,omitempty"`
}

func newEnrollmentResponse(e *student.Enrollment, className string) *enrollmentResponse {
	if e == nil {
		return nil
	}
	out := &enrollmentResponse{ID: e.ID, StudentID: e.StudentID, ClassID: e.ClassID, ClassName: className, SchoolYear: e.SchoolYear,
		Status: string(e.Status), StartedAt: e.StartedAt.UTC(), EndReason: string(e.EndReason)}
	if !e.EndedAt.IsZero() {
		t := e.EndedAt.UTC()
		out.EndedAt = &t
	}
	return out
}

func newStudentRow(r classes.StudentRow) studentRowResponse {
	st := r.Student
	return studentRowResponse{ID: st.ID, Name: st.Name, RegistrationCode: st.RegistrationCode, Email: st.Email,
		Status: string(st.Status), Access: r.Access, Enrollment: newEnrollmentResponse(r.Enrollment, r.ClassName),
		Anonymized: privacy.IsAlias(st.Name), CreatedAt: st.CreatedAt.UTC()}
}

func (s *Server) studentsOff(w http.ResponseWriter, r *http.Request) bool {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return true
	}
	return false
}

// listStudents é GET /v1/school/students (AL-04).
func (s *Server) listStudents(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	q := r.URL.Query()
	year := 0
	if v := q.Get("year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "invalid"}))
			return
		}
		year = n
	}
	rows, err := s.classes.ListStudents(r.Context(), actorFrom(r.Context()), classes.StudentListFilter{
		Query: q.Get("q"), Status: student.Status(q.Get("status")), ClassID: q.Get("class_id"), NoClass: q.Get("no_class") == "1", Year: year,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]studentRowResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, newStudentRow(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type studentRequest struct {
	Name             string `json:"name"`
	RegistrationCode string `json:"registration_code"`
	Email            string `json:"email"`
	ConfirmDuplicate bool   `json:"confirm_duplicate"`
}

// createStudent é POST /v1/school/students (AL-01..AL-03). Homônimo ativo sem
// confirm_duplicate volta 409 com os candidatos.
func (s *Server) createStudent(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	var req studentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	st, err := s.classes.CreateStudent(r.Context(), actorFrom(r.Context()), classes.StudentInput{
		Name: req.Name, RegistrationCode: req.RegistrationCode, Email: req.Email, ConfirmDuplicate: req.ConfirmDuplicate,
	})
	var dup *classes.DuplicateError
	if errors.As(err, &dup) {
		items := make([]studentRowResponse, 0, len(dup.Candidates))
		for _, c := range dup.Candidates {
			items = append(items, newStudentRow(c))
		}
		writeJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"code": "possible_duplicate", "message": dup.Error(), "candidates": items,
		}})
		return
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newStudentRow(classes.StudentRow{Student: st, Access: classes.AccessNone}))
}

// getStudent é GET /v1/school/students/{id}: o aluno e o histórico.
func (s *Server) getStudent(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	d, err := s.classes.GetStudent(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	history := make([]*enrollmentResponse, 0, len(d.History))
	for _, h := range d.History {
		history = append(history, newEnrollmentResponse(h.Enrollment, h.ClassName))
	}
	writeJSON(w, http.StatusOK, struct {
		studentRowResponse
		History []*enrollmentResponse `json:"history"`
	}{newStudentRow(d.StudentRow), history})
}

// updateStudent é PATCH /v1/school/students/{id} (AL-04, AL-05).
func (s *Server) updateStudent(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	var req struct {
		Name             *string `json:"name"`
		RegistrationCode *string `json:"registration_code"`
		Email            *string `json:"email"`
		Status           *string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p := classes.StudentPatch{Name: req.Name, RegistrationCode: req.RegistrationCode, Email: req.Email}
	if req.Status != nil {
		st := student.Status(*req.Status)
		p.Status = &st
	}
	actor := actorFrom(r.Context())
	if _, err := s.classes.UpdateStudent(r.Context(), actor, r.PathValue("id"), p); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.getStudent(w, r)
}

// studentAccessByID é POST /v1/school/students/{id}/access (AA-02).
func (s *Server) studentAccessByID(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	inv, err := s.classes.StudentAccessByID(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, studentInvite(s.schoolBase(r.Context(), base, actorFrom(r.Context()).TenantID), inv))
}

type enrollResultResponse struct {
	StudentID  string              `json:"student_id"`
	Name       string              `json:"name"`
	Outcome    string              `json:"outcome"`
	Enrollment *enrollmentResponse `json:"enrollment"`
}

// enrollStudents é POST /v1/classes/{id}/enrollments (MT-03).
func (s *Server) enrollStudents(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	var req struct {
		StudentIDs []string `json:"student_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if len(req.StudentIDs) == 0 {
		s.writeError(w, r, lessonplan.Invalid("escolha ao menos um aluno", lessonplan.FieldError{Field: "student_ids", Reason: "required"}))
		return
	}
	res, err := s.classes.EnrollStudents(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.StudentIDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]enrollResultResponse, 0, len(res))
	for _, x := range res {
		items = append(items, enrollResultResponse{StudentID: x.StudentID, Name: x.Name, Outcome: x.Outcome,
			Enrollment: newEnrollmentResponse(x.Enrollment, x.ClassName)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type endEnrollmentRequest struct {
	Reason string `json:"reason"`
}

type transferRequest struct {
	ToClassID string `json:"to_class_id"`
}

// endEnrollment é POST /v1/enrollments/{id}/end (MT-05).
func (s *Server) endEnrollment(w http.ResponseWriter, r *http.Request) {
	s.withEnrollment(w, r, r.PathValue("id"), s.doEnd)
}

// transferEnrollment é POST /v1/enrollments/{id}/transfer (MT-04).
func (s *Server) transferEnrollment(w http.ResponseWriter, r *http.Request) {
	s.withEnrollment(w, r, r.PathValue("id"), s.doTransfer)
}

// endStudentInClass e transferStudentInClass fazem o mesmo pela turma e pelo
// aluno (a tela da turma não guarda o ID da matrícula).
func (s *Server) endStudentInClass(w http.ResponseWriter, r *http.Request) {
	s.withClassStudent(w, r, s.doEnd)
}

func (s *Server) transferStudentInClass(w http.ResponseWriter, r *http.Request) {
	s.withClassStudent(w, r, s.doTransfer)
}

func (s *Server) withClassStudent(w http.ResponseWriter, r *http.Request, do func(http.ResponseWriter, *http.Request, string)) {
	if s.studentsOff(w, r) {
		return
	}
	e, err := s.classes.ActiveEnrollmentIn(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.PathValue("studentId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	do(w, r, e.ID)
}

func (s *Server) withEnrollment(w http.ResponseWriter, r *http.Request, id string, do func(http.ResponseWriter, *http.Request, string)) {
	if s.studentsOff(w, r) {
		return
	}
	do(w, r, id)
}

func (s *Server) doEnd(w http.ResponseWriter, r *http.Request, enrollmentID string) {
	var req endEnrollmentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	e, err := s.classes.EndEnrollment(r.Context(), actorFrom(r.Context()), enrollmentID, student.EndReason(req.Reason))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newEnrollmentResponse(e, ""))
}

func (s *Server) doTransfer(w http.ResponseWriter, r *http.Request, enrollmentID string) {
	var req transferRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	e, err := s.classes.Transfer(r.Context(), actorFrom(r.Context()), enrollmentID, req.ToClassID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newEnrollmentResponse(e, ""))
}

type teacherInviteResponse struct {
	Name      string    `json:"name"`
	Login     string    `json:"login"`
	Username  string    `json:"username"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
}

func newTeacherInvite(base string, res *backoffice.UserResult) teacherInviteResponse {
	return teacherInviteResponse{Name: res.Name, Login: res.Login, Username: res.Username,
		Link: inviteURL(base, res.InviteToken), ExpiresAt: res.InviteExpiresAt.UTC()}
}

// inviteTeacher é POST /v1/school/teachers/invites (PF-01, PF-02).
func (s *Server) inviteTeacher(w http.ResponseWriter, r *http.Request) {
	if s.backoffice == nil {
		s.writeError(w, r, lessonplan.Internal("convite de professor indisponível", nil))
		return
	}
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.backoffice.InviteTeacher(r.Context(), actorFrom(r.Context()), req.Name, req.Email)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, newTeacherInvite(s.schoolBase(r.Context(), base, actorFrom(r.Context()).TenantID), res))
}

// reissueTeacherInvite é POST /v1/school/teachers/{id}/invite (PF-03).
func (s *Server) reissueTeacherInvite(w http.ResponseWriter, r *http.Request) {
	if s.backoffice == nil {
		s.writeError(w, r, lessonplan.Internal("convite de professor indisponível", nil))
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.backoffice.ReissueTeacherInvite(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, newTeacherInvite(s.schoolBase(r.Context(), base, actorFrom(r.Context()).TenantID), res))
}

type rosterResponse struct {
	EnrollmentID     string `json:"enrollment_id"`
	ID               string `json:"id"`
	Name             string `json:"name"`
	RegistrationCode string `json:"registration_code"`
	Email            string `json:"email,omitempty"`
	// Access só para a gestão: none, pending, active ou disabled.
	Access string `json:"access,omitempty"`
}

// classRoster é GET /v1/classes/{id}/students (MT-06): os alunos com
// matrícula ativa, por nome. A gestão recebe e-mail e acesso; o professor,
// só nome e código.
func (s *Server) classRoster(w http.ResponseWriter, r *http.Request) {
	if s.studentsOff(w, r) {
		return
	}
	actor := actorFrom(r.Context())
	rows, err := s.classes.ClassRoster(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]rosterResponse, 0, len(rows))
	ids := make([]string, 0, len(rows))
	staff := false
	for _, row := range rows {
		items = append(items, rosterResponse{EnrollmentID: row.EnrollmentID, ID: row.StudentID, Name: row.Name,
			RegistrationCode: row.RegistrationCode, Email: row.Email})
		ids = append(ids, row.StudentID)
	}
	if c, err := s.classes.Get(r.Context(), actor, r.PathValue("id")); err == nil && c.CanEnroll(actor) {
		staff = true
	}
	if staff && len(ids) > 0 {
		access, err := s.classes.StudentsAccess(r.Context(), ids)
		if err != nil {
			s.log.WarnContext(r.Context(), "turma: situação de acesso dos alunos falhou", slog.String("error", err.Error()))
		} else {
			for i := range items {
				items[i].Access = access[items[i].ID]
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
