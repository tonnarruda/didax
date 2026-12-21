package httpapi

import (
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// Propostas comerciais do backoffice: tabela de preços e propostas.
// Valores em centavos.

func (s *Server) registerBackofficeProposals(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/proposals/prices", s.operatorCan(operator.PermContractsRead, s.boPriceTable))
	mux.HandleFunc("PUT /v1/backoffice/proposals/prices", s.operatorCan(operator.PermContractsWrite, s.boSavePriceTable))
	mux.HandleFunc("GET /v1/backoffice/proposals", s.operatorCan(operator.PermContractsRead, s.boProposals))
	mux.HandleFunc("POST /v1/backoffice/proposals", s.operatorCan(operator.PermContractsWrite, s.boCreateProposal))
	mux.HandleFunc("GET /v1/backoffice/proposals/{id}", s.operatorCan(operator.PermContractsRead, s.boProposal))
	mux.HandleFunc("PUT /v1/backoffice/proposals/{id}", s.operatorCan(operator.PermContractsWrite, s.boUpdateProposal))
	mux.HandleFunc("DELETE /v1/backoffice/proposals/{id}", s.operatorCan(operator.PermContractsWrite, s.boDeleteProposal))
	mux.HandleFunc("POST /v1/backoffice/proposals/{id}/status", s.operatorCan(operator.PermContractsWrite, s.boProposalStatus))
	mux.HandleFunc("POST /v1/backoffice/proposals/{id}/duplicate", s.operatorCan(operator.PermContractsWrite, s.boDuplicateProposal))
	mux.HandleFunc("GET /v1/backoffice/proposals/{id}/pdf", s.operatorCan(operator.PermContractsRead, s.boProposalPDF))
}

type boPriceTableJSON struct {
	Levels            map[string]int64 `json:"levels"`
	Letramento        int64            `json:"letramento"`
	CreditsPerTeacher int              `json:"credits_per_teacher"`
	BRLPerUSDCents    int64            `json:"brl_per_usd_cents"`
	Version           int              `json:"version"`
	UpdatedAt         *time.Time       `json:"updated_at"`
}

func toBOPriceTable(t proposal.PriceTable) boPriceTableJSON {
	out := boPriceTableJSON{Levels: t.Levels, Letramento: t.Letramento, CreditsPerTeacher: t.CreditsPerTeacher,
		BRLPerUSDCents: t.BRLPerUSDCents, Version: t.Version}
	if out.Levels == nil {
		out.Levels = map[string]int64{}
	}
	if !t.UpdatedAt.IsZero() {
		out.UpdatedAt = &t.UpdatedAt
	}
	return out
}

func (s *Server) boPriceTable(w http.ResponseWriter, r *http.Request) {
	t, err := s.backoffice.PriceTable(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOPriceTable(t))
}

func (s *Server) boSavePriceTable(w http.ResponseWriter, r *http.Request) {
	var req boPriceTableJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.backoffice.SavePriceTable(r.Context(), proposal.PriceTable{
		Levels: req.Levels, Letramento: req.Letramento, CreditsPerTeacher: req.CreditsPerTeacher, BRLPerUSDCents: req.BRLPerUSDCents,
	}, req.Version)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOPriceTable(t))
}

type boProposalCustomerJSON struct {
	SchoolID     string `json:"school_id"`
	Name         string `json:"name"`
	LegalName    string `json:"legal_name"`
	CNPJ         string `json:"cnpj"`
	City         string `json:"city"`
	UF           string `json:"uf"`
	ContactName  string `json:"contact_name"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
}

type boProposalTermsJSON struct {
	Mode               string `json:"mode"`
	Package            string `json:"package"`
	Fluency            bool   `json:"fluency"`
	LetramentoTeachers int    `json:"letramento_teachers"`
	Teachers           int    `json:"teachers"`
	DiscountPct        int    `json:"discount_pct"`
	FixedCents         int64  `json:"fixed_cents"`
	FixedPeriod        string `json:"fixed_period"`
	CreditsPerTeacher  int    `json:"credits_per_teacher"`
	Months             int    `json:"months"`
	ValidUntil         string `json:"valid_until"`
	Notes              string `json:"notes"`
	// Só na resposta: preços copiados da tabela.
	LevelPriceCents      int64 `json:"level_price_cents"`
	LetramentoPriceCents int64 `json:"letramento_price_cents"`
	BRLPerUSDCents       int64 `json:"brl_per_usd_cents"`
}

type boProposalTotalsJSON struct {
	UnitCents       int64 `json:"unit_cents"`
	LetramentoCents int64 `json:"letramento_cents"`
	GrossCents      int64 `json:"gross_cents"`
	DiscountCents   int64 `json:"discount_cents"`
	MonthlyCents    int64 `json:"monthly_cents"`
	TotalCents      int64 `json:"total_cents"`
	AnnualCents     int64 `json:"annual_cents"`
	MonthlyCredits  int   `json:"monthly_credits"`
	AICostCents     int64 `json:"ai_cost_cents"`
	AISharePct      int   `json:"ai_share_pct"`
}

type boProposalJSON struct {
	ID        string     `json:"id"`
	Number    int        `json:"number"`
	Status    string     `json:"status"`
	Expired   bool       `json:"expired"`
	Version   int        `json:"version"`
	CreatedBy string     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	SentAt    *time.Time `json:"sent_at"`
	DecidedAt *time.Time `json:"decided_at"`
	// ContractID: contrato criado ao aplicar a proposta (SPEC-024 CT-02).
	ContractID string                 `json:"contract_id"`
	Direct     bool                   `json:"direct"`
	Customer   boProposalCustomerJSON `json:"customer"`
	Terms      boProposalTermsJSON    `json:"terms"`
	Totals     boProposalTotalsJSON   `json:"totals"`
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func toBOProposal(v backoffice.ProposalView) boProposalJSON {
	c, t, x := v.Customer, v.Terms, v.Totals
	return boProposalJSON{
		ID: v.ID, Number: v.Number, Status: v.Status, Expired: v.Expired, Version: v.Version, CreatedBy: v.CreatedBy,
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, SentAt: timePtr(v.SentAt), DecidedAt: timePtr(v.DecidedAt), ContractID: v.ContractID, Direct: v.Direct,
		Customer: boProposalCustomerJSON(c),
		Terms: boProposalTermsJSON{
			Mode: t.Mode, Package: t.Package, Fluency: t.Fluency, LetramentoTeachers: t.LetramentoTeachers, Teachers: t.Teachers, DiscountPct: t.DiscountPct,
			FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, CreditsPerTeacher: t.CreditsPerTeacher, Months: t.Months,
			ValidUntil: t.ValidUntil, Notes: t.Notes, LevelPriceCents: t.LevelPriceCents,
			LetramentoPriceCents: t.LetramentoPriceCents, BRLPerUSDCents: t.BRLPerUSDCents,
		},
		Totals: boProposalTotalsJSON{
			UnitCents: x.UnitCents, LetramentoCents: x.LetramentoCents, GrossCents: x.GrossCents, DiscountCents: x.DiscountCents, MonthlyCents: x.MonthlyCents,
			TotalCents: x.TotalCents, AnnualCents: x.AnnualCents, MonthlyCredits: x.MonthlyCredits, AICostCents: x.AICostCents, AISharePct: x.AISharePct,
		},
	}
}

type boProposalRequest struct {
	Version  int                    `json:"version"`
	Customer boProposalCustomerJSON `json:"customer"`
	Terms    boProposalTermsJSON    `json:"terms"`
}

func (req boProposalRequest) input() backoffice.ProposalInput {
	t := req.Terms
	return backoffice.ProposalInput{
		Customer: proposal.Customer(req.Customer),
		Terms: proposal.Terms{
			Mode: t.Mode, Package: t.Package, Fluency: t.Fluency, LetramentoTeachers: t.LetramentoTeachers, Teachers: t.Teachers, DiscountPct: t.DiscountPct,
			FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, CreditsPerTeacher: t.CreditsPerTeacher, Months: t.Months,
			ValidUntil: t.ValidUntil, Notes: t.Notes,
		},
	}
}

func (s *Server) boProposals(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.Proposals(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]boProposalJSON, 0, len(list))
	for _, v := range list {
		out = append(out, toBOProposal(v))
	}
	writeJSON(w, http.StatusOK, map[string]any{"proposals": out})
}

func (s *Server) boProposal(w http.ResponseWriter, r *http.Request) {
	v, err := s.backoffice.Proposal(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOProposal(*v))
}

func (s *Server) boCreateProposal(w http.ResponseWriter, r *http.Request) {
	var req boProposalRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.CreateProposal(r.Context(), req.input())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBOProposal(*v))
}

func (s *Server) boUpdateProposal(w http.ResponseWriter, r *http.Request) {
	var req boProposalRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.UpdateProposal(r.Context(), r.PathValue("id"), req.Version, req.input())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOProposal(*v))
}

type boProposalStatusRequest struct {
	Version int    `json:"version"`
	Status  string `json:"status"`
}

func (s *Server) boProposalStatus(w http.ResponseWriter, r *http.Request) {
	var req boProposalStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.Status == "" {
		s.writeError(w, r, lessonplan.Invalid("informe a situação", lessonplan.FieldError{Field: "status", Reason: "required"}))
		return
	}
	v, err := s.backoffice.SetProposalStatus(r.Context(), r.PathValue("id"), req.Version, req.Status)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOProposal(*v))
}

func (s *Server) boDuplicateProposal(w http.ResponseWriter, r *http.Request) {
	v, err := s.backoffice.DuplicateProposal(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBOProposal(*v))
}

func (s *Server) boDeleteProposal(w http.ResponseWriter, r *http.Request) {
	if err := s.backoffice.DeleteProposal(r.Context(), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) boProposalPDF(w http.ResponseWriter, r *http.Request) {
	f, err := s.backoffice.ProposalPDF(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+f.Filename+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(f.Body)
}
