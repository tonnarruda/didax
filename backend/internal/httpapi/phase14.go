package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

func (s *Server) routePhase14() {
	if s.guardians == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/guardians/links", s.listGuardianLinks)
	s.mux.HandleFunc("POST /v1/guardians/links", s.createGuardianLink)
	s.mux.HandleFunc("POST /v1/guardians/invites", s.inviteGuardian)
	s.mux.HandleFunc("POST /v1/guardians/links/{id}/revoke", s.revokeGuardianLink)
	s.mux.HandleFunc("GET /v1/guardian/portal", s.guardianPortal)
	s.mux.HandleFunc("GET /v1/guardian/students/{id}/boletim", s.guardianReportCard)
	s.mux.HandleFunc("GET /v1/school/guardians", s.listGuardians)
	s.mux.HandleFunc("GET /v1/privacy/catalog", s.privacyCatalog)
	s.mux.HandleFunc("GET /v1/privacy/students/{id}/export", s.privacyExport)
	s.mux.HandleFunc("POST /v1/privacy/students/{id}/anonymize", s.privacyAnonymize)
	s.mux.HandleFunc("POST /v1/privacy/students/{id}/delete", s.privacyDelete)
	s.mux.HandleFunc("GET /v1/me/settings", s.getAccountSettings)
	s.mux.HandleFunc("PUT /v1/me/settings", s.putAccountSettings)
}

func (s *Server) listGuardianLinks(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.guardians.ListLinks(r.Context(), actor)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createGuardianLink(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		GuardianID string `json:"guardian_id"`
		StudentID  string `json:"student_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.guardians.Link(r.Context(), actor, req.GuardianID, req.StudentID)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) inviteGuardian(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Email     string `json:"email"`
		StudentID string `json:"student_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.guardians.Invite(r.Context(), actor, req.Email, req.StudentID)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) revokeGuardianLink(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.guardians.Revoke(r.Context(), actor, r.PathValue("id")); err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) listGuardians(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.guardians.ListGuardians(r.Context(), actor)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{"id": item.ID, "name": item.Name, "email": item.Email, "status": item.Status})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) guardianReportCard(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	st, err := s.guardians.LinkedStudent(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	if s.reports == nil {
		writeJSON(w, http.StatusOK, map[string]any{"year": 0, "subjects": []any{}})
		return
	}
	studentActor := actor
	studentActor.Role = identity.RoleStudent
	if st.UserID != "" {
		studentActor.UserID = st.UserID
	} else {
		studentActor.UserID = st.ID
	}
	card, err := s.reports.ReportCard(r.Context(), studentActor, 0)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"year": 0, "subjects": []any{}})
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (s *Server) guardianPortal(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.guardians.Portal(r.Context(), actor)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) privacyCatalog(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.guardians.Catalog(actor)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": items})
}

func (s *Server) privacyExport(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.guardians.Export(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) privacyAnonymize(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.guardians.Anonymize(r.Context(), actor, r.PathValue("id")); err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) privacyDelete(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.guardians.DeleteStudent(r.Context(), actor, r.PathValue("id")); err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) getAccountSettings(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.guardians.GetPreferences(r.Context(), actor)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) putAccountSettings(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req guardians.Preferences
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	got, err := s.guardians.SavePreferences(r.Context(), actor, req)
	if err != nil {
		writePhase14Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func writePhase14Error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, guardians.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, guardians.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, guardians.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Dados inválidos.")
	case errors.Is(err, guardians.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Conflito.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
