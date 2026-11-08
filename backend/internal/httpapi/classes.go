package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type createClassRequest struct {
	Name    string `json:"name"`
	Grade   string `json:"grade"`
	Subject string `json:"subject"`
	OwnerID string `json:"owner_id"`
}

type updateClassRequest struct {
	Name    *string `json:"name"`
	Grade   *string `json:"grade"`
	Subject *string `json:"subject"`
	OwnerID *string `json:"owner_id"`
}

// addStudentRequest: user_id matricula aluno existente; sem ele, cria aluno
// novo com login e convite (SPEC-017 TU-05).
type addStudentRequest struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type personResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Login  string `json:"login"`
	Role   string `json:"role"`
	Status string `json:"status"`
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
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email,omitempty"`
	CreatedAt string `json:"created_at"`
}

type classResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	OwnerID   string            `json:"owner_id"`
	Grade     string            `json:"grade,omitempty"`
	Subject   string            `json:"subject,omitempty"`
	Students  []studentResponse `json:"students"`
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
		ID: c.ID, Name: c.Name, OwnerID: c.OwnerID, Grade: c.Grade, Subject: c.Subject,
		Students:  students,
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
		Name: req.Name, Grade: req.Grade, Subject: req.Subject, OwnerID: req.OwnerID,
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
	writeJSON(w, http.StatusOK, newClassResponse(c, lessonplan.IsStudent(actorFrom(r.Context()))))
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
		Name: req.Name, Grade: req.Grade, Subject: req.Subject, OwnerID: req.OwnerID,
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
	c, inv, err := s.classes.AddStudent(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AddStudentInput{
		UserID: req.UserID, Name: req.Name, Email: req.Email, Username: req.Username,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	resp := struct {
		classResponse
		Invite *inviteLinkResponse `json:"invite,omitempty"`
	}{classResponse: newClassResponse(c, lessonplan.IsStudent(actorFrom(r.Context())))}
	if inv != nil {
		base, err := s.baseURL(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		resp.Invite = &inviteLinkResponse{Login: inv.Login, Name: inv.Name, Link: inviteURL(base, inv.Token), ExpiresAt: inv.ExpiresAt.UTC()}
	}
	writeJSON(w, http.StatusCreated, resp)
}

// reissueAccess gera um link de acesso novo para um aluno (BACKLOG P2-4).
func (s *Server) reissueAccess(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	inv, err := s.classes.ReissueAccess(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, inviteLinkResponse{Login: inv.Login, Name: inv.Name, Link: inviteURL(base, inv.Token), ExpiresAt: inv.ExpiresAt.UTC()})
}

type invitePersonRequest struct {
	Role     string `json:"role"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// invitePerson convida um professor novo pela escola (BACKLOG P2-4). Aluno
// novo entra pela matrícula na turma (TU-05), que já gera o convite.
func (s *Server) invitePerson(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req invitePersonRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if lessonplan.Role(req.Role) != lessonplan.RoleProfessor {
		s.writeError(w, r, lessonplan.Invalid("a escola convida professores aqui; alunos entram pela matrícula na turma",
			lessonplan.FieldError{Field: "role", Reason: "invalid"}))
		return
	}
	inv, err := s.classes.InviteProfessor(r.Context(), actorFrom(r.Context()), req.Name, req.Email, req.Username)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, inviteLinkResponse{Login: inv.Login, Name: inv.Name, Link: inviteURL(base, inv.Token), ExpiresAt: inv.ExpiresAt.UTC()})
}

// schoolPeople lista professores ou alunos da escola para a coordenação (TU-07).
func (s *Server) schoolPeople(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	role := lessonplan.Role(r.URL.Query().Get("role"))
	if role != lessonplan.RoleProfessor && role != lessonplan.RoleStudent {
		s.writeError(w, r, lessonplan.Invalid("role deve ser professor ou aluno", lessonplan.FieldError{Field: "role", Reason: "invalid"}))
		return
	}
	people, err := s.classes.People(r.Context(), actorFrom(r.Context()), role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]personResponse, 0, len(people))
	for _, p := range people {
		items = append(items, personResponse{ID: p.ID, Name: p.Name, Login: p.Login, Role: string(p.Role), Status: string(p.Status)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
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
