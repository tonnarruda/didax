package httpapi

import (
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

type dashboardSchoolResponse struct {
	// SPEC-024 EX-03: custo de IA do mês e margem do contrato (nil sem contrato).
	CostMonth      int64               `json:"cost_month_micro_usd"`
	MarginMonth    *int64              `json:"margin_month_cents"`
	ID             string              `json:"id"`
	Name           string              `json:"name"`
	Status         string              `json:"status"`
	Students       int                 `json:"students"`
	Active         int                 `json:"active"`
	Pending        int                 `json:"pending"`
	ActivationRate float64             `json:"activation_rate"`
	Active7d       int                 `json:"active_7d"`
	LastAccess     *time.Time          `json:"last_access,omitempty"`
	AI7d           int                 `json:"ai_7d"`
	AI30d          int                 `json:"ai_30d"`
	AIByFeature    []aiFeatureResponse `json:"ai_by_feature"`
	CostMicroUSD   int64               `json:"cost_30d_micro_usd"`
	Unpriced30d    int                 `json:"unpriced_30d"`
	Tokens30d      aiTokensResponse    `json:"ai_tokens_30d"`
	Users          []aiUserResponse    `json:"ai_users"`
}

// aiTokensResponse são os tokens consumidos no período.
type aiTokensResponse struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cache_read"`
	CacheWrite int64 `json:"cache_write"`
}

// aiUserResponse é o consumo de IA de um usuário da escola nos últimos 30 dias.
type aiUserResponse struct {
	UserID       string              `json:"user_id"`
	Name         string              `json:"name"`
	Role         string              `json:"role"`
	Count        int                 `json:"count"`
	Errors       int                 `json:"errors"`
	Tokens       aiTokensResponse    `json:"tokens"`
	CostMicroUSD int64               `json:"cost_micro_usd"`
	Unpriced     int                 `json:"unpriced"`
	ByFeature    []aiFeatureResponse `json:"by_feature"`
}

func toAITokens(t usage.Tokens) aiTokensResponse {
	return aiTokensResponse{Input: t.Input, Output: t.Output, CacheRead: t.CacheRead, CacheWrite: t.CacheWrite}
}

func toAIUsers(in []backoffice.UserAIUsage) []aiUserResponse {
	out := make([]aiUserResponse, 0, len(in))
	for _, u := range in {
		out = append(out, aiUserResponse{
			UserID: u.UserID, Name: u.Name, Role: string(u.Role), Count: u.Count, Errors: u.Errors,
			Tokens:       toAITokens(u.Tokens),
			CostMicroUSD: u.CostMicroUSD, Unpriced: u.Unpriced, ByFeature: toAIFeatures(u.ByFeature),
		})
	}
	return out
}

// aiModelResponse é o consumo de um modelo nos últimos 30 dias.
type aiModelResponse struct {
	Model        string           `json:"model"`
	Count        int              `json:"count"`
	Errors       int              `json:"errors"`
	Tokens       aiTokensResponse `json:"tokens"`
	CostMicroUSD int64            `json:"cost_micro_usd"`
	Unpriced     int              `json:"unpriced"`
}

// aiFeatureResponse é o total de chamadas ao modelo de uma funcionalidade nos últimos 30 dias.
type aiFeatureResponse struct {
	Feature      string   `json:"feature"`
	Count        int      `json:"count"`
	Errors       int      `json:"errors"`
	CostMicroUSD int64    `json:"cost_micro_usd"`
	Models       []string `json:"models"`
}

func toAIFeatures(in []backoffice.AIFeatureUsage) []aiFeatureResponse {
	out := make([]aiFeatureResponse, 0, len(in))
	for _, f := range in {
		models := f.Models
		if models == nil {
			models = []string{}
		}
		out = append(out, aiFeatureResponse{Feature: string(f.Feature), Count: f.Count, Errors: f.Errors, CostMicroUSD: f.CostMicroUSD, Models: models})
	}
	return out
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
	Day          string `json:"day"`
	Count        int    `json:"count"`
	CostMicroUSD int64  `json:"cost_micro_usd"`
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
	CostMicroUSD   int64                     `json:"cost_30d_micro_usd"`
	Cost7d         int64                     `json:"cost_7d_micro_usd"`
	CostPrev7d     int64                     `json:"cost_prev_7d_micro_usd"`
	MonthStart     string                    `json:"month_start"`
	CostMonth      int64                     `json:"cost_month_micro_usd"`
	AIMonth        int                       `json:"ai_month"`
	Unpriced30d    int                       `json:"unpriced_30d"`
	AIByModel      []aiModelResponse         `json:"ai_by_model"`
	AIByDay        []aiDayResponse           `json:"ai_by_day"`
	AIByFeature    []aiFeatureResponse       `json:"ai_by_feature"`
	PerSchool      []dashboardSchoolResponse `json:"per_school"`
	Expiring       []expiringInviteResponse  `json:"expiring_invites"`
	LowActivation  []dashboardSchoolResponse `json:"low_activation"`
	// SPEC-024 PO-01 e BL-06.
	Attention []attentionResponse `json:"attention"`
	Billing   billingTotalsJSON   `json:"billing"`
}

type attentionResponse struct {
	SchoolID   string `json:"school_id"`
	SchoolName string `json:"school_name"`
	Kind       string `json:"kind"`
	Detail     string `json:"detail"`
}

type billingTotalsJSON struct {
	DueMonthCents  int64 `json:"due_month_cents"`
	PaidMonthCents int64 `json:"paid_month_cents"`
	OverdueCents   int64 `json:"overdue_cents"`
	ForecastCents  int64 `json:"forecast_cents"`
	Contracts      int   `json:"contracts"`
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
		AI7d: h.AI7d, AI30d: h.AI30d, AIByFeature: toAIFeatures(h.AIByFeature),
		CostMicroUSD: h.Cost30d, Unpriced30d: h.Unpriced30d, Users: toAIUsers(h.Users30d),
		Tokens30d: toAITokens(h.Tokens30d), CostMonth: h.CostMonth, MarginMonth: h.MarginMonthCents,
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
		CostMicroUSD: d.Cost30d, Unpriced30d: d.Unpriced30d, Cost7d: d.Cost7d, CostPrev7d: d.CostPrev7d,
		MonthStart: d.MonthStart, CostMonth: d.CostMonth, AIMonth: d.AIMonth,
		AIByModel: []aiModelResponse{},
		AIByDay:   []aiDayResponse{}, AIByFeature: toAIFeatures(d.AIByFeature), PerSchool: []dashboardSchoolResponse{},
		Expiring: []expiringInviteResponse{}, LowActivation: []dashboardSchoolResponse{},
		Attention: []attentionResponse{}, Billing: billingTotalsJSON(d.Billing),
	}
	for _, a := range d.Attention {
		resp.Attention = append(resp.Attention, attentionResponse(a))
	}
	for _, a := range d.AIByDay {
		resp.AIByDay = append(resp.AIByDay, aiDayResponse{Day: a.Day, Count: a.Count, CostMicroUSD: a.CostMicroUSD})
	}
	for _, m := range d.AIByModel {
		resp.AIByModel = append(resp.AIByModel, aiModelResponse{
			Model: m.Model, Count: m.Count, Errors: m.Errors, Tokens: toAITokens(m.Tokens),
			CostMicroUSD: m.CostMicroUSD, Unpriced: m.Unpriced,
		})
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
	redactDashboard(&resp, operatorFrom(r.Context()).ref)
	writeJSON(w, http.StatusOK, resp)
}

// redactDashboard tira do painel o que o perfil não pode ver (§3.7): custos,
// margens e mensalidades só com a permissão financeiro; avisos de contrato só
// com comercial. Esconder na tela não basta: o dado não sai da API.
func redactDashboard(d *dashboardResponse, ref backoffice.OperatorRef) {
	finance := ref.Can(operator.PermFinanceRead)
	commercial := ref.Can(operator.PermContractsRead)
	if !finance {
		d.CostMicroUSD, d.Cost7d, d.CostPrev7d, d.CostMonth = 0, 0, 0, 0
		d.Billing = billingTotalsJSON{}
		for i := range d.AIByModel {
			d.AIByModel[i].CostMicroUSD = 0
		}
		for i := range d.AIByDay {
			d.AIByDay[i].CostMicroUSD = 0
		}
		stripFeatureCost(d.AIByFeature)
		for _, list := range [][]dashboardSchoolResponse{d.PerSchool, d.LowActivation} {
			for i := range list {
				list[i].CostMicroUSD, list[i].CostMonth, list[i].MarginMonth = 0, 0, nil
				stripFeatureCost(list[i].AIByFeature)
				for j := range list[i].Users {
					list[i].Users[j].CostMicroUSD = 0
					stripFeatureCost(list[i].Users[j].ByFeature)
				}
			}
		}
	}
	kept := d.Attention[:0]
	for _, a := range d.Attention {
		switch a.Kind {
		case backoffice.AttentionOverdue, backoffice.AttentionNegative, backoffice.AttentionAIShare, backoffice.AttentionAIExceptional:
			if !finance {
				continue
			}
		case backoffice.AttentionExpired, backoffice.AttentionExpiring, backoffice.AttentionLiteracyPack:
			if !commercial {
				continue
			}
		}
		kept = append(kept, a)
	}
	d.Attention = kept
}

func stripFeatureCost(list []aiFeatureResponse) {
	for i := range list {
		list[i].CostMicroUSD = 0
	}
}
