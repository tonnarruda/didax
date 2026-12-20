package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
)

func (s *Server) routePhase9() {
	if s.library != nil {
		s.mux.HandleFunc("GET /v1/library", s.searchLibrary)
	}
	if s.calendar != nil {
		s.mux.HandleFunc("POST /v1/calendar/events", s.createCalendarEvent)
		s.mux.HandleFunc("GET /v1/calendar/events", s.listCalendarEvents)
		s.mux.HandleFunc("GET /v1/calendar/events/{id}", s.getCalendarEvent)
		s.mux.HandleFunc("PATCH /v1/calendar/events/{id}", s.updateCalendarEvent)
		s.mux.HandleFunc("DELETE /v1/calendar/events/{id}", s.deleteCalendarEvent)
	}
	if s.history != nil {
		s.mux.HandleFunc("GET /v1/history", s.schoolHistory)
	}
}

func (s *Server) searchLibrary(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.library.Search(r.Context(), actor, library.Query{
		Type: r.URL.Query().Get("type"), Text: r.URL.Query().Get("q"),
		Subject: r.URL.Query().Get("subject"), Grade: r.URL.Query().Get("grade"), Limit: limit,
	})
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"id": item.ID, "type": item.Type, "title": item.Title, "subject": item.Subject, "grade": item.Grade,
			"updated_at": item.UpdatedAt.UTC().Format(time.RFC3339), "path": item.Path, "status": item.Status, "awaiting_review": item.AwaitingReview,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

type calendarWrite struct {
	Title    string        `json:"title"`
	Kind     calevent.Kind `json:"kind"`
	StartsAt string        `json:"starts_at"`
	EndsAt   string        `json:"ends_at"`
	ClassID  string        `json:"class_id"`
	RefType  string        `json:"ref_type"`
	RefID    string        `json:"ref_id"`
}

type calendarPatch struct {
	Title    *string        `json:"title"`
	Kind     *calevent.Kind `json:"kind"`
	StartsAt *string        `json:"starts_at"`
	EndsAt   *string        `json:"ends_at"`
	ClassID  *string        `json:"class_id"`
	RefType  *string        `json:"ref_type"`
	RefID    *string        `json:"ref_id"`
}

func calendarBody(event calevent.Event) map[string]any {
	return map[string]any{
		"id": event.ID, "title": event.Title, "kind": event.Kind,
		"starts_at": event.StartsAt.UTC().Format(time.RFC3339), "ends_at": event.EndsAt.UTC().Format(time.RFC3339),
		"class_id": event.ClassID, "ref_type": event.RefType, "ref_id": event.RefID,
		"created_at": event.CreatedAt.UTC().Format(time.RFC3339), "updated_at": event.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func parseRFC3339(raw, field string) (time.Time, error) {
	got, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, calendar.ErrValidation
	}
	_ = field
	return got, nil
}

func (s *Server) createCalendarEvent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req calendarWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	startsAt, err := parseRFC3339(req.StartsAt, "starts_at")
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	endsAt, err := parseRFC3339(req.EndsAt, "ends_at")
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	event, err := s.calendar.Create(r.Context(), actor, calendar.CreateInput{
		Title: req.Title, Kind: req.Kind, StartsAt: startsAt, EndsAt: endsAt, ClassID: req.ClassID, RefType: req.RefType, RefID: req.RefID,
	})
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, calendarBody(event))
}

func (s *Server) listCalendarEvents(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	from, err := parseRFC3339(r.URL.Query().Get("from"), "from")
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	to, err := parseRFC3339(r.URL.Query().Get("to"), "to")
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	items, err := s.calendar.List(r.Context(), actor, from, to)
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, calendarBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) getCalendarEvent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	event, err := s.calendar.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, calendarBody(event))
}

func (s *Server) updateCalendarEvent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req calendarPatch
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	patch := calevent.Patch{Title: req.Title, Kind: req.Kind, ClassID: req.ClassID, RefType: req.RefType, RefID: req.RefID}
	if req.StartsAt != nil {
		value, err := parseRFC3339(*req.StartsAt, "starts_at")
		if err != nil {
			writePhase9Error(w, err)
			return
		}
		patch.StartsAt = &value
	}
	if req.EndsAt != nil {
		value, err := parseRFC3339(*req.EndsAt, "ends_at")
		if err != nil {
			writePhase9Error(w, err)
			return
		}
		patch.EndsAt = &value
	}
	event, err := s.calendar.Update(r.Context(), actor, r.PathValue("id"), patch)
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, calendarBody(event))
}

func (s *Server) deleteCalendarEvent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.calendar.Delete(r.Context(), actor, r.PathValue("id")); err != nil {
		writePhase9Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) schoolHistory(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	days, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("days")))
	items, err := s.history.List(r.Context(), actor, history.Filter{
		Group: strings.TrimSpace(r.URL.Query().Get("group")), ClassID: strings.TrimSpace(r.URL.Query().Get("class_id")), Days: days,
	})
	if err != nil {
		writePhase9Error(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		changes := make([]map[string]string, 0, len(item.Changes))
		for _, change := range item.Changes {
			changes = append(changes, map[string]string{"field": change.Field, "before": change.Before, "after": change.After})
		}
		classIDs := item.ClassIDs
		if classIDs == nil {
			classIDs = []string{}
		}
		out = append(out, map[string]any{
			"id": item.ID, "at": item.At.UTC().Format(time.RFC3339), "actor_name": item.ActorName, "actor_role": item.ActorRole,
			"action": item.Action, "class_ids": classIDs, "target": item.Target, "target_label": item.TargetLabel,
			"changes": changes, "reason": item.Reason, "origin": item.Origin,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func writePhase9Error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, calendar.ErrForbidden), errors.Is(err, library.ErrForbidden), errors.Is(err, history.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, calendar.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, calendar.ErrValidation), errors.Is(err, library.ErrValidation), errors.Is(err, history.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Dados inválidos.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
