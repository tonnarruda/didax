package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/letramento"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Letramento por professor: o próprio acesso e a escolha dos professores
// pela direção, coordenação ou administração da escola.

type letramentoTeacherJSON struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Pending    bool   `json:"pending"`
	Portuguese bool   `json:"portuguese"`
	Chosen     bool   `json:"chosen"`
}

type letramentoViewJSON struct {
	Enabled   bool                    `json:"enabled"`
	Limit     int                     `json:"limit"`
	Chosen    int                     `json:"chosen"`
	OverLimit bool                    `json:"over_limit"`
	Teachers  []letramentoTeacherJSON `json:"teachers"`
	// WritingEnabled: feature flag da Produção Textual ligada e valendo (SPEC-023 D-07).
	WritingEnabled bool `json:"writing_enabled"`
}

func toLetramentoView(v *letramento.View) letramentoViewJSON {
	out := letramentoViewJSON{Enabled: v.Enabled, Limit: v.Limit, Chosen: v.Chosen, OverLimit: v.OverLimit, WritingEnabled: v.WritingEnabled, Teachers: make([]letramentoTeacherJSON, 0, len(v.Teachers))}
	for _, t := range v.Teachers {
		out.Teachers = append(out.Teachers, letramentoTeacherJSON(t))
	}
	return out
}

type letramentoTeachersRequest struct {
	TeacherIDs []string `json:"teacher_ids"`
}

func (s *Server) letramentoReady(w http.ResponseWriter, r *http.Request) bool {
	if s.letramento == nil {
		s.writeError(w, r, lessonplan.Internal("letramento indisponível", nil))
		return false
	}
	return true
}

func (s *Server) letramentoAccess(w http.ResponseWriter, r *http.Request) {
	if !s.letramentoReady(w, r) {
		return
	}
	a, err := s.letramento.AccessFor(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"restricted": a.Restricted, "allowed": a.Allowed})
}

func (s *Server) letramentoTeachers(w http.ResponseWriter, r *http.Request) {
	if !s.letramentoReady(w, r) {
		return
	}
	v, err := s.letramento.ViewFor(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLetramentoView(v))
}

func (s *Server) setLetramentoTeachers(w http.ResponseWriter, r *http.Request) {
	if !s.letramentoReady(w, r) {
		return
	}
	var req letramentoTeachersRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.letramento.SetFor(r.Context(), actorFrom(r.Context()), req.TeacherIDs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLetramentoView(v))
}
