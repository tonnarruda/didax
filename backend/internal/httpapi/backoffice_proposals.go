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

// boPriceTableJSON são as condições comerciais (implantação, desconto à
// vista e piloto). Preço por aluno e mínimo ficam nos planos comerciais.
type boPriceTableJSON struct {
	SetupFeeCents        int64      `json:"setup_fee_cents"`
	UpfrontDiscountPct   int        `json:"upfront_discount_pct"`
	StrategicDiscountPct int        `json:"strategic_discount_pct"`
	PilotMonths          int        `json:"pilot_months"`
	PilotDiscountPct     int        `json:"pilot_discount_pct"`
	CommissionPct        int        `json:"commission_pct"`
	CommissionMonths     int        `json:"commission_months"`
	Version              int        `json:"version"`
	UpdatedAt            *time.Time `json:"updated_at"`
}

func toBOPriceTable(t proposal.PriceTable) boPriceTableJSON {
	out := boPriceTableJSON{SetupFeeCents: t.SetupFeeCents, UpfrontDiscountPct: t.UpfrontDiscountPct, StrategicDiscountPct: t.StrategicDiscountPct,
		PilotMonths: t.PilotMonths, PilotDiscountPct: t.PilotDiscountPct, CommissionPct: t.CommissionPct, CommissionMonths: t.CommissionMonths,
		Version: t.Version}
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
	var req struct {
		SetupFeeCents      int64 `json:"setup_fee_cents"`
		UpfrontDiscountPct int   `json:"upfront_discount_pct"`
		PilotMonths        int   `json:"pilot_months"`
		PilotDiscountPct   int   `json:"pilot_discount_pct"`
		Version            int   `json:"version"`
		// Campos do DIDAX-COM-005: ausentes no pedido, ficam como estão
		// (um cliente antigo não zera a comissão sem querer).
		StrategicDiscountPct *int `json:"strategic_discount_pct"`
		CommissionPct        *int `json:"commission_pct"`
		CommissionMonths     *int `json:"commission_months"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	cur, err := s.backoffice.PriceTable(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	or := func(p *int, def int) int {
		if p == nil {
			return def
		}
		return *p
	}
	t, err := s.backoffice.SavePriceTable(r.Context(), proposal.PriceTable{
		SetupFeeCents: req.SetupFeeCents, UpfrontDiscountPct: req.UpfrontDiscountPct,
		StrategicDiscountPct: or(req.StrategicDiscountPct, max(cur.StrategicDiscountPct, req.UpfrontDiscountPct)),
		PilotMonths:          req.PilotMonths, PilotDiscountPct: req.PilotDiscountPct,
		CommissionPct: or(req.CommissionPct, cur.CommissionPct), CommissionMonths: or(req.CommissionMonths, cur.CommissionMonths),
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
	Mode        string `json:"mode"`
	Package     string `json:"package"`
	Students    int    `json:"students"`
	Upfront     bool   `json:"upfront"`
	Pilot       bool   `json:"pilot"`
	FixedCents  int64  `json:"fixed_cents"`
	FixedPeriod string `json:"fixed_period"`
	Months      int    `json:"months"`
	ValidUntil  string `json:"valid_until"`
	Notes       string `json:"notes"`
	// PlanID escolhe o plano comercial (DIDAX-COM-004); vazio no rascunho
	// antigo, que acha o plano pelo nível.
	PlanID string `json:"plan_id"`
	// PlanIDs: os planos da proposta (até um principal e adicionais).
	PlanIDs []string `json:"plan_ids"`
	// NoSetupFee: a proposta não cobra implantação.
	NoSetupFee bool `json:"no_setup_fee"`
	// DIDAX-COM-005: desconto estratégico à vista (com justificativa) e
	// responsável comercial. discount_approved_by e a comissão só na resposta.
	StrategicDiscount     bool   `json:"strategic_discount"`
	DiscountJustification string `json:"discount_justification"`
	DiscountApprovedBy    string `json:"discount_approved_by"`
	SalesRep              string `json:"sales_rep"`
	CommissionPct         int    `json:"commission_pct"`
	CommissionMonths      int    `json:"commission_months"`
	// Só na resposta: nome, recursos, preço do plano e condições copiados.
	PlanName           string          `json:"plan_name"`
	Plans              []boPlanRefJSON `json:"plans"`
	AddonFixedCents    int64           `json:"addon_fixed_cents"`
	Modules            []string        `json:"modules"`
	LevelLabel         string          `json:"level_label"`
	PlanVersion        int             `json:"plan_version"`
	StudentPriceCents  int64           `json:"student_price_cents"`
	MinimumCents       int64           `json:"minimum_cents"`
	SetupFeeCents      int64           `json:"setup_fee_cents"`
	UpfrontDiscountPct int             `json:"upfront_discount_pct"`
	PilotMonths        int             `json:"pilot_months"`
	PilotDiscountPct   int             `json:"pilot_discount_pct"`
}

type boPlanRefJSON struct {
	ID        string `json:"id"`
	Version   int    `json:"version"`
	Name      string `json:"name"`
	Principal bool   `json:"principal"`
}

func toPlanRefsJSON(in []proposal.PlanRef) []boPlanRefJSON {
	out := make([]boPlanRefJSON, 0, len(in))
	for _, p := range in {
		out = append(out, boPlanRefJSON(p))
	}
	return out
}

// planRefsOf monta a lista de planos do pedido: plan_ids ou, no pedido
// antigo, o plan_id sozinho.
func planRefsOf(ids []string, legacy string) []proposal.PlanRef {
	if len(ids) == 0 && legacy != "" {
		ids = []string{legacy}
	}
	out := make([]proposal.PlanRef, 0, len(ids))
	for _, id := range ids {
		out = append(out, proposal.PlanRef{ID: id})
	}
	return out
}

type boProposalTotalsJSON struct {
	GrossCents           int64 `json:"gross_cents"`
	MinimumApplied       bool  `json:"minimum_applied"`
	MonthlyCents         int64 `json:"monthly_cents"`
	AnnualCents          int64 `json:"annual_cents"`
	UpfrontDiscountCents int64 `json:"upfront_discount_cents"`
	PilotMonths          int   `json:"pilot_months"`
	PilotDiscountCents   int64 `json:"pilot_discount_cents"`
	SetupFeeCents        int64 `json:"setup_fee_cents"`
	TotalCents           int64 `json:"total_cents"`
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
			Mode: t.Mode, Package: t.Package, Students: t.Students, Upfront: t.Upfront, Pilot: t.Pilot,
			FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, Months: t.Months, ValidUntil: t.ValidUntil, Notes: t.Notes,
			PlanID: t.PlanID, PlanIDs: nonNil(t.PlanIDs()), NoSetupFee: t.NoSetupFee, PlanName: t.PlanName, Plans: toPlanRefsJSON(t.Plans),
			AddonFixedCents: t.AddonFixedCents, Modules: modulesToStrings(t.ModulesOf()), LevelLabel: t.LevelLabel(),
			PlanVersion: t.PlanVersion, StudentPriceCents: t.StudentPriceCents, MinimumCents: t.MinimumCents,
			SetupFeeCents: t.SetupFeeCents, UpfrontDiscountPct: t.UpfrontDiscountPct, PilotMonths: t.PilotMonths, PilotDiscountPct: t.PilotDiscountPct,
			StrategicDiscount: t.StrategicDiscount, DiscountJustification: t.DiscountJustification, DiscountApprovedBy: t.DiscountApprovedBy,
			SalesRep: t.SalesRep, CommissionPct: t.CommissionPct, CommissionMonths: t.CommissionMonths,
		},
		Totals: boProposalTotalsJSON{
			GrossCents: x.GrossCents, MinimumApplied: x.MinimumApplied, MonthlyCents: x.MonthlyCents, AnnualCents: x.AnnualCents,
			UpfrontDiscountCents: x.UpfrontDiscountCents, PilotMonths: x.PilotMonths, PilotDiscountCents: x.PilotDiscountCents,
			SetupFeeCents: x.SetupFeeCents, TotalCents: x.TotalCents,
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
			Mode: t.Mode, Package: t.Package, PlanID: t.PlanID, Plans: planRefsOf(t.PlanIDs, t.PlanID), NoSetupFee: t.NoSetupFee,
			Students: t.Students, Upfront: t.Upfront, Pilot: t.Pilot,
			FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, Months: t.Months, ValidUntil: t.ValidUntil, Notes: t.Notes,
			StrategicDiscount: t.StrategicDiscount, DiscountJustification: t.DiscountJustification, SalesRep: t.SalesRep,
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
