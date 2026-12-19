package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
)

// Gastos de IA em reais (aba Gastos da página IA do backoffice). Custo em
// centavos de real, convertido pelo câmbio do contrato de cada escola; o
// valor em micro-dólares vai junto para conferir com o Console da Anthropic.

type spendLineJSON struct {
	Calls             int   `json:"calls"`
	Errors            int   `json:"errors"`
	InputTokens       int64 `json:"input_tokens"`
	OutputTokens      int64 `json:"output_tokens"`
	CacheReadTokens   int64 `json:"cache_read_tokens"`
	CacheWriteTokens  int64 `json:"cache_write_tokens"`
	CostMicroUSD      int64 `json:"cost_micro_usd"`
	CostCents         int64 `json:"cost_cents"`
	ErrorCostMicroUSD int64 `json:"error_cost_micro_usd"`
	ErrorCostCents    int64 `json:"error_cost_cents"`
	Unpriced          int   `json:"unpriced"`
	Refunds           int   `json:"refunds"`
	RefundedCredits   int   `json:"refunded_credits"`
}

func toSpendLine(l backoffice.SpendLine) spendLineJSON {
	return spendLineJSON{
		Calls: l.Calls, Errors: l.Errors, InputTokens: l.Tokens.Input, OutputTokens: l.Tokens.Output,
		CacheReadTokens: l.Tokens.CacheRead, CacheWriteTokens: l.Tokens.CacheWrite,
		CostMicroUSD: l.CostMicroUSD, CostCents: l.CostCents, ErrorCostMicroUSD: l.ErrorCostMicroUSD,
		ErrorCostCents: l.ErrorCostCents, Unpriced: l.Unpriced, Refunds: l.Refunds, RefundedCredits: l.RefundedCredits,
	}
}

func (s *Server) boAISpend(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	v, err := s.backoffice.AISpend(r.Context(), q.Get("period"), q.Get("school"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type feature struct {
		Feature string `json:"feature"`
		spendLineJSON
	}
	type model struct {
		Model string `json:"model"`
		spendLineJSON
		CacheSavingMicroUSD int64 `json:"cache_saving_micro_usd"`
		CacheSavingCents    int64 `json:"cache_saving_cents"`
	}
	type school struct {
		SchoolID   string `json:"school_id"`
		SchoolName string `json:"school_name"`
		spendLineJSON
		RevenueCents   int64  `json:"revenue_cents"`
		BRLPerUSDCents int64  `json:"brl_per_usd_cents"`
		TopFeature     string `json:"top_feature"`
	}
	type person struct {
		UserID string `json:"user_id"`
		Name   string `json:"name"`
		Role   string `json:"role"`
		spendLineJSON
		TopFeature string `json:"top_feature"`
	}
	type day struct {
		Day       string `json:"day"`
		Calls     int    `json:"calls"`
		CostCents int64  `json:"cost_cents"`
	}
	out := struct {
		Period          string        `json:"period"`
		Current         bool          `json:"current"`
		Periods         []string      `json:"periods"`
		SchoolID        string        `json:"school_id"`
		SchoolName      string        `json:"school_name"`
		BRLPerUSDCents  int64         `json:"brl_per_usd_cents"`
		Total           spendLineJSON `json:"total"`
		RevenueCents    int64         `json:"revenue_cents"`
		ProjectionCents int64         `json:"projection_cents"`
		DaysElapsed     int           `json:"days_elapsed"`
		DaysInMonth     int           `json:"days_in_month"`
		Features        []feature     `json:"features"`
		Models          []model       `json:"models"`
		Schools         []school      `json:"schools"`
		People          []person      `json:"people"`
		Days            []day         `json:"days"`
	}{
		Period: v.Period, Current: v.Current, Periods: v.Periods, SchoolID: v.SchoolID, SchoolName: v.SchoolName,
		BRLPerUSDCents: v.BRLPerUSDCents, Total: toSpendLine(v.Total), RevenueCents: v.RevenueCents,
		ProjectionCents: v.ProjectionCents, DaysElapsed: v.DaysElapsed, DaysInMonth: v.DaysInMonth,
		Features: []feature{}, Models: []model{}, Schools: []school{}, People: []person{}, Days: []day{},
	}
	for _, f := range v.Features {
		out.Features = append(out.Features, feature{Feature: string(f.Feature), spendLineJSON: toSpendLine(f.SpendLine)})
	}
	for _, m := range v.Models {
		out.Models = append(out.Models, model{Model: m.Model, spendLineJSON: toSpendLine(m.SpendLine),
			CacheSavingMicroUSD: m.CacheSavingMicroUSD, CacheSavingCents: m.CacheSavingCents})
	}
	for _, sc := range v.Schools {
		out.Schools = append(out.Schools, school{SchoolID: sc.SchoolID, SchoolName: sc.SchoolName, spendLineJSON: toSpendLine(sc.SpendLine),
			RevenueCents: sc.RevenueCents, BRLPerUSDCents: sc.BRLPerUSDCents, TopFeature: string(sc.TopFeature)})
	}
	for _, p := range v.People {
		out.People = append(out.People, person{UserID: p.UserID, Name: p.Name, Role: p.Role, spendLineJSON: toSpendLine(p.SpendLine),
			TopFeature: string(p.TopFeature)})
	}
	for _, d := range v.Days {
		out.Days = append(out.Days, day(d))
	}
	writeJSON(w, http.StatusOK, out)
}
