package httpapi

import (
	"net/http"

	appinterventions "github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
)

// Próximo passo de cada turma (F-03), da tela inicial do professor.

func (s *Server) listNextSteps(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	res, err := s.interventions.NextSteps(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, res)
}

type snoozeRequest struct {
	ClassID string        `json:"class_id"`
	Subject string        `json:"subject"`
	Step    nextstep.Kind `json:"step"`
}

func (s *Server) snoozeNextStep(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	var req snoozeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	z, err := s.interventions.Snooze(r.Context(), actorFrom(r.Context()), appinterventions.SnoozeInput{ClassID: req.ClassID, Subject: req.Subject, Step: req.Step})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"class_id": z.ClassID, "subject": z.Subject, "step": z.Kind, "until": z.Until})
}

func (s *Server) resumeNextStep(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	q := r.URL.Query()
	if err := s.interventions.Resume(r.Context(), actorFrom(r.Context()), appinterventions.SnoozeInput{
		ClassID: q.Get("class_id"), Subject: q.Get("subject"), Step: nextstep.Kind(q.Get("step"))}); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
