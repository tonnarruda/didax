package httpapi

import (
	"math"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Gastos de IA, saldo pré-pago na Anthropic e pacotes de correções do
// Letramento no backoffice (DIDAX-COM-001 §8, DIDAX-COM-002).
func (s *Server) registerBackofficeAIProvider(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/ai/spend", s.operatorCan(operator.PermAIUsageRead, s.boAISpend))
	mux.HandleFunc("GET /v1/backoffice/ai/provider-balance", s.operatorCan(operator.PermAIUsageRead, s.boProviderBalance))
	mux.HandleFunc("POST /v1/backoffice/ai/provider-balance/topups", s.operatorCan(operator.PermFinanceWrite, s.boAddTopup))
	mux.HandleFunc("POST /v1/backoffice/ai/provider-balance/checks", s.operatorCan(operator.PermFinanceWrite, s.boAddBalanceCheck))
	mux.HandleFunc("GET /v1/backoffice/ai/reserve-params", s.operatorCan(operator.PermAIUsageRead, s.boAIReserveParams))
	mux.HandleFunc("PUT /v1/backoffice/ai/reserve-params", s.operatorCan(operator.PermAIUsageWrite, s.boSaveAIReserveParams))

	mux.HandleFunc("GET /v1/backoffice/literacy/pack-offers", s.operatorCan(operator.PermContractsRead, s.boPackOffers))
	mux.HandleFunc("POST /v1/backoffice/literacy/pack-offers", s.operatorCan(operator.PermContractsWrite, s.boSavePackOffer))
	mux.HandleFunc("PUT /v1/backoffice/literacy/pack-offers/{id}", s.operatorCan(operator.PermContractsWrite, s.boSavePackOffer))
	mux.HandleFunc("GET /v1/backoffice/literacy/pack-cost", s.operatorCan(operator.PermContractsRead, s.boPackCost))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/literacy-packs", s.operatorCan(operator.PermContractsRead, s.boSchoolPacks))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/literacy-packs", s.operatorCan(operator.PermContractsWrite, s.boGrantPack))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/literacy-packs/extra", s.operatorCan(operator.PermContractsWrite, s.boGrantExtra))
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

func (s *Server) boProviderBalance(w http.ResponseWriter, r *http.Request) {
	a, err := s.backoffice.ProviderBalance(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	topups := make([]boTopupJSON, 0, len(a.Topups))
	for _, t := range a.Topups {
		topups = append(topups, toBOTopup(t))
	}
	var check any
	if a.Check != nil {
		check = toBOTopup(*a.Check)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"check": check, "purchased_after_check": a.PurchasedAfterCheck,
		"spent_calls": a.SpentCalls, "spent_partial": a.SpentPartial, "spent_unpriced": a.SpentUnpriced,
		"topups": topups, "purchased_micro_usd": a.PurchasedMicroUSD, "spent_micro_usd": a.SpentMicroUSD,
		"available_micro_usd": a.AvailableMicroUSD, "spent_since": a.SpentSince,
		"daily_burn_micro_usd": a.DailyBurnMicroUSD, "days_left": a.DaysLeft,
		"reserve": reserveSummaryJSON(a.Reserve), "suggested_topup_micro_usd": a.SuggestedTopupMicroUSD,
	})
}

type packOfferJSON = correctionpack.Offer

func (s *Server) boPackOffers(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.PackOffers(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"offers": list})
}

func (s *Server) boSavePackOffer(w http.ResponseWriter, r *http.Request) {
	var req packOfferJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	req.ID = r.PathValue("id")
	o, err := s.backoffice.SavePackOffer(r.Context(), req)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	status := http.StatusOK
	if r.PathValue("id") == "" {
		status = http.StatusCreated
	}
	writeJSON(w, status, o)
}

func (s *Server) boPackCost(w http.ResponseWriter, r *http.Request) {
	c, err := s.backoffice.LiteracyPackCost(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"from": c.From, "to": c.To, "corrections": c.Corrections, "cost_micro_usd": c.CostMicroUSD,
		"cost_cents": c.CostCents, "per_correction_cents": c.PerCorrectionCents,
		"themes_cost_micro_usd": c.ThemesCostMicroUSD, "brl_per_usd_cents": c.BRLPerUSDCents,
	})
}

type packJSON struct {
	ID          string `json:"id"`
	OfferID     string `json:"offer_id"`
	Name        string `json:"name"`
	Corrections int    `json:"corrections"`
	Used        int    `json:"used"`
	Remaining   int    `json:"remaining"`
	PriceCents  int64  `json:"price_cents"`
	// Scope: as partes que o pacote cobre; vazio = produção textual e ENEM.
	Scope     []string  `json:"scope"`
	StartsAt  time.Time `json:"starts_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Expired   bool      `json:"expired"`
	Note      string    `json:"note"`
	CreatedBy string    `json:"created_by"`
}

func toPackJSON(p correctionpack.Pack, now time.Time) packJSON {
	return packJSON{ID: p.ID, OfferID: p.OfferID, Name: p.Name, Corrections: p.Corrections, Used: p.Used, Remaining: p.Remaining(),
		PriceCents: p.PriceCents, Scope: modulesToStrings(p.Scope), StartsAt: p.StartsAt, ExpiresAt: p.ExpiresAt, Expired: p.Expired(now), Note: p.Note, CreatedBy: p.CreatedBy}
}

// packBalanceJSON é o saldo com os pacotes (backoffice e gestão da escola).
func packBalanceJSON(b correctionpack.Balance, now time.Time) map[string]any {
	packs := make([]packJSON, 0, len(b.Packs))
	for _, p := range b.Packs {
		packs = append(packs, toPackJSON(p, now))
	}
	var next any
	if !b.NextExpiry.IsZero() {
		next = b.NextExpiry
	}
	// Saldo por parte (DIDAX-COM-004 R-04): pacote de escopo único conta
	// nas duas partes, então as partes não somam o total.
	byPart := map[string]int{}
	for _, part := range correctionpack.ChargedParts() {
		byPart[string(part)] = correctionpack.Summarize(correctionpack.ForPart(b.Packs, part), now).Remaining
	}
	return map[string]any{"remaining": b.Remaining, "next_expiry": next, "next_expiry_remaining": b.NextExpiryRemaining, "packs": packs, "by_part": byPart}
}

func (s *Server) boSchoolPacks(w http.ResponseWriter, r *http.Request) {
	v, err := s.backoffice.SchoolPacks(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := packBalanceJSON(v.Balance, time.Now().UTC())
	out["used_this_month"] = v.UsedThisMonth
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) boGrantPack(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OfferID string `json:"offer_id"`
		Note    string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.backoffice.GrantPack(r.Context(), r.PathValue("id"), req.OfferID, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPackJSON(p, time.Now().UTC()))
}

type aiReserveJSON struct {
	Students          int   `json:"students"`
	TeachersEstimated int   `json:"teachers_estimated"`
	CorrectionCents   int64 `json:"correction_cents"`
	PlanningCents     int64 `json:"planning_cents"`
	MonthlyCents      int64 `json:"monthly_cents"`
	MonthlyMicroUSD   int64 `json:"monthly_micro_usd"`
	TermMicroUSD      int64 `json:"term_micro_usd"`
	BRLPerUSDCents    int64 `json:"brl_per_usd_cents"`
}

func toAIReserveJSON(r backoffice.AIReserve) aiReserveJSON {
	return aiReserveJSON{Students: r.Students, TeachersEstimated: r.TeachersEstimated, CorrectionCents: r.CorrectionCents,
		PlanningCents: r.PlanningCents, MonthlyCents: r.MonthlyCents, MonthlyMicroUSD: r.MonthlyMicroUSD,
		TermMicroUSD: r.TermMicroUSD, BRLPerUSDCents: r.BRLPerUSDCents}
}

func reserveSummaryJSON(r *backoffice.ReserveSummary) map[string]any {
	if r == nil {
		return nil
	}
	type line struct {
		SchoolID   string `json:"school_id"`
		SchoolName string `json:"school_name"`
		Package    string `json:"package"`
		aiReserveJSON
	}
	schools := make([]line, 0, len(r.Schools))
	for _, l := range r.Schools {
		schools = append(schools, line{SchoolID: l.SchoolID, SchoolName: l.SchoolName, Package: l.Package, aiReserveJSON: toAIReserveJSON(l.AIReserve)})
	}
	return map[string]any{"monthly_micro_usd": r.MonthlyMicroUSD, "monthly_cents": r.MonthlyCents, "unestimated": r.Unestimated, "schools": schools}
}

func (s *Server) boAIReserveParams(w http.ResponseWriter, r *http.Request) {
	p, err := s.backoffice.AIReserveParams(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) boSaveAIReserveParams(w http.ResponseWriter, r *http.Request) {
	var req backoffice.AIReserveParams
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.backoffice.SaveAIReserveParams(r.Context(), req)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// boGrantExtra libera correções extras (quantidade, preço e escopo
// digitados, sem catálogo).
func (s *Server) boGrantExtra(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Corrections             int      `json:"corrections"`
		PricePerCorrectionCents int64    `json:"price_per_correction_cents"`
		Scope                   []string `json:"scope"`
		Note                    string   `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	scope := make([]school.Module, len(req.Scope))
	for i, m := range req.Scope {
		scope[i] = school.Module(m)
	}
	p, err := s.backoffice.GrantExtra(r.Context(), r.PathValue("id"), backoffice.ExtraInput{
		Corrections: req.Corrections, PricePerCorrectionCents: req.PricePerCorrectionCents, Scope: scope, Note: req.Note})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPackJSON(p, time.Now().UTC()))
}
