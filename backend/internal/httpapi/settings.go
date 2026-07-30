package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

type settingsPatchRequest struct {
	DisplayName  *string   `json:"display_name"`
	Locale       *string   `json:"locale"`
	QuickActions *[]string `json:"quick_actions"`
	NotifyEvents *bool     `json:"notify_events"`
	NotifyGrades *bool     `json:"notify_grades"`
}

type settingsResponse struct {
	UserID       string   `json:"user_id"`
	TenantID     string   `json:"tenant_id"`
	DisplayName  string   `json:"display_name"`
	Locale       string   `json:"locale"`
	QuickActions []string `json:"quick_actions"`
	NotifyEvents bool     `json:"notify_events"`
	NotifyGrades bool     `json:"notify_grades"`
	UpdatedAt    string   `json:"updated_at"`
}

func newSettingsResponse(got *domainsettings.Settings) settingsResponse {
	return settingsResponse{
		UserID: got.UserID, TenantID: got.TenantID, DisplayName: got.DisplayName,
		Locale: got.Locale, QuickActions: got.QuickActions, NotifyEvents: got.NotifyEvents,
		NotifyGrades: got.NotifyGrades, UpdatedAt: got.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de configurações indisponível", nil))
		return
	}
	got, err := s.settings.Get(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newSettingsResponse(got))
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de configurações indisponível", nil))
		return
	}
	var req settingsPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	got, err := s.settings.Update(r.Context(), actorFrom(r.Context()), domainsettings.Patch{
		DisplayName: req.DisplayName, Locale: req.Locale, QuickActions: req.QuickActions,
		NotifyEvents: req.NotifyEvents, NotifyGrades: req.NotifyGrades,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newSettingsResponse(got))
}
