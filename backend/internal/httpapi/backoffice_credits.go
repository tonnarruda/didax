package httpapi

import (
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Rotas de créditos de IA do backoffice (SPEC-018 F3).

func (s *Server) registerBackofficeCredits(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/credits", s.operatorCan(operator.PermAIUsageRead, s.boCreditsOverview))
	mux.HandleFunc("GET /v1/backoffice/credits/calibration", s.operatorCan(operator.PermAIUsageRead, s.boCreditsCalibration))
	mux.HandleFunc("GET /v1/backoffice/credits/consumption", s.operatorCan(operator.PermAIUsageRead, s.boCreditsConsumption))
	mux.HandleFunc("GET /v1/backoffice/ai/spend", s.operatorCan(operator.PermAIUsageRead, s.boAISpend))
	mux.HandleFunc("GET /v1/backoffice/credits/weights", s.operatorCan(operator.PermAIUsageRead, s.boCreditWeights))
	mux.HandleFunc("POST /v1/backoffice/credits/weights", s.operatorCan(operator.PermAIUsageWrite, s.boSaveCreditWeights))
	mux.HandleFunc("POST /v1/backoffice/credits/topups", s.operatorCan(operator.PermFinanceWrite, s.boAddTopup))
	mux.HandleFunc("POST /v1/backoffice/credits/balance-checks", s.operatorCan(operator.PermFinanceWrite, s.boAddBalanceCheck))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/credits", s.operatorCan(operator.PermAIUsageRead, s.boSchoolCredits))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/credits/statement", s.operatorCan(operator.PermAIUsageRead, s.boSchoolStatement))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/credits/statement/pdf", s.operatorCan(operator.PermAIUsageRead, s.boSchoolStatementPDF))
	mux.HandleFunc("PATCH /v1/backoffice/schools/{id}/credits", s.operatorCan(operator.PermAIUsageWrite, s.boSetSchoolCredits))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/credits/grants", s.operatorCan(operator.PermAIUsageWrite, s.boGrantCredits))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/credits/grants/{grantId}/adjust", s.operatorCan(operator.PermAIUsageWrite, s.boAdjustCredits))
}

type boGrantJSON struct {
	ID         string    `json:"id"`
	Credits    int       `json:"credits"`
	Remaining  int       `json:"remaining"`
	Reason     string    `json:"reason"`
	Note       string    `json:"note"`
	OperatorID string    `json:"operator_id"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Usable     bool      `json:"usable"`
}

func toBOGrant(g credits.Grant, now time.Time) boGrantJSON {
	return boGrantJSON{
		ID: g.ID, Credits: g.Credits, Remaining: g.Remaining, Reason: string(g.Reason), Note: g.Note,
		OperatorID: g.OperatorID, CreatedAt: g.CreatedAt.UTC(), ExpiresAt: g.ExpiresAt.UTC(), Usable: g.Usable(now),
	}
}

type boEntryJSON struct {
	ID         string    `json:"id"`
	At         time.Time `json:"at"`
	Kind       string    `json:"kind"`
	UserID     string    `json:"user_id"`
	UserName   string    `json:"user_name"`
	Feature    string    `json:"feature"`
	Credits    int       `json:"credits"`
	Source     string    `json:"source"`
	Reason     string    `json:"reason"`
	Note       string    `json:"note"`
	OperatorID string    `json:"operator_id"`
}

type boBalanceJSON struct {
	Period    string `json:"period"`
	Mode      string `json:"mode"`
	Allowance int    `json:"allowance"`
	Used      int    `json:"used"`
	Available int    `json:"available"`
	Blocked   bool   `json:"blocked"`
}

func toBOBalance(b appcredits.Balance) boBalanceJSON {
	return boBalanceJSON{
		Period: b.Period, Mode: string(b.Mode),
		Allowance: b.Allowance, Used: b.Used, Available: b.Available, Blocked: b.Blocked,
	}
}

func (s *Server) boSchoolCredits(w http.ResponseWriter, r *http.Request) {
	sc, err := s.backoffice.SchoolCredits(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	now := time.Now()
	if s.credits != nil {
		now = s.credits.Now()
	}
	names := map[string]string{}
	byUser := make([]creditUserResponse, 0, len(sc.Usage.ByUser))
	for _, u := range sc.Usage.ByUser {
		names[u.UserID] = u.Name
		byUser = append(byUser, creditUserResponse{UserID: u.UserID, Name: u.Name, Credits: u.Credits})
	}
	byFeature := make([]creditFeatureResponse, 0, len(sc.Usage.ByFeature))
	for _, f := range sc.Usage.ByFeature {
		byFeature = append(byFeature, creditFeatureResponse{Feature: string(f.Feature), Credits: f.Credits})
	}
	grants := make([]boGrantJSON, 0, len(sc.Grants))
	for _, g := range sc.Grants {
		grants = append(grants, toBOGrant(g, now))
	}
	entries := make([]boEntryJSON, 0, len(sc.Entries))
	for _, e := range sc.Entries {
		entries = append(entries, boEntryJSON{
			ID: e.ID, At: e.At.UTC(), Kind: string(e.Kind), UserID: e.UserID, UserName: names[e.UserID],
			Feature: string(e.Feature), Credits: e.Credits, Source: e.Source, Reason: string(e.Reason),
			Note: e.Note, OperatorID: e.OperatorID,
		})
	}
	// Margem da IA no mês (SPEC-024 EX-03): null sem contrato vigente.
	var margin any
	if m := sc.Margin; m != nil {
		margin = map[string]any{
			"revenue_cents": m.RevenueCents, "cost_micro_usd": m.CostMicroUSD, "cost_cents": m.CostCents,
			"margin_cents": m.MarginCents, "brl_per_usd_cents": m.BRLPerUSDCents,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"balance": toBOBalance(sc.Usage.Balance), "by_user": byUser, "by_feature": byFeature,
		"grants": grants, "entries": entries, "packages": credits.Packages, "margin": margin,
	})
}

type boSetCreditsRequest struct {
	CreditsMonthly *int   `json:"credits_monthly"`
	CreditsMode    string `json:"credits_mode"`
}

func (s *Server) boSetSchoolCredits(w http.ResponseWriter, r *http.Request) {
	var req boSetCreditsRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// Sem o campo, recusa: um cliente antigo mandando credits_per_teacher não
	// pode zerar a franquia da escola por omissão.
	if req.CreditsMonthly == nil {
		s.writeError(w, r, lessonplan.Invalid("informe a franquia mensal da escola",
			lessonplan.FieldError{Field: "credits_monthly", Reason: "required"}))
		return
	}
	sc, err := s.backoffice.SetSchoolCredits(r.Context(), r.PathValue("id"), *req.CreditsMonthly, school.CreditsMode(req.CreditsMode))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	monthly, mode := sc.Credits()
	writeJSON(w, http.StatusOK, map[string]any{"credits_monthly": monthly, "credits_mode": string(mode)})
}

type boGrantRequest struct {
	Package string `json:"package"`
	Credits int    `json:"credits"`
	Reason  string `json:"reason"`
	Note    string `json:"note"`
}

func (s *Server) boGrantCredits(w http.ResponseWriter, r *http.Request) {
	var req boGrantRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	g, err := s.backoffice.GrantCredits(r.Context(), r.PathValue("id"), req.Package, req.Credits, credits.Reason(req.Reason), req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBOGrant(g, g.CreatedAt))
}

type boAdjustRequest struct {
	Credits int    `json:"credits"`
	Note    string `json:"note"`
}

func (s *Server) boAdjustCredits(w http.ResponseWriter, r *http.Request) {
	var req boAdjustRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	g, err := s.backoffice.AdjustCredits(r.Context(), r.PathValue("id"), r.PathValue("grantId"), req.Credits, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	now := time.Now()
	if s.credits != nil {
		now = s.credits.Now()
	}
	writeJSON(w, http.StatusOK, toBOGrant(g, now))
}

type boTopupRequest struct {
	AmountUSD float64 `json:"amount_usd"`
	Note      string  `json:"note"`
}

type boTopupJSON struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"` // "aporte" ou "conferencia"
	AmountMicroUSD int64     `json:"amount_micro_usd"`
	At             time.Time `json:"at"`
	Note           string    `json:"note"`
	OperatorID     string    `json:"operator_id"`
}

func toBOTopup(t ports.AnthropicTopup) boTopupJSON {
	kind := "aporte"
	if t.Kind == ports.TopupBalanceCheck {
		kind = "conferencia"
	}
	return boTopupJSON{ID: t.ID, Kind: kind, AmountMicroUSD: t.AmountMicroUSD, At: t.At.UTC(), Note: t.Note, OperatorID: t.OperatorID}
}

func (s *Server) boAddTopup(w http.ResponseWriter, r *http.Request) {
	var req boTopupRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if math.IsNaN(req.AmountUSD) || math.IsInf(req.AmountUSD, 0) {
		s.writeError(w, r, lessonplan.Invalid("valor do aporte inválido", lessonplan.FieldError{Field: "amount_usd", Reason: "invalid"}))
		return
	}
	t, err := s.backoffice.AddTopup(r.Context(), int64(math.Round(req.AmountUSD*1e6)), req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBOTopup(t))
}

type boBalanceCheckRequest struct {
	BalanceUSD *float64 `json:"balance_usd"`
	Note       string   `json:"note"`
}

func (s *Server) boAddBalanceCheck(w http.ResponseWriter, r *http.Request) {
	var req boBalanceCheckRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.BalanceUSD == nil || math.IsNaN(*req.BalanceUSD) || math.IsInf(*req.BalanceUSD, 0) {
		s.writeError(w, r, lessonplan.Invalid("saldo inválido", lessonplan.FieldError{Field: "balance_usd", Reason: "invalid"}))
		return
	}
	t, err := s.backoffice.AddBalanceCheck(r.Context(), int64(math.Round(*req.BalanceUSD*1e6)), req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBOTopup(t))
}

type boSchoolCreditLineJSON struct {
	SchoolID   string        `json:"school_id"`
	SchoolName string        `json:"school_name"`
	Percent    int           `json:"percent"`
	Balance    boBalanceJSON `json:"balance"`
}

func (s *Server) boCreditsOverview(w http.ResponseWriter, r *http.Request) {
	o, err := s.backoffice.CreditsOverview(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	lines := func(in []backoffice.SchoolCreditLine) []boSchoolCreditLineJSON {
		out := make([]boSchoolCreditLineJSON, 0, len(in))
		for _, l := range in {
			out = append(out, boSchoolCreditLineJSON{SchoolID: l.SchoolID, SchoolName: l.SchoolName, Percent: l.Percent, Balance: toBOBalance(l.Balance)})
		}
		return out
	}
	a := o.Anthropic
	topups := make([]boTopupJSON, 0, len(a.Topups))
	for _, t := range a.Topups {
		topups = append(topups, toBOTopup(t))
	}
	var check any
	if a.Check != nil {
		check = toBOTopup(*a.Check)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"period": o.Period, "schools": lines(o.Schools), "above_80": lines(o.Above80),
		"anthropic": map[string]any{
			"check":                       check,
			"purchased_after_check":       a.PurchasedAfterCheck,
			"spent_calls":                 a.SpentCalls,
			"spent_partial":               a.SpentPartial,
			"spent_unpriced":              a.SpentUnpriced,
			"topups":                      topups,
			"purchased_micro_usd":         a.PurchasedMicroUSD,
			"spent_micro_usd":             a.SpentMicroUSD,
			"available_micro_usd":         a.AvailableMicroUSD,
			"committed_unspent_micro_usd": a.CommittedUnspentMicro,
			"below_committed":             a.BelowCommitted,
			"suggested_topup_micro_usd":   a.SuggestedTopupMicro,
			"spent_since":                 a.SpentSince,
			"micro_usd_per_credit":        credits.MicroUSDPerCredit,
		},
	})
}

func (s *Server) boCreditsCalibration(w http.ResponseWriter, r *http.Request) {
	months, _ := strconv.Atoi(r.URL.Query().Get("months"))
	rep, err := s.backoffice.Calibration(r.Context(), months)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	features := make([]map[string]any, 0, len(rep.Features))
	for _, x := range rep.Features {
		features = append(features, map[string]any{
			"feature": string(x.Feature), "weight": x.Weight, "credits": x.Credits, "calls": x.Calls,
			"cost_micro_usd": x.CostMicroUSD, "error_cost_micro_usd": x.ErrorCostMicroUSD,
			"micro_usd_per_credit": x.MicroUSDPerCred, "flag": x.Flag,
			"uses": math.Round(x.Uses*10) / 10, "suggested": x.Suggested, "basis": x.Basis,
		})
	}
	out := make([]map[string]any, 0, len(rep.Rows))
	for _, x := range rep.Rows {
		out = append(out, map[string]any{
			"period": x.Period, "feature": string(x.Feature), "credits": x.Credits, "calls": x.Calls,
			"cost_micro_usd": x.CostMicroUSD, "error_cost_micro_usd": x.ErrorCostMicroUSD,
			"micro_usd_per_credit": x.MicroUSDPerCred, "flag": x.Flag,
			"weight": x.Weight, "weights_version": x.Version,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": out, "features": features, "weights": toBOWeights(rep.Table),
		"reference_micro_usd_per_credit": credits.MicroUSDPerCredit, "max_weight": credits.MaxWeight,
	})
}

func (s *Server) boCreditsConsumption(w http.ResponseWriter, r *http.Request) {
	c, err := s.backoffice.CreditsConsumption(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	schools := make([]map[string]any, 0, len(c.Schools))
	for _, x := range c.Schools {
		schools = append(schools, map[string]any{
			"school_id": x.SchoolID, "school_name": x.SchoolName, "mode": string(x.Mode),
			"allowance": x.Allowance, "used": x.Used, "percent": x.Percent, "available": x.Available,
			"extra_credits": x.ExtraCredits, "extra_remaining": x.ExtraRemaining,
			"credits": x.Credits, "from_packages": x.FromPackages, "overage": x.Overage,
			"calls": x.Calls, "cost_micro_usd": x.CostMicroUSD, "unpriced": x.Unpriced,
			"micro_usd_per_credit": x.MicroUSDPerCred, "flag": x.Flag,
			"top_feature": string(x.TopFeature), "top_cost_micro_usd": x.TopCost,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"period": c.Period, "current": c.Current, "periods": c.Periods, "schools": schools,
		"cost_micro_usd": c.CostMicroUSD, "credits": c.Credits, "calls": c.Calls, "unpriced": c.Unpriced,
		"spent_7d_micro_usd":             c.Spent7dMicroUSD,
		"reference_micro_usd_per_credit": credits.MicroUSDPerCredit,
	})
}

type boWeightsJSON struct {
	Version    string         `json:"version"`
	Weights    map[string]int `json:"weights"`
	At         *time.Time     `json:"at"`
	OperatorID string         `json:"operator_id"`
	Note       string         `json:"note"`
	Default    bool           `json:"default"`
}

func toBOWeights(t credits.WeightTable) boWeightsJSON {
	out := boWeightsJSON{Version: t.Version, Weights: map[string]int{}, OperatorID: t.OperatorID, Note: t.Note, Default: t.Default}
	for f, w := range t.Weights {
		out.Weights[string(f)] = w
	}
	if !t.At.IsZero() {
		at := t.At.UTC()
		out.At = &at
	}
	return out
}

func (s *Server) boCreditWeights(w http.ResponseWriter, r *http.Request) {
	cur, hist, err := s.backoffice.CreditWeights(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]boWeightsJSON, 0, len(hist))
	for _, t := range hist {
		items = append(items, toBOWeights(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"current": toBOWeights(cur), "history": items, "max_weight": credits.MaxWeight})
}

type boSaveWeightsRequest struct {
	BaseVersion string         `json:"base_version"`
	Weights     map[string]int `json:"weights"`
	Note        string         `json:"note"`
}

func (s *Server) boSaveCreditWeights(w http.ResponseWriter, r *http.Request) {
	var req boSaveWeightsRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	in := make(map[usage.Feature]int, len(req.Weights))
	for f, n := range req.Weights {
		in[usage.Feature(f)] = n
	}
	t, err := s.backoffice.SaveCreditWeights(r.Context(), req.BaseVersion, in, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBOWeights(t))
}

// boSchoolStatement é o extrato mensal da escola (CR-13): resumo, uso por
// pessoa e por funcionalidade e as movimentações. Só créditos, sem dinheiro.
func (s *Server) boSchoolStatement(w http.ResponseWriter, r *http.Request) {
	sc, st, err := s.backoffice.SchoolStatement(r.Context(), r.PathValue("id"), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type person struct {
		UserID  string `json:"user_id"`
		Name    string `json:"name"`
		Role    string `json:"role"`
		Credits int    `json:"credits"`
		Uses    int    `json:"uses"`
	}
	type feature struct {
		Feature string `json:"feature"`
		Credits int    `json:"credits"`
		Uses    int    `json:"uses"`
	}
	byUser := make([]person, 0, len(st.ByUser))
	for _, u := range st.ByUser {
		byUser = append(byUser, person{UserID: u.UserID, Name: u.Name, Role: u.Role, Credits: u.Credits, Uses: u.Uses})
	}
	byFeature := make([]feature, 0, len(st.ByFeature))
	for _, f := range st.ByFeature {
		byFeature = append(byFeature, feature{Feature: string(f.Feature), Credits: f.Credits, Uses: f.Uses})
	}
	entries := make([]boEntryJSON, 0, len(st.Entries))
	for _, e := range st.Entries {
		entries = append(entries, boEntryJSON{
			ID: e.ID, At: e.At.UTC(), Kind: string(e.Kind), UserID: e.UserID, UserName: st.Names[e.UserID],
			Feature: string(e.Feature), Credits: e.Credits, Source: e.Source, Reason: string(e.Reason),
			Note: e.Note, OperatorID: e.OperatorID,
		})
	}
	_, mode := sc.Credits()
	writeJSON(w, http.StatusOK, map[string]any{
		"school": map[string]any{
			"id": sc.ID, "name": sc.Name, "legal_name": sc.LegalName, "cnpj": sc.CNPJ,
			"city": sc.Address.City, "uf": sc.Address.UF, "credits_mode": string(mode),
		},
		"period": st.Period, "current": st.Current, "periods": st.Periods,
		"summary": map[string]any{
			"allowance": st.Allowance, "used": st.Used, "uses": st.Uses,
			"from_allowance": st.FromAllowance, "from_packages": st.FromPackages, "overage": st.Overage,
			"refunded": st.Refunded, "granted": st.Granted, "adjusted": st.Adjusted,
		},
		"by_user": byUser, "by_feature": byFeature, "entries": entries,
	})
}

// boSchoolStatementPDF baixa o extrato do mês em PDF (CR-13), o mesmo da
// prévia, para o operador enviar à escola.
func (s *Server) boSchoolStatementPDF(w http.ResponseWriter, r *http.Request) {
	f, err := s.backoffice.SchoolStatementPDF(r.Context(), r.PathValue("id"), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+f.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(f.Body)
}
