package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type createClassRequest struct {
	Name    string `json:"name"`
	Grade   string `json:"grade"`
	Subject string `json:"subject"`
}

type updateClassRequest struct {
	Name      *string `json:"name"`
	Grade     *string `json:"grade"`
	Subject   *string `json:"subject"`
	Weekdays  *[]int  `json:"weekdays"`
	StartTime *string `json:"start_time"`
}

type addStudentRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type attendanceMarkRequest struct {
	StudentID string `json:"student_id"`
	Present   bool   `json:"present"`
}

type attendanceRequest struct {
	Date  string                  `json:"date"`
	Marks []attendanceMarkRequest `json:"marks"`
}

type attendanceMarkResponse struct {
	StudentID string `json:"student_id"`
	Present   bool   `json:"present"`
}

type attendanceResponse struct {
	ID        string                   `json:"id"`
	ClassID   string                   `json:"class_id"`
	Date      string                   `json:"date"`
	Marks     []attendanceMarkResponse `json:"marks"`
	CreatedAt string                   `json:"created_at"`
	UpdatedAt string                   `json:"updated_at"`
}

type studentResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	// Access é a situação da conta do aluno (none, pending, active, disabled).
	// Só na leitura da turma por quem a gerencia.
	Access    string `json:"access,omitempty"`
	CreatedAt string `json:"created_at"`
}

type classResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Grade     string            `json:"grade,omitempty"`
	Subject   string            `json:"subject,omitempty"`
	Students  []studentResponse `json:"students"`
	Weekdays  []int             `json:"weekdays"`
	StartTime string            `json:"start_time"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

func newClassResponse(c *classroom.Class, hideEmail bool) classResponse {
	students := make([]studentResponse, 0, len(c.Students))
	for _, s := range c.Students {
		email := s.Email
		if hideEmail {
			email = ""
		}
		students = append(students, studentResponse{
			ID: s.ID, Name: s.Name, Email: email,
			CreatedAt: s.CreatedAt.UTC().Format(timeRFC3339),
		})
	}
	return classResponse{
		ID: c.ID, Name: c.Name, Grade: c.Grade, Subject: c.Subject,
		Students:  students,
		Weekdays:  nonNilInts(c.Weekdays),
		StartTime: c.LessonStart(),
		CreatedAt: c.CreatedAt.UTC().Format(timeRFC3339),
		UpdatedAt: c.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

const timeRFC3339 = "2006-01-02T15:04:05Z07:00"

func (s *Server) createClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req createClassRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, err := s.classes.Create(r.Context(), actorFrom(r.Context()), classes.CreateInput{
		Name: req.Name, Grade: req.Grade, Subject: req.Subject,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newClassResponse(c, lessonplan.IsStudent(actorFrom(r.Context()))))
}

func (s *Server) listClasses(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	items, err := s.classes.List(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]classResponse, 0, len(items))
	for _, c := range items {
		out = append(out, newClassResponse(c, lessonplan.IsStudent(actorFrom(r.Context()))))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) getClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	c, err := s.classes.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classWithAccess(r, c))
}

// classWithAccess monta a turma com a situação de acesso de cada aluno, para
// professor e coordenação. Aluno recebe a turma sem e-mails nem acesso.
func (s *Server) classWithAccess(r *http.Request, c *classroom.Class) classResponse {
	actor := actorFrom(r.Context())
	out := newClassResponse(c, lessonplan.IsStudent(actor))
	if lessonplan.IsStudent(actor) {
		return out
	}
	ids := make([]string, 0, len(c.Students))
	for _, st := range c.Students {
		ids = append(ids, st.ID)
	}
	access, err := s.classes.StudentsAccess(r.Context(), ids)
	if err != nil {
		s.log.WarnContext(r.Context(), "turma: situação de acesso dos alunos falhou", slog.String("error", err.Error()))
		return out
	}
	for i := range out.Students {
		out.Students[i].Access = access[out.Students[i].ID]
	}
	return out
}

// studentInviteResponse é o convite do aluno, para o professor copiar o link.
type studentInviteResponse struct {
	StudentID string    `json:"student_id"`
	Name      string    `json:"name"`
	Login     string    `json:"login"`
	Username  string    `json:"username,omitempty"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Server) studentInvite(r *http.Request, inv *classes.StudentInvite) (*studentInviteResponse, error) {
	if inv == nil {
		return nil, nil
	}
	base, err := s.baseURL(r)
	if err != nil {
		return nil, err
	}
	return &studentInviteResponse{
		StudentID: inv.StudentID, Name: inv.Name, Login: inv.Login, Username: inv.Username,
		Link: inviteURL(base, inv.Token), ExpiresAt: inv.ExpiresAt.UTC(),
	}, nil
}

// studentAccess cria a conta do aluno matriculado sem acesso, ou emite um
// convite novo (vale como troca de senha para quem já entrou).
func (s *Server) studentAccess(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	inv, err := s.classes.StudentAccess(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.PathValue("studentId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out, err := s.studentInvite(r, inv)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// studentsAccessAll cria a conta de todos os alunos sem acesso da turma e
// devolve os convites (para copiar ou baixar) e quem ficou de fora.
func (s *Server) studentsAccessAll(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	invites, failures, err := s.classes.StudentsAccessAll(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type failure struct {
		StudentID string `json:"student_id"`
		Name      string `json:"name"`
		Message   string `json:"message"`
	}
	out := struct {
		Invites  []studentInviteResponse `json:"invites"`
		Failures []failure               `json:"failures"`
	}{Invites: []studentInviteResponse{}, Failures: []failure{}}
	for i := range invites {
		inv, err := s.studentInvite(r, &invites[i])
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		out.Invites = append(out.Invites, *inv)
	}
	for _, f := range failures {
		msg := f.Err.Error()
		var e *lessonplan.Error
		if errors.As(f.Err, &e) {
			msg = e.Message
		}
		out.Failures = append(out.Failures, failure{StudentID: f.StudentID, Name: f.Name, Message: msg})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) updateClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req updateClassRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, err := s.classes.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.UpdateInput{
		Name: req.Name, Grade: req.Grade, Subject: req.Subject,
		Weekdays: req.Weekdays, StartTime: req.StartTime,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newClassResponse(c, lessonplan.IsStudent(actorFrom(r.Context()))))
}

func (s *Server) deleteClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	if err := s.classes.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addStudent(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req addStudentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, inv, err := s.classes.Enroll(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AddStudentInput{
		Name: req.Name, Email: req.Email,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// A turma volta como sempre; com conta criada, o convite vem junto para o
	// professor copiar o link (o token só existe nesta resposta).
	invite, err := s.studentInvite(r, inv)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, struct {
		classResponse
		Invite *studentInviteResponse `json:"invite,omitempty"`
	}{s.classWithAccess(r, c), invite})
}

func (s *Server) removeStudent(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	c, err := s.classes.RemoveStudent(
		r.Context(),
		actorFrom(r.Context()),
		r.PathValue("id"),
		r.PathValue("studentId"),
	)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newClassResponse(c, lessonplan.IsStudent(actorFrom(r.Context()))))
}

func newAttendanceResponse(session *attendance.AttendanceSession) attendanceResponse {
	marks := make([]attendanceMarkResponse, 0, len(session.Marks))
	for _, mark := range session.Marks {
		marks = append(marks, attendanceMarkResponse{StudentID: mark.StudentID, Present: mark.Present})
	}
	return attendanceResponse{
		ID: session.ID, ClassID: session.ClassID, Date: session.Date, Marks: marks,
		CreatedAt: session.CreatedAt.UTC().Format(timeRFC3339),
		UpdatedAt: session.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func (s *Server) upsertAttendance(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req attendanceRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	marks := make([]attendance.Mark, 0, len(req.Marks))
	for _, mark := range req.Marks {
		marks = append(marks, attendance.Mark{StudentID: mark.StudentID, Present: mark.Present})
	}
	session, err := s.classes.UpsertAttendance(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AttendanceInput{
		Date: req.Date, Marks: marks,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newAttendanceResponse(session))
}

func (s *Server) listAttendance(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	sessions, err := s.classes.ListAttendance(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]attendanceResponse, 0, len(sessions))
	for _, session := range sessions {
		items = append(items, newAttendanceResponse(session))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func nonNilInts(in []int) []int {
	if in == nil {
		return []int{}
	}
	return in
}
