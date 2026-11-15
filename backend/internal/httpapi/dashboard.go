package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
)

type dashboardSchoolResponse struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Status         string     `json:"status"`
	Students       int        `json:"students"`
	Active         int        `json:"active"`
	Pending        int        `json:"pending"`
	ActivationRate float64    `json:"activation_rate"`
	Active7d       int        `json:"active_7d"`
	LastAccess     *time.Time `json:"last_access,omitempty"`
	AI7d           int        `json:"ai_7d"`
	AI30d          int        `json:"ai_30d"`
}

type expiringInviteResponse struct {
	UserID     string    `json:"user_id"`
	Name       string    `json:"name"`
	Login      string    `json:"login"`
	Role       string    `json:"role"`
	SchoolID   string    `json:"school_id"`
	SchoolName string    `json:"school_name"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type aiDayResponse struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type dashboardResponse struct {
	GeneratedAt    time.Time                 `json:"generated_at"`
	Schools        int                       `json:"schools"`
	ActiveSchools  int                       `json:"active_schools"`
	Users          int                       `json:"users"`
	ActiveUsers    int                       `json:"active_users"`
	PendingUsers   int                       `json:"pending_users"`
	ActivationRate float64                   `json:"activation_rate"`
	Active7d       int                       `json:"active_7d"`
	AI7d           int                       `json:"ai_7d"`
	AI30d          int                       `json:"ai_30d"`
	AIByDay        []aiDayResponse           `json:"ai_by_day"`
	PerSchool      []dashboardSchoolResponse `json:"per_school"`
	Expiring       []expiringInviteResponse  `json:"expiring_invites"`
	LowActivation  []dashboardSchoolResponse `json:"low_activation"`
}

func toDashboardSchool(h backoffice.SchoolHealth) dashboardSchoolResponse {
	var last *time.Time
	if h.LastAccess != nil {
		t := h.LastAccess.UTC()
		last = &t
	}
	return dashboardSchoolResponse{
		ID: h.School.ID, Name: h.School.Name, Status: string(h.School.Status),
		Students: h.Students, Active: h.Active, Pending: h.Pending,
		ActivationRate: h.ActivationRate, Active7d: h.Active7d, LastAccess: last,
		AI7d: h.AI7d, AI30d: h.AI30d,
	}
}

// boDashboard devolve o painel do operador (BO-15).
func (s *Server) boDashboard(w http.ResponseWriter, r *http.Request) {
	d, err := s.backoffice.Dashboard(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	resp := dashboardResponse{
		GeneratedAt: d.GeneratedAt.UTC(), Schools: d.Schools, ActiveSchools: d.ActiveSchools,
		Users: d.Users, ActiveUsers: d.ActiveUsers, PendingUsers: d.PendingUsers,
		ActivationRate: d.ActivationRate, Active7d: d.Active7d, AI7d: d.AI7d, AI30d: d.AI30d,
		AIByDay: []aiDayResponse{}, PerSchool: []dashboardSchoolResponse{},
		Expiring: []expiringInviteResponse{}, LowActivation: []dashboardSchoolResponse{},
	}
	for _, a := range d.AIByDay {
		resp.AIByDay = append(resp.AIByDay, aiDayResponse{Day: a.Day, Count: a.Count})
	}
	for _, h := range d.PerSchool {
		resp.PerSchool = append(resp.PerSchool, toDashboardSchool(h))
	}
	for _, h := range d.LowActivation {
		resp.LowActivation = append(resp.LowActivation, toDashboardSchool(h))
	}
	for _, e := range d.Expiring {
		resp.Expiring = append(resp.Expiring, expiringInviteResponse{
			UserID: e.UserID, Name: e.Name, Login: e.Login, Role: string(e.Role),
			SchoolID: e.SchoolID, SchoolName: e.SchoolName, ExpiresAt: e.ExpiresAt.UTC(),
		})
	}
	writeJSON(w, http.StatusOK, resp)
}
