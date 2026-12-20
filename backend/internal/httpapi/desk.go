package httpapi

import (
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notice"
)

func (s *Server) routeDesk() {
	if s.desk == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/home", s.getHome)
	s.mux.HandleFunc("GET /v1/notifications", s.listNotifications)
	s.mux.HandleFunc("PATCH /v1/notifications/{id}/read", s.markNotificationRead)
	s.mux.HandleFunc("GET /v1/tip", s.getTip)
	s.mux.HandleFunc("GET /v1/search", s.searchDesk)
}

func (s *Server) getHome(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	home, err := s.desk.Home(r.Context(), actor)
	if err != nil {
		writeDeskError(w, err)
		return
	}
	if s.plans != nil {
		drafts, pending, qerr := s.plans.QueueItems(r.Context(), actor)
		if qerr == nil {
			role := actor.Role
			if actor.Support {
				role = "administrador"
			}
			if role == "professor" {
				home.ToPrepare = planQueue(drafts)
			}
			if role == "coordenador" || role == "administrador" {
				home.PendingApprovals = planQueue(pending)
			}
		}
	}
	writeJSON(w, http.StatusOK, home)
}

func planQueue(items []lessonplan.Plan) []desk.QueueItem {
	out := make([]desk.QueueItem, 0, len(items))
	for _, item := range items {
		out = append(out, desk.QueueItem{ID: item.ID, Title: item.Info.Title, Path: "/planos/" + item.ID})
	}
	return out
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.desk.ListNotices(r.Context(), actor)
	if err != nil {
		writeDeskError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, noticeBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.desk.MarkNoticeRead(r.Context(), actor, r.PathValue("id")); err != nil {
		writeDeskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) getTip(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.desk.Tip(r.Context(), actor)
	if err != nil {
		writeDeskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) searchDesk(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.desk.Search(r.Context(), actor, r.URL.Query().Get("q"))
	if err != nil {
		writeDeskError(w, err)
		return
	}
	if s.plans != nil {
		visible := make([]desk.SearchDoc, 0, len(items))
		for _, item := range items {
			if item.Kind == "plan" {
				if _, viewErr := s.plans.Get(r.Context(), actor, item.ID); viewErr != nil {
					continue
				}
			}
			visible = append(visible, item)
		}
		items = visible
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func noticeBody(item notice.Notice) map[string]any {
	return map[string]any{
		"id": item.ID, "kind": item.Kind, "title": item.Title, "body": item.Body,
		"reason": item.Reason, "link": item.Link, "read": item.Read, "created_at": item.CreatedAt.UTC(),
	}
}

func writeDeskError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, desk.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, desk.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, desk.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
