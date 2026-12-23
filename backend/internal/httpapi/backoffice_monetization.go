package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Cobrança e rentabilidade do DIDAX-COM-005: a contagem mensal de alunos
// faturáveis, a comissão comercial e a margem de contribuição por escola.
// Valores em centavos de real.

func (s *Server) registerBackofficeMonetization(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/billable-counts", s.operatorCan(operator.PermContractsRead, s.boBillableCounts))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/billable-counts", s.operatorCan(operator.PermContractsRead, s.boBillableCounts))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/billable-counts/{period}", s.operatorCan(operator.PermContractsWrite, s.boDecideBillableCount))
	mux.HandleFunc("GET /v1/backoffice/finance/commissions", s.operatorCan(operator.PermFinanceRead, s.boCommissions))
	mux.HandleFunc("GET /v1/backoffice/finance/profitability", s.operatorCan(operator.PermFinanceRead, s.boProfitability))
}

type billableCountJSON struct {
	ID               string     `json:"id"`
	SchoolID         string     `json:"school_id"`
	Period           string     `json:"period"`
	Students         int        `json:"students"`
	ContractID       string     `json:"contract_id"`
	ContractVersion  int        `json:"contract_version"`
	ContractStudents int        `json:"contract_students"`
	TakenAt          time.Time  `json:"taken_at"`
	Pending          bool       `json:"pending"`
	Decision         string     `json:"decision"`
	DecidedBy        string     `json:"decided_by"`
	DecidedAt        *time.Time `json:"decided_at"`
	DecideNote       string     `json:"decide_note"`
	AppliedFrom      string     `json:"applied_from"`
}

func toBillableJSON(b backoffice.BillableCount) billableCountJSON {
	return billableCountJSON{
		ID: b.ID, SchoolID: b.SchoolID, Period: b.Period, Students: b.Students, ContractID: b.ContractID,
		ContractVersion: b.ContractVersion, ContractStudents: b.ContractStudents, TakenAt: b.TakenAt.UTC(),
		Pending: b.Pending(), Decision: b.Decision, DecidedBy: b.DecidedBy, DecidedAt: timePtr(b.DecidedAt),
		DecideNote: b.DecideNote, AppliedFrom: b.AppliedFrom,
	}
}

// boBillableCounts lista as contagens: da escola, ou de todas (só as
// pendentes com ?pending=1).
func (s *Server) boBillableCounts(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.BillableCounts(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	onlyPending := r.URL.Query().Get("pending") == "1"
	out := make([]billableCountJSON, 0, len(list))
	for _, b := range list {
		if onlyPending && !b.Pending() {
			continue
		}
		out = append(out, toBillableJSON(b))
	}
	writeJSON(w, http.StatusOK, map[string]any{"counts": out})
}

// boDecideBillableCount aplica a contagem ao contrato (apply true) ou mantém
// os alunos do contrato. version é a versão do contrato lida.
func (s *Server) boDecideBillableCount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Apply   bool   `json:"apply"`
		Note    string `json:"note"`
		Version int    `json:"version"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.DecideBillableCount(r.Context(), r.PathValue("id"), r.PathValue("period"), req.Apply, req.Note, req.Version)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toContractView(v))
}

func (s *Server) boCommissions(w http.ResponseWriter, r *http.Request) {
	rep, err := s.backoffice.Commissions(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	lines := make([]map[string]any, 0, len(rep.Lines))
	for _, l := range rep.Lines {
		lines = append(lines, map[string]any{
			"school_id": l.SchoolID, "school_name": l.SchoolName, "contract_id": l.ContractID, "sales_rep": l.SalesRep,
			"pct": l.Pct, "months": l.Months, "received_cents": l.ReceivedCents, "tax_cents": l.TaxCents,
			"base_cents": l.BaseCents, "commission_cents": l.CommissionCents,
		})
	}
	byRep := make([]map[string]any, 0, len(rep.ByRep))
	for name, cents := range rep.ByRep {
		byRep = append(byRep, map[string]any{"sales_rep": name, "commission_cents": cents})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"period": rep.Period, "tax_pct": rep.TaxPct, "lines": lines, "by_rep": byRep, "total_cents": rep.TotalCents,
	})
}

func profitJSON(p backoffice.SchoolProfit) map[string]any {
	return map[string]any{
		"school_id": p.SchoolID, "school_name": p.SchoolName, "plan_name": p.PlanName,
		"mrr_cents": p.MRRCents, "billed_cents": p.BilledCents, "received_cents": p.ReceivedCents,
		"literacy_revenue_cents": p.LiteracyRevenueCents, "revenue_cents": p.Revenue(),
		"tax_cents": p.TaxCents, "payment_fee_cents": p.PaymentFeeCents, "default_cents": p.DefaultCents,
		"ai_cost_cents": p.AICostCents, "literacy_ai_cost_cents": p.LiteracyAICostCents,
		"support_cents": p.SupportCents, "commission_cents": p.CommissionCents, "setup_cost_cents": p.SetupCostCents,
		"contribution_cents": p.ContributionCents, "contribution_pct": p.ContributionPct,
		"fixed_allocated_cents": p.FixedAllocatedCents, "operating_cents": p.OperatingCents, "ai_share_pct": p.AISharePct,
	}
}

func (s *Server) boProfitability(w http.ResponseWriter, r *http.Request) {
	rep, err := s.backoffice.Profitability(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	schools := make([]map[string]any, 0, len(rep.Schools))
	for _, p := range rep.Schools {
		schools = append(schools, profitJSON(p))
	}
	pp := rep.Params
	writeJSON(w, http.StatusOK, map[string]any{
		"period": rep.Period, "schools": schools, "total": profitJSON(rep.Total),
		"result_after_pro_labore_cents": rep.ResultAfterProLaboreCents, "unallocated_fixed_cents": rep.UnallocatedFixedCents,
		"params": map[string]any{
			"tax_pct": pp.TaxPct, "payment_fee_pct": pp.PaymentFeePct, "default_pct": pp.DefaultPct,
			"support_cents": pp.SupportCents, "setup_cost_cents": pp.SetupCostCents,
			"fixed_costs_cents": pp.FixedCostsCents, "pro_labore_cents": pp.ProLaboreCents,
		},
	})
}
