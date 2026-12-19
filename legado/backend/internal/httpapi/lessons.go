package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
)

// Aulas agendadas de um plano (P1.1). Cada aula é um evento do calendário.

type scheduleLessonRequest struct {
	ClassID   string `json:"class_id"`
	Date      string `json:"date"`
	StartTime string `json:"start_time"`
}

func (s *Server) listLessons(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	events, err := s.svc.Lessons(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]calendarEventResponse, 0, len(events))
	for _, ev := range events {
		out = append(out, newCalendarEventResponse(ev))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) scheduleLesson(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req scheduleLessonRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	ev, err := s.svc.ScheduleLesson(r.Context(), actorFrom(r.Context()), id, plans.ScheduleInput{
		ClassID: req.ClassID, Date: req.Date, StartTime: req.StartTime,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newCalendarEventResponse(ev))
}

func (s *Server) unscheduleLesson(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.svc.UnscheduleLesson(r.Context(), actorFrom(r.Context()), id, r.PathValue("lessonId")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Sequência de aulas de uma unidade do plano anual (P1.2).

type sequenceRequest struct {
	PeriodIndex     int      `json:"period_index"`
	UnitIndex       int      `json:"unit_index"`
	ClassID         string   `json:"class_id"`
	Dates           []string `json:"dates"`
	DurationMinutes int      `json:"duration_minutes"`
}

func (s *Server) generateSequence(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req sequenceRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.svc.GenerateSequence(r.Context(), actorFrom(r.Context()), id, plans.SequenceRequest{
		PeriodIndex: req.PeriodIndex, UnitIndex: req.UnitIndex, ClassID: req.ClassID,
		Dates: req.Dates, DurationMinutes: req.DurationMinutes,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	planOut := make([]planResponse, 0, len(res.Plans))
	for _, p := range res.Plans {
		planOut = append(planOut, newPlanResponse(p))
	}
	lessonOut := make([]calendarEventResponse, 0, len(res.Lessons))
	for _, ev := range res.Lessons {
		lessonOut = append(lessonOut, newCalendarEventResponse(ev))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"plans": planOut, "lessons": lessonOut})
}

type completeRequest struct {
	ExpectedVersion int `json:"expected_version"`
}

func (s *Server) completeLesson(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req completeRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.CompleteLesson(r.Context(), actorFrom(r.Context()), id, req.ExpectedVersion)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

// Perguntas antes de gerar o plano (P2.1).

type clarifyQuestionResponse struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

func (s *Server) clarifyPlan(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	out, err := s.svc.Clarify(r.Context(), actorFrom(r.Context()), req.toWizard())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	qs := make([]clarifyQuestionResponse, 0, len(out.Questions))
	for _, q := range out.Questions {
		qs = append(qs, clarifyQuestionResponse{Question: q.Question, Options: q.Options})
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": qs})
}

// Registro pós-aula (P3.1).

type recordRequest struct {
	Outcome   string `json:"outcome"`
	Carryover string `json:"carryover"`
	Notes     string `json:"notes"`
}

func (s *Server) recordLesson(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req recordRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	ev, err := s.svc.RecordLesson(r.Context(), actorFrom(r.Context()), id, r.PathValue("lessonId"), plans.RecordInput{
		Outcome: calevent.Outcome(req.Outcome), Carryover: req.Carryover, Notes: req.Notes,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newCalendarEventResponse(ev))
}

// Versões adaptadas (P3.3).

type adaptationRequest struct {
	Action string `json:"action"`
}

func (s *Server) createAdaptation(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req adaptationRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor, action := actorFrom(r.Context()), lessonplan.AIAction(req.Action)
	// Adaptação que o professor já tem volta sem IA: só cobra quando for gerar.
	existing, err := s.svc.ExistingAdaptation(r.Context(), actor, id, action)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if existing == nil {
		var ok bool
		if r, ok = s.chargeAI(w, r, actor, usage.FeaturePlanTransform, 1); !ok {
			return
		}
	}
	p, created, err := s.svc.CreateAdaptation(r.Context(), actor, id, action)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	status := http.StatusCreated
	if !created {
		status = http.StatusOK // já existia: devolve a mesma versão
	}
	writeJSON(w, status, newPlanResponse(p))
}

func (s *Server) listAdaptations(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items, err := s.svc.Adaptations(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, p := range items {
		out = append(out, map[string]any{
			"id": p.ID, "title": p.Info.Title, "action": string(p.Adaptation.Action),
			"label": lessonplan.AdaptationLabel(p.Adaptation.Action), "version": p.Version,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
