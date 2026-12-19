package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	appaudit "github.com/tonnarruda/didax/backend/internal/app/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
)

// Histórico de alterações da escola (F0-06): a direção e a coordenação leem
// no app; o suporte Didax, no backoffice.

func historyFilter(r *http.Request) appaudit.Filter {
	q := r.URL.Query()
	days, _ := strconv.Atoi(strings.TrimSpace(q.Get("days")))
	return appaudit.Filter{Group: strings.TrimSpace(q.Get("group")), ClassID: strings.TrimSpace(q.Get("class_id")), Days: days}
}

type historyChangeJSON struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
}

type historyEntryJSON struct {
	ID          string              `json:"id"`
	At          string              `json:"at"`
	ActorName   string              `json:"actor_name"`
	ActorRole   string              `json:"actor_role"`
	Action      string              `json:"action"`
	ClassIDs    []string            `json:"class_ids"`
	Target      string              `json:"target"`
	TargetLabel string              `json:"target_label"`
	Changes     []historyChangeJSON `json:"changes"`
	Reason      string              `json:"reason,omitempty"`
	Origin      string              `json:"origin"`
	RequestID   string              `json:"request_id,omitempty"`
}

func historyJSON(list []audit.Entry) map[string]any {
	out := make([]historyEntryJSON, 0, len(list))
	for _, e := range list {
		item := historyEntryJSON{ID: e.ID, At: e.At.UTC().Format(time.RFC3339), ActorName: e.ActorName, ActorRole: e.ActorRole,
			Action: e.Action, ClassIDs: e.ClassIDs, Target: e.Target, TargetLabel: e.TargetLabel, Reason: e.Reason,
			Origin: e.Origin, RequestID: e.RequestID, Changes: []historyChangeJSON{}}
		if item.ClassIDs == nil {
			item.ClassIDs = []string{}
		}
		for _, c := range e.Changes {
			item.Changes = append(item.Changes, historyChangeJSON{Field: c.Field, Before: c.Before, After: c.After})
		}
		out = append(out, item)
	}
	return map[string]any{"items": out}
}

func (s *Server) schoolHistory(w http.ResponseWriter, r *http.Request) {
	if s.history == nil {
		s.writeError(w, r, errFeatureDisabled("histórico de alterações indisponível"))
		return
	}
	list, err := s.history.List(r.Context(), actorFrom(r.Context()), historyFilter(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, historyJSON(list))
}

func (s *Server) boSchoolHistory(w http.ResponseWriter, r *http.Request) {
	if s.history == nil {
		s.writeError(w, r, errFeatureDisabled("histórico de alterações indisponível"))
		return
	}
	list, err := s.history.ListForSchool(r.Context(), r.PathValue("id"), historyFilter(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, historyJSON(list))
}
