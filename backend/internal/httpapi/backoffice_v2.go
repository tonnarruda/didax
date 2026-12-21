package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Backoffice 2.0: consumo e limites de IA, analytics, chamados,
// configurações, feature flags e dashboard (RF-001, RF-007 a RF-009, RF-012).
func (s *Server) registerBackofficeV2(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/overview", s.operatorCan(operator.PermDashboard, s.boOverview))
	mux.HandleFunc("GET /v1/backoffice/ai/consumption", s.operatorCan(operator.PermAIUsageRead, s.boAIConsumption))
	mux.HandleFunc("GET /v1/backoffice/ai/features", s.operatorCan(operator.PermAIUsageRead, s.boAIFeatures))
	mux.HandleFunc("GET /v1/backoffice/ai/policies", s.operatorCan(operator.PermAIUsageRead, s.boAIPolicies))
	mux.HandleFunc("POST /v1/backoffice/ai/policies", s.operatorCan(operator.PermAIUsageWrite, s.boSaveAIPolicy))
	mux.HandleFunc("PUT /v1/backoffice/ai/policies/{id}", s.operatorCan(operator.PermAIUsageWrite, s.boSaveAIPolicy))
	mux.HandleFunc("DELETE /v1/backoffice/ai/policies/{id}", s.operatorCan(operator.PermAIUsageWrite, s.boDeleteAIPolicy))
	mux.HandleFunc("GET /v1/backoffice/analytics", s.operatorCan(operator.PermAnalyticsRead, s.boAnalytics))
	mux.HandleFunc("GET /v1/backoffice/tickets", s.operatorCan(operator.PermSupportRead, s.boTickets))
	mux.HandleFunc("POST /v1/backoffice/tickets", s.operatorCan(operator.PermSupportWrite, s.boCreateTicket))
	mux.HandleFunc("GET /v1/backoffice/tickets/{id}", s.operatorCan(operator.PermSupportRead, s.boTicket))
	mux.HandleFunc("PATCH /v1/backoffice/tickets/{id}", s.operatorCan(operator.PermSupportWrite, s.boUpdateTicket))
	mux.HandleFunc("GET /v1/backoffice/settings", s.operatorCan(operator.PermSettingsRead, s.boSettings))
	mux.HandleFunc("PUT /v1/backoffice/settings/{key}", s.operatorCan(operator.PermSettingsTechnical, s.boSetSetting))
	mux.HandleFunc("GET /v1/backoffice/feature-flags", s.operatorCan(operator.PermSettingsRead, s.boFeatureFlags))
	mux.HandleFunc("PUT /v1/backoffice/feature-flags/{key}", s.operatorCan(operator.PermSettingsWrite, s.boSaveFeatureFlag))
}

// ------------------------------------------------------------- dashboard --

type alertJSON struct {
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Detail   string `json:"detail,omitempty"`
	SchoolID string `json:"school_id,omitempty"`
	OrgID    string `json:"organization_id,omitempty"`
	Link     string `json:"link,omitempty"`
}

func monthSeries(list []backoffice.MonthValue) []monthValueJSON {
	out := make([]monthValueJSON, 0, len(list))
	for _, m := range list {
		out = append(out, monthValueJSON{Month: m.Month, Cents: m.Cents})
	}
	return out
}

func (s *Server) boOverview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	days, _ := strconv.Atoi(q.Get("days"))
	ov, err := s.backoffice.Overview(r.Context(), backoffice.OverviewFilter{
		Days: days, OrganizationID: q.Get("organization_id"), SchoolID: q.Get("school_id"),
		SchoolStatus: q.Get("status"), PlanID: q.Get("plan_id"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	alerts := make([]alertJSON, 0, len(ov.Alerts)+2)
	for _, a := range ov.Alerts {
		alerts = append(alerts, alertJSON(a))
	}
	// Alertas técnicos (falhas e serviços indisponíveis) para quem vê o monitoramento.
	if s.ops != nil && operatorFrom(r.Context()).ref.Can(operator.PermMonitoringRead) {
		if sum, err := s.ops.Summary(r.Context(), 24); err == nil {
			if !sum.DatabaseOK {
				alerts = append([]alertJSON{{Kind: "servico", Severity: "critico", Title: "Banco de dados indisponível", Detail: sum.DatabaseErr, Link: "monitoramento"}}, alerts...)
			}
			if sum.ErrorsTotal > 0 {
				alerts = append(alerts, alertJSON{Kind: "falha", Severity: "aviso", Title: strconv.Itoa(sum.ErrorsTotal) + " falhas do servidor nas últimas 24 h", Detail: strconv.Itoa(len(sum.Groups)) + " tipos de erro", Link: "monitoramento"})
			}
		}
	}
	features := make([]usageLineJSON, 0, len(ov.Features))
	for _, f := range ov.Features {
		features = append(features, toUsageLineJSON(f))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"from": ov.From, "to": ov.To, "generated_at": ov.GeneratedAt.UTC(),
		"orgs_active": ov.OrgsActive, "schools_total": ov.SchoolsTotal, "schools_active": ov.SchoolsActive,
		"schools_onboarding": ov.SchoolsOnboarding, "schools_suspended": ov.SchoolsSuspended,
		"teachers_registered": ov.TeachersRegistered, "teachers_active": ov.TeachersActive, "students_registered": ov.StudentsRegistered,
		"mrr_cents": ov.MRRCents, "ai_cost_cents": ov.AICostCents, "ai_operations": ov.AIOperations,
		"margin_cents": ov.MarginCents, "ai_cost_30d_cents": ov.AICost30d,
		"orgs_series": monthSeries(ov.OrgsSeries), "schools_series": monthSeries(ov.SchoolsSeries),
		"mrr_series": monthSeries(ov.MRRSeries), "ai_cost_series": monthSeries(ov.AICostSeries),
		"features": features, "alerts": alerts,
	})
}

// ------------------------------------------------------------- consumo IA --

type usageLineJSON struct {
	Key          string  `json:"key"`
	Label        string  `json:"label"`
	Extra        string  `json:"extra,omitempty"`
	Operations   int     `json:"operations"`
	Errors       int     `json:"errors"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostMicroUSD int64   `json:"cost_micro_usd"`
	CostCents    int64   `json:"cost_cents"`
	AvgCents     int64   `json:"avg_cost_cents"`
	SuccessRate  float64 `json:"success_rate"`
	Features     int     `json:"features"`
}

func toUsageLineJSON(l backoffice.UsageLine) usageLineJSON {
	return usageLineJSON{Key: l.Key, Label: l.Label, Extra: l.Extra, Operations: l.Operations, Errors: l.Errors,
		InputTokens: l.InputTokens, OutputTokens: l.OutputTokens, CostMicroUSD: l.CostMicroUSD, CostCents: l.CostCents,
		AvgCents: l.AvgCostCents(), SuccessRate: l.SuccessRate(), Features: l.Features}
}

func usageLines(list []backoffice.UsageLine) []usageLineJSON {
	out := make([]usageLineJSON, 0, len(list))
	for _, l := range list {
		out = append(out, toUsageLineJSON(l))
	}
	return out
}

func (s *Server) boAIConsumption(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	c, err := s.backoffice.AIConsumption(r.Context(), backoffice.ConsumptionFilter{
		From: q.Get("from"), To: q.Get("to"), OrganizationID: q.Get("organization_id"), SchoolID: q.Get("school_id"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"from": c.From, "to": c.To, "brl_per_usd_cents": c.BRLPerUSDCents, "total": toUsageLineJSON(c.Total),
		"by_organization": usageLines(c.ByOrganization), "by_school": usageLines(c.BySchool), "by_teacher": usageLines(c.ByTeacher),
		"by_model": usageLines(c.ByModel), "by_feature": usageLines(c.ByFeature), "by_day": usageLines(c.ByDay), "by_month": usageLines(c.ByMonth),
	})
}

func (s *Server) boAIFeatures(w http.ResponseWriter, r *http.Request) {
	items := []map[string]string{}
	for _, f := range backoffice.MonitoredFeatures() {
		items = append(items, map[string]string{"key": string(f), "label": backoffice.FeatureLabel(f)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type aiPolicyJSON struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Scope          string    `json:"scope"`
	PlanID         string    `json:"plan_id"`
	OrganizationID string    `json:"organization_id"`
	Feature        string    `json:"feature"`
	MonthlyOps     int       `json:"monthly_ops"`
	MonthlyCents   int64     `json:"monthly_cents"`
	AlertPercent   int       `json:"alert_percent"`
	Active         bool      `json:"active"`
	Notes          string    `json:"notes"`
	UpdatedAt      time.Time `json:"updated_at"`
	UpdatedBy      string    `json:"updated_by"`
}

func toAIPolicyJSON(p backoffice.AIPolicy) aiPolicyJSON {
	return aiPolicyJSON{ID: p.ID, Name: p.Name, Scope: p.Scope, PlanID: p.PlanID, OrganizationID: p.OrganizationID, Feature: p.Feature,
		MonthlyOps: p.MonthlyOps, MonthlyCents: p.MonthlyCents, AlertPercent: p.AlertPercent, Active: p.Active, Notes: p.Notes,
		UpdatedAt: p.UpdatedAt.UTC(), UpdatedBy: p.UpdatedBy}
}

func (s *Server) boAIPolicies(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListAIPolicies(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	status, err := s.backoffice.AIPolicyStatus(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]aiPolicyJSON, 0, len(list))
	for _, p := range list {
		items = append(items, toAIPolicyJSON(p))
	}
	st := make([]map[string]any, 0, len(status))
	for _, x := range status {
		st = append(st, map[string]any{"policy_id": x.Policy.ID, "policy_name": x.Policy.Name, "subject_type": x.SubjectType,
			"subject_id": x.SubjectID, "subject_name": x.SubjectName, "used_ops": x.UsedOps, "used_cents": x.UsedCents,
			"limit_ops": x.Policy.MonthlyOps, "limit_cents": x.Policy.MonthlyCents, "percent": x.Percent, "level": x.Level})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "status": st})
}

func (s *Server) boSaveAIPolicy(w http.ResponseWriter, r *http.Request) {
	var req aiPolicyJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.backoffice.SaveAIPolicy(r.Context(), backoffice.AIPolicy{ID: r.PathValue("id"), Name: req.Name, Scope: req.Scope,
		PlanID: req.PlanID, OrganizationID: req.OrganizationID, Feature: req.Feature, MonthlyOps: req.MonthlyOps,
		MonthlyCents: req.MonthlyCents, AlertPercent: req.AlertPercent, Active: req.Active, Notes: req.Notes})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	code := http.StatusOK
	if r.PathValue("id") == "" {
		code = http.StatusCreated
	}
	backoffice.ResetOverviewCache()
	writeJSON(w, code, toAIPolicyJSON(*p))
}

func (s *Server) boDeleteAIPolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.backoffice.DeleteAIPolicy(r.Context(), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	backoffice.ResetOverviewCache()
	w.WriteHeader(http.StatusNoContent)
}

// ------------------------------------------------------------- analytics --

func (s *Server) boAnalytics(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	a, err := s.backoffice.Analytics(r.Context(), days, r.URL.Query().Get("organization_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	schools := make([]map[string]any, 0, len(a.Schools))
	for _, h := range a.Schools {
		factors := make([]map[string]any, 0, len(h.Factors))
		for _, f := range h.Factors {
			factors = append(factors, map[string]any{"key": f.Key, "label": f.Label, "weight": f.Weight, "score": f.Score, "detail": f.Detail})
		}
		schools = append(schools, map[string]any{
			"school_id": h.SchoolID, "school_name": h.SchoolName, "organization_id": h.OrganizationID, "organization_name": h.OrganizationName,
			"status": h.Status, "score": h.Score, "class": h.Class, "factors": factors,
			"teachers_total": h.TeachersTotal, "teachers_active": h.TeachersActive, "students": h.Students,
			"days_active": h.DaysActive, "operations": h.Operations, "operations_prev": h.OperationsPrev, "features": h.Features,
			"top_features": nonNil(h.TopFeatures), "last_activity_day": h.LastActivityDay, "created_days_ago": h.CreatedDaysAgo,
		})
	}
	ranking := usageLines(a.FeatureRanking)
	writeJSON(w, http.StatusOK, map[string]any{
		"from": a.From, "to": a.To, "teachers_registered": a.TeachersRegistered, "teachers_active": a.TeachersActive,
		"teachers_active_prev": a.TeachersActivePrev, "students_registered": a.StudentsRegistered,
		"assessments": a.Assessments, "questions": a.Questions, "lesson_plans": a.LessonPlans, "essays_corrected": a.EssaysCorrected,
		"adapted": a.Adapted, "corrections": a.Corrections, "ai_operations": a.AIOperations, "ai_operations_prev": a.AIOperationsPrev,
		"schools": schools, "feature_ranking": ranking, "distribution": a.Distribution,
		"weights": s.backoffice.HealthWeightsSetting(r.Context()),
	})
}

// ------------------------------------------------------------- chamados --

type ticketJSON struct {
	ID             string           `json:"id"`
	Number         int              `json:"number"`
	Title          string           `json:"title"`
	Description    string           `json:"description"`
	Category       string           `json:"category"`
	OrganizationID string           `json:"organization_id"`
	SchoolID       string           `json:"school_id"`
	UserID         string           `json:"user_id"`
	UserName       string           `json:"user_name"`
	Assignee       string           `json:"assignee"`
	Priority       string           `json:"priority"`
	Status         string           `json:"status"`
	OpenedAt       time.Time        `json:"opened_at"`
	OpenedBy       string           `json:"opened_by"`
	ResolvedAt     *time.Time       `json:"resolved_at,omitempty"`
	UpdatedAt      time.Time        `json:"updated_at"`
	Events         []map[string]any `json:"events,omitempty"`
}

func toTicketJSON(t backoffice.Ticket, withEvents bool) ticketJSON {
	out := ticketJSON{ID: t.ID, Number: t.Number, Title: t.Title, Description: t.Description, Category: t.Category,
		OrganizationID: t.OrganizationID, SchoolID: t.SchoolID, UserID: t.UserID, UserName: t.UserName, Assignee: t.Assignee,
		Priority: t.Priority, Status: t.Status, OpenedAt: t.OpenedAt.UTC(), OpenedBy: t.OpenedBy, ResolvedAt: t.ResolvedAt, UpdatedAt: t.UpdatedAt.UTC()}
	if withEvents {
		out.Events = make([]map[string]any, 0, len(t.Events))
		for i := len(t.Events) - 1; i >= 0; i-- {
			e := t.Events[i]
			out.Events = append(out.Events, map[string]any{"at": e.At.UTC(), "by": e.By, "kind": e.Kind, "detail": e.Detail})
		}
	}
	return out
}

func (s *Server) boTickets(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListTickets(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]ticketJSON, 0, len(list))
	for _, t := range list {
		items = append(items, toTicketJSON(t, false))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "categories": backoffice.TicketCategories})
}

func (s *Server) boTicket(w http.ResponseWriter, r *http.Request) {
	t, err := s.backoffice.FindTicket(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toTicketJSON(*t, true))
}

type ticketRequest struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Category       string `json:"category"`
	OrganizationID string `json:"organization_id"`
	SchoolID       string `json:"school_id"`
	UserID         string `json:"user_id"`
	Assignee       string `json:"assignee"`
	Priority       string `json:"priority"`
}

func (q ticketRequest) input() backoffice.TicketInput {
	return backoffice.TicketInput{Title: q.Title, Description: q.Description, Category: q.Category, OrganizationID: q.OrganizationID,
		SchoolID: q.SchoolID, UserID: q.UserID, Assignee: q.Assignee, Priority: q.Priority}
}

func (s *Server) boCreateTicket(w http.ResponseWriter, r *http.Request) {
	var req ticketRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.backoffice.CreateTicket(r.Context(), req.input())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTicketJSON(*t, true))
}

type ticketUpdateRequest struct {
	Status   *string        `json:"status"`
	Priority *string        `json:"priority"`
	Assignee *string        `json:"assignee"`
	Edit     *ticketRequest `json:"edit"`
	Note     string         `json:"note"`
}

func (s *Server) boUpdateTicket(w http.ResponseWriter, r *http.Request) {
	var req ticketUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	u := backoffice.TicketUpdate{Status: req.Status, Priority: req.Priority, Assignee: req.Assignee, Note: req.Note}
	if req.Edit != nil {
		in := req.Edit.input()
		u.Edit = &in
	}
	t, err := s.backoffice.UpdateTicket(r.Context(), r.PathValue("id"), u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toTicketJSON(*t, true))
}

// -------------------------------------------------------- configurações --

func toSettingJSON(st backoffice.Setting) map[string]any {
	hist := make([]map[string]any, 0, len(st.History))
	for _, h := range st.History {
		hist = append(hist, map[string]any{"at": h.At.UTC(), "by": h.By, "before": json.RawMessage(h.Before), "after": json.RawMessage(h.After)})
	}
	out := map[string]any{"key": st.Key, "category": st.Category, "label": st.Label, "description": st.Description, "type": st.Type,
		"value": st.Value, "default": st.Default, "technical": st.Technical, "changed": st.Changed, "version": st.Version,
		"updated_by": st.UpdatedBy, "history": hist, "min": st.Min, "max": st.Max}
	if !st.UpdatedAt.IsZero() {
		out["updated_at"] = st.UpdatedAt.UTC()
	}
	return out
}

func (s *Server) boSettings(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListSettings(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, st := range list {
		items = append(items, toSettingJSON(st))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boSetSetting(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Value json.RawMessage `json:"value"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	technicalOnly := !operatorFrom(r.Context()).ref.Can(operator.PermSettingsWrite)
	st, err := s.backoffice.SetSetting(r.Context(), r.PathValue("key"), req.Value, technicalOnly)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	backoffice.ResetOverviewCache()
	writeJSON(w, http.StatusOK, toSettingJSON(*st))
}

type featureFlagJSON struct {
	Key           string    `json:"key"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Mode          string    `json:"mode"`
	Organizations []string  `json:"organizations"`
	UpdatedAt     time.Time `json:"updated_at"`
	UpdatedBy     string    `json:"updated_by"`
}

func (s *Server) boFeatureFlags(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListFeatureFlags(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]featureFlagJSON, 0, len(list))
	for _, f := range list {
		items = append(items, featureFlagJSON{Key: f.Key, Name: f.Name, Description: f.Description, Mode: f.Mode, Organizations: nonNil(f.Organizations), UpdatedAt: f.UpdatedAt.UTC(), UpdatedBy: f.UpdatedBy})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boSaveFeatureFlag(w http.ResponseWriter, r *http.Request) {
	var req featureFlagJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	f, err := s.backoffice.SaveFeatureFlag(r.Context(), backoffice.FeatureFlag{Key: r.PathValue("key"), Name: req.Name, Description: req.Description, Mode: req.Mode, Organizations: req.Organizations})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, featureFlagJSON{Key: f.Key, Name: f.Name, Description: f.Description, Mode: f.Mode, Organizations: nonNil(f.Organizations), UpdatedAt: f.UpdatedAt.UTC(), UpdatedBy: f.UpdatedBy})
}
