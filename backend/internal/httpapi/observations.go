package httpapi

import (
	"net/http"
	"time"

	appobservations "github.com/tonnarruda/didax/backend/internal/app/observations"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
)

// Observação pedagógica sobre o aluno (F2-05).

type observationJSON struct {
	ID         string    `json:"id"`
	ClassID    string    `json:"class_id"`
	StudentID  string    `json:"student_id"`
	AuthorID   string    `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Text       string    `json:"text"`
	SkillCode  string    `json:"skill_code,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	// Mine diz se quem pediu escreveu a observação (só o autor edita).
	Mine bool `json:"mine"`
}

type observationRequest struct {
	Text      string `json:"text"`
	SkillCode string `json:"skill_code"`
}

func toObservationJSON(o *observation.Observation, actor lessonplan.Actor) observationJSON {
	return observationJSON{ID: o.ID, ClassID: o.ClassID, StudentID: o.StudentID, AuthorID: o.AuthorID, AuthorName: o.AuthorName,
		Text: o.Text, SkillCode: o.SkillCode, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt, Mine: o.IsAuthor(actor)}
}

func (s *Server) requireObservations(w http.ResponseWriter, r *http.Request) bool {
	if s.observations == nil {
		s.writeError(w, r, lessonplan.Internal("observações indisponíveis", nil))
		return false
	}
	return true
}

func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	if !s.requireObservations(w, r) {
		return
	}
	actor := actorFrom(r.Context())
	list, err := s.observations.List(r.Context(), actor, r.PathValue("id"), r.PathValue("studentId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]observationJSON, 0, len(list))
	for _, o := range list {
		out = append(out, toObservationJSON(o, actor))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	if !s.requireObservations(w, r) {
		return
	}
	var req observationRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	o, err := s.observations.Create(r.Context(), actor, r.PathValue("id"), r.PathValue("studentId"), appobservations.Input{Text: req.Text, SkillCode: req.SkillCode})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toObservationJSON(o, actor))
}

func (s *Server) updateObservation(w http.ResponseWriter, r *http.Request) {
	if !s.requireObservations(w, r) {
		return
	}
	var req observationRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	o, err := s.observations.Update(r.Context(), actor, r.PathValue("id"), appobservations.Input{Text: req.Text, SkillCode: req.SkillCode})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toObservationJSON(o, actor))
}

func (s *Server) deleteObservation(w http.ResponseWriter, r *http.Request) {
	if !s.requireObservations(w, r) {
		return
	}
	if err := s.observations.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
