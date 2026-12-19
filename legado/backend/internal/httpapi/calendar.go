package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type calendarCreateRequest struct {
	Title    string        `json:"title"`
	Kind     calevent.Kind `json:"kind"`
	StartsAt string        `json:"starts_at"`
	EndsAt   string        `json:"ends_at"`
	ClassID  string        `json:"class_id"`
	RefType  string        `json:"ref_type"`
	RefID    string        `json:"ref_id"`
}

type calendarPatchRequest struct {
	Title    *string        `json:"title"`
	Kind     *calevent.Kind `json:"kind"`
	StartsAt *string        `json:"starts_at"`
	EndsAt   *string        `json:"ends_at"`
	ClassID  *string        `json:"class_id"`
	RefType  *string        `json:"ref_type"`
	RefID    *string        `json:"ref_id"`
}

type calendarEventResponse struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Kind     calevent.Kind `json:"kind"`
	StartsAt string        `json:"starts_at"`
	EndsAt   string        `json:"ends_at"`
	ClassID  string        `json:"class_id,omitempty"`
	RefType  string        `json:"ref_type,omitempty"`
	RefID    string        `json:"ref_id,omitempty"`
	// Registro pós-aula (P3.1).
	Record    *calevent.LessonRecord `json:"record,omitempty"`
	CreatedAt string                 `json:"created_at"`
	UpdatedAt string                 `json:"updated_at"`
}

func newCalendarEventResponse(event *calevent.Event) calendarEventResponse {
	return calendarEventResponse{
		ID: event.ID, Title: event.Title, Kind: event.Kind,
		StartsAt: event.StartsAt.UTC().Format(time.RFC3339), EndsAt: event.EndsAt.UTC().Format(time.RFC3339),
		ClassID: event.ClassID, RefType: event.RefType, RefID: event.RefID, Record: event.Record,
		CreatedAt: event.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: event.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func parseRFC3339(raw, field string) (time.Time, error) {
	got, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, lessonplan.Invalid(field+" inválido",
			lessonplan.FieldError{Field: field, Reason: "invalid_rfc3339"})
	}
	return got, nil
}

func (s *Server) createCalendarEvent(w http.ResponseWriter, r *http.Request) {
	if s.calendar == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de calendário indisponível", nil))
		return
	}
	var req calendarCreateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	startsAt, err := parseRFC3339(req.StartsAt, "starts_at")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	endsAt, err := parseRFC3339(req.EndsAt, "ends_at")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	event, err := s.calendar.Create(r.Context(), actorFrom(r.Context()), calendar.CreateInput{
		Title: req.Title, Kind: req.Kind, StartsAt: startsAt, EndsAt: endsAt,
		ClassID: req.ClassID, RefType: req.RefType, RefID: req.RefID,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newCalendarEventResponse(event))
}

func (s *Server) listCalendarEvents(w http.ResponseWriter, r *http.Request) {
	if s.calendar == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de calendário indisponível", nil))
		return
	}
	from, err := parseRFC3339(r.URL.Query().Get("from"), "from")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	to, err := parseRFC3339(r.URL.Query().Get("to"), "to")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	events, err := s.calendar.List(r.Context(), actorFrom(r.Context()), from, to)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]calendarEventResponse, 0, len(events))
	for _, event := range events {
		items = append(items, newCalendarEventResponse(event))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getCalendarEvent(w http.ResponseWriter, r *http.Request) {
	if s.calendar == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de calendário indisponível", nil))
		return
	}
	event, err := s.calendar.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newCalendarEventResponse(event))
}

func (s *Server) updateCalendarEvent(w http.ResponseWriter, r *http.Request) {
	if s.calendar == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de calendário indisponível", nil))
		return
	}
	var req calendarPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	patch := calevent.Patch{
		Title: req.Title, Kind: req.Kind, ClassID: req.ClassID, RefType: req.RefType, RefID: req.RefID,
	}
	if req.StartsAt != nil {
		value, err := parseRFC3339(*req.StartsAt, "starts_at")
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		patch.StartsAt = &value
	}
	if req.EndsAt != nil {
		value, err := parseRFC3339(*req.EndsAt, "ends_at")
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		patch.EndsAt = &value
	}
	event, err := s.calendar.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), patch)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newCalendarEventResponse(event))
}

func (s *Server) deleteCalendarEvent(w http.ResponseWriter, r *http.Request) {
	if s.calendar == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de calendário indisponível", nil))
		return
	}
	if err := s.calendar.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
