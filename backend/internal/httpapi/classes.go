package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type createClassRequest struct {
	Name    string `json:"name"`
	Grade   string `json:"grade"`
	Subject string `json:"subject"`
}

type updateClassRequest struct {
	Name    *string `json:"name"`
	Grade   *string `json:"grade"`
	Subject *string `json:"subject"`
}

type addStudentRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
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
	Grade     string            `json:"grade,omitempty"`
	Subject   string            `json:"subject,omitempty"`
	Students  []studentResponse `json:"students"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

func newClassResponse(c *classroom.Class) classResponse {
	students := make([]studentResponse, 0, len(c.Students))
	for _, s := range c.Students {
		students = append(students, studentResponse{
			ID: s.ID, Name: s.Name, Email: s.Email,
			CreatedAt: s.CreatedAt.UTC().Format(timeRFC3339),
		})
	}
	return classResponse{
		ID: c.ID, Name: c.Name, Grade: c.Grade, Subject: c.Subject,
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
		Name: req.Name, Grade: req.Grade, Subject: req.Subject,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newClassResponse(c))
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
		out = append(out, newClassResponse(c))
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
	writeJSON(w, http.StatusOK, newClassResponse(c))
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
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newClassResponse(c))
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
	c, err := s.classes.AddStudent(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AddStudentInput{
		Name: req.Name, Email: req.Email,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newClassResponse(c))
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
	writeJSON(w, http.StatusOK, newClassResponse(c))
}
