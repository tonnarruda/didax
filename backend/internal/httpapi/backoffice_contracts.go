package httpapi

import (
	"encoding/csv"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Contrato da escola, mensalidades (SPEC-026) e extrato em CSV (SPEC-024).
// Valores em centavos.

func (s *Server) registerBackofficeContracts(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/contract", s.operatorCan(operator.PermContractsRead, s.boSchoolContract))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/contract", s.operatorCan(operator.PermContractsWrite, s.boUpdateContract))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/contract", s.operatorCan(operator.PermContractsWrite, s.boRegisterContract))
	mux.HandleFunc("POST /v1/backoffice/proposals/{id}/apply", s.operatorCan(operator.PermContractsWrite, s.boApplyProposal))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/contract/end", s.operatorCan(operator.PermContractsWrite, s.boEndContract))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/contract/renew", s.operatorCan(operator.PermContractsWrite, s.boRenewContract))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/payments/preview", s.operatorCan(operator.PermFinanceWrite, s.boPaymentPreview))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/payments", s.operatorCan(operator.PermFinanceWrite, s.boPayment))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/payments/{entryId}/reverse", s.operatorCan(operator.PermFinanceWrite, s.boReversePayment))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/charges/{chargeId}/adjustments", s.operatorCan(operator.PermFinanceWrite, s.boAdjustment))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/adjustments/{entryId}/reverse", s.operatorCan(operator.PermFinanceWrite, s.boReverseAdjustment))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/credits/statement.csv", s.operatorCan(operator.PermFinanceRead, s.boSchoolStatementCSV))
	mux.HandleFunc("GET /v1/backoffice/billing", s.operatorCan(operator.PermFinanceRead, s.boBilling))
}

// boBilling lista as mensalidades de todas as escolas e os totais (TL-06).
func (s *Server) boBilling(w http.ResponseWriter, r *http.Request) {
	list, totals, err := s.backoffice.Billing(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type item struct {
		chargeJSON
		SchoolID      string `json:"school_id"`
		SchoolName    string `json:"school_name"`
		LedgerVersion int    `json:"ledger_version"`
	}
	items := make([]item, 0, len(list))
	for _, ch := range list {
		items = append(items, item{chargeJSON: toChargeJSON(ch.ChargeView), SchoolID: ch.SchoolID, SchoolName: ch.SchoolName,
			LedgerVersion: ch.LedgerVersion})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "totals": billingTotalsJSON(totals)})
}

type contractJSON struct {
	ID                 string    `json:"id"`
	SchoolID           string    `json:"school_id"`
	ProposalID         string    `json:"proposal_id"`
	Version            int       `json:"version"`
	Status             string    `json:"status"`
	Mode               string    `json:"mode"`
	Package            string    `json:"package"`
	Fluency            bool      `json:"fluency"`
	LetramentoTeachers int       `json:"letramento_teachers"`
	Teachers           int       `json:"teachers"`
	CreditsPerTeacher  int       `json:"credits_per_teacher"`
	Franchise          int       `json:"franchise"`
	MonthlyCents       int64     `json:"monthly_cents"`
	AnnualCents        int64     `json:"annual_cents"`
	BRLPerUSDCents     int64     `json:"brl_per_usd_cents"`
	StartsOn           string    `json:"starts_on"`
	EndsOn             string    `json:"ends_on"`
	BillingDay         int       `json:"billing_day"`
	Notes              string    `json:"notes"`
	EndedOn            string    `json:"ended_on"`
	EndReason          string    `json:"end_reason"`
	RenewedFrom        string    `json:"renewed_from"`
	CreatedBy          string    `json:"created_by"`
	CreatedAt          time.Time `json:"created_at"`
	// Custo de IA de referência da franquia (teto na Anthropic), em µUS$.
	Months                    int   `json:"months"`
	AIReferenceMonthlyMicro   int64 `json:"ai_reference_monthly_micro_usd"`
	AIReferenceTotalMicro     int64 `json:"ai_reference_total_micro_usd"`
	AIReferencePerCreditMicro int64 `json:"ai_reference_per_credit_micro_usd"`
}

func toContractJSON(c contract.Contract) contractJSON {
	monthly, total := c.AIReferenceMicroUSD()
	return contractJSON{
		Months: c.Months(), AIReferenceMonthlyMicro: monthly, AIReferenceTotalMicro: total,
		AIReferencePerCreditMicro: credits.MicroUSDPerCredit,
		ID:                        c.ID, SchoolID: c.SchoolID, ProposalID: c.ProposalID, Version: c.Version, Status: c.Status, Mode: c.Mode,
		Package: c.Package, Fluency: c.Fluency, LetramentoTeachers: c.LetramentoTeachers, Teachers: c.Teachers,
		CreditsPerTeacher: c.CreditsPerTeacher, Franchise: c.Franchise(), MonthlyCents: c.MonthlyCents,
		AnnualCents: c.AnnualCents, BRLPerUSDCents: c.BRLPerUSDCents, StartsOn: c.StartsOn, EndsOn: c.EndsOn,
		BillingDay: c.BillingDay, Notes: c.Notes, EndedOn: c.EndedOn, EndReason: c.EndReason, RenewedFrom: c.RenewedFrom,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt.UTC(),
	}
}

type chargeJSON struct {
	ID              string `json:"id"`
	ContractID      string `json:"contract_id"`
	ContractVersion int    `json:"contract_version"`
	Period          string `json:"period"`
	AmountCents     int64  `json:"amount_cents"`
	AdjustedCents   int64  `json:"adjusted_cents"`
	PaidCents       int64  `json:"paid_cents"`
	BalanceCents    int64  `json:"balance_cents"`
	DueOn           string `json:"due_on"`
	Status          string `json:"status"`
	Partial         bool   `json:"partial"`
	Moved           bool   `json:"moved"`
	PreviousPrice   bool   `json:"previous_price"`
	CancelledOn     string `json:"cancelled_on"`
	CancelReason    string `json:"cancel_reason"`
}

func toChargeJSON(ch backoffice.ChargeView) chargeJSON {
	return chargeJSON{ID: ch.ID, ContractID: ch.ContractID, ContractVersion: ch.ContractVersion, Period: ch.Period,
		AmountCents: ch.AmountCents, AdjustedCents: ch.AdjustedCents, PaidCents: ch.PaidCents, BalanceCents: ch.BalanceCents,
		DueOn: ch.DueOn, Status: ch.Status, Partial: ch.Partial, Moved: ch.Moved, PreviousPrice: ch.PreviousPrice,
		CancelledOn: ch.CancelledOn, CancelReason: ch.CancelReason}
}

type allocationJSON struct {
	ChargeID string `json:"charge_id"`
	Cents    int64  `json:"cents"`
}

// entryJSON é um pagamento ou ajuste do livro (TL-04).
type entryJSON struct {
	ID          string           `json:"id"`
	Kind        string           `json:"kind"`
	PaidOn      string           `json:"paid_on"`
	AmountCents int64            `json:"amount_cents"`
	Note        string           `json:"note"`
	ChargeID    string           `json:"charge_id"`
	Allocations []allocationJSON `json:"allocations"`
	Reversed    bool             `json:"reversed"`
	CreatedBy   string           `json:"created_by"`
	CreatedAt   time.Time        `json:"created_at"`
}

type summaryJSON struct {
	ContractedCents int64 `json:"contracted_cents"`
	ReceivedCents   int64 `json:"received_cents"`
	ToReceiveCents  int64 `json:"to_receive_cents"`
	OverdueCents    int64 `json:"overdue_cents"`
}

type divergenceJSON struct {
	Field    string `json:"field"`
	Contract string `json:"contract"`
	School   string `json:"school"`
}

type contractViewJSON struct {
	SchoolID           string           `json:"school_id"`
	Current            *contractJSON    `json:"current"`
	Versions           []contractJSON   `json:"versions"`
	Charges            []chargeJSON     `json:"charges"`
	Entries            []entryJSON      `json:"entries"`
	Summary            summaryJSON      `json:"summary"`
	LedgerVersion      int              `json:"ledger_version"`
	CanRenew           bool             `json:"can_renew"`
	Finance            string           `json:"finance"`
	Expired            bool             `json:"expired"`
	Expiring           bool             `json:"expiring"`
	Divergences        []divergenceJSON `json:"divergences"`
	CreditsMonthly     int              `json:"credits_monthly"`
	CreditsMonthlyNext int              `json:"credits_monthly_next"`
	CreditsNextPeriod  string           `json:"credits_next_period"`
	Today              string           `json:"today"`
}

func toContractView(v *backoffice.ContractView) contractViewJSON {
	out := contractViewJSON{SchoolID: v.SchoolID, Versions: []contractJSON{}, Charges: []chargeJSON{}, Divergences: []divergenceJSON{},
		Entries: []entryJSON{}, Summary: summaryJSON(v.Summary), LedgerVersion: v.LedgerVersion, CanRenew: v.CanRenew,
		Finance: v.Finance, Expired: v.Expired, Expiring: v.Expiring, CreditsMonthly: v.CreditsMonthly,
		CreditsMonthlyNext: v.CreditsMonthlyNext, CreditsNextPeriod: v.CreditsNextPeriod, Today: v.Today}
	if v.Current != nil {
		c := toContractJSON(*v.Current)
		out.Current = &c
	}
	for _, c := range v.Versions {
		out.Versions = append(out.Versions, toContractJSON(c))
	}
	for _, ch := range v.Charges {
		out.Charges = append(out.Charges, toChargeJSON(ch))
	}
	for _, e := range v.Entries {
		j := entryJSON{ID: e.ID, Kind: e.Kind, PaidOn: e.On, AmountCents: e.AmountCents, Note: e.Note, ChargeID: e.ChargeID,
			Allocations: []allocationJSON{}, Reversed: e.Reversed, CreatedBy: e.CreatedBy, CreatedAt: e.CreatedAt.UTC()}
		for _, a := range e.Allocations {
			j.Allocations = append(j.Allocations, allocationJSON(a))
		}
		out.Entries = append(out.Entries, j)
	}
	for _, d := range v.Divergences {
		out.Divergences = append(out.Divergences, divergenceJSON(d))
	}
	return out
}

func (s *Server) boSchoolContract(w http.ResponseWriter, r *http.Request) {
	v, err := s.backoffice.SchoolContract(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toContractView(v))
}

// boApplyProposal aplica a proposta aceita a uma escola (CT-02).
func (s *Server) boApplyProposal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version    int    `json:"version"`
		SchoolID   string `json:"school_id"`
		StartsOn   string `json:"starts_on"`
		BillingDay int    `json:"billing_day"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.ApplyProposal(r.Context(), r.PathValue("id"), req.Version, req.SchoolID, req.StartsOn, req.BillingDay)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.schoolGate.Invalidate(req.SchoolID) // o contrato pode trocar os módulos
	writeJSON(w, http.StatusCreated, toContractView(v))
}

// boRegisterContract é o atalho "Cadastrar contrato" da escola: cliente que
// fechou fora do sistema. Gera a proposta aceita por trás e a aplica.
func (s *Server) boRegisterContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Terms      boProposalTermsJSON `json:"terms"`
		StartsOn   string              `json:"starts_on"`
		BillingDay int                 `json:"billing_day"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	terms := boProposalRequest{Terms: req.Terms}.input().Terms
	id := r.PathValue("id")
	v, err := s.backoffice.RegisterContract(r.Context(), id, terms, req.StartsOn, req.BillingDay)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.schoolGate.Invalidate(id) // o contrato pode trocar os módulos
	writeJSON(w, http.StatusCreated, toContractView(v))
}

// boUpdateContract grava uma versão nova do contrato (CT-05). effective_from
// (AAAA-MM) é o mês a partir do qual o valor novo vale nas mensalidades
// (SPEC-026 ED-01); com ?preview=1 devolve o efeito sem gravar (ED-03).
func (s *Server) boUpdateContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version           int     `json:"version"`
		Teachers          *int    `json:"teachers"`
		CreditsPerTeacher *int    `json:"credits_per_teacher"`
		MonthlyCents      *int64  `json:"monthly_cents"`
		EndsOn            *string `json:"ends_on"`
		BillingDay        *int    `json:"billing_day"`
		Notes             *string `json:"notes"`
		EffectiveFrom     string  `json:"effective_from"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	id := r.PathValue("id")
	preview := r.URL.Query().Get("preview") == "1"
	v, plan, err := s.backoffice.UpdateContract(r.Context(), id, req.Version, contract.Edit{
		Teachers: req.Teachers, CreditsPerTeacher: req.CreditsPerTeacher, MonthlyCents: req.MonthlyCents,
		EndsOn: req.EndsOn, BillingDay: req.BillingDay, Notes: req.Notes,
	}, strings.TrimSpace(req.EffectiveFrom), preview)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if preview {
		periods := func(list []contract.Charge) []string {
			out := []string{}
			for _, ch := range list {
				out = append(out, ch.Period)
			}
			return out
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"update": periods(plan.Update), "kept": periods(plan.Kept), "added": periods(plan.Added),
			"cancel": periods(plan.Cancel), "blocked": periods(plan.Blocked),
		})
		return
	}
	s.schoolGate.Invalidate(id)
	writeJSON(w, http.StatusOK, toContractView(v))
}

// boEndContract encerra o contrato antes do fim (SPEC-026 EN).
func (s *Server) boEndContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version int    `json:"version"`
		EndedOn string `json:"ended_on"`
		Reason  string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.EndContract(r.Context(), r.PathValue("id"), req.Version, contract.EndInput{EndedOn: req.EndedOn, Reason: req.Reason})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toContractView(v))
}

// boRenewContract cria o contrato que sucede o vigente (SPEC-026 RV).
func (s *Server) boRenewContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version           int     `json:"version"`
		Teachers          *int    `json:"teachers"`
		CreditsPerTeacher *int    `json:"credits_per_teacher"`
		MonthlyCents      *int64  `json:"monthly_cents"`
		BillingDay        *int    `json:"billing_day"`
		Notes             *string `json:"notes"`
		Months            int     `json:"months"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	id := r.PathValue("id")
	v, err := s.backoffice.RenewContract(r.Context(), id, req.Version, contract.RenewInput{Months: req.Months, Edit: contract.Edit{
		Teachers: req.Teachers, CreditsPerTeacher: req.CreditsPerTeacher, MonthlyCents: req.MonthlyCents,
		BillingDay: req.BillingDay, Notes: req.Notes,
	}})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.schoolGate.Invalidate(id)
	writeJSON(w, http.StatusCreated, toContractView(v))
}

type paymentRequestJSON struct {
	LedgerVersion int      `json:"ledger_version"`
	PaidOn        string   `json:"paid_on"`
	AmountCents   int64    `json:"amount_cents"`
	Note          string   `json:"note"`
	ChargeIDs     []string `json:"charge_ids"`
}

func (p paymentRequestJSON) input() contract.PaymentInput {
	return contract.PaymentInput{PaidOn: p.PaidOn, AmountCents: p.AmountCents, Note: p.Note, ChargeIDs: p.ChargeIDs}
}

// boPaymentPreview mostra a distribuição do pagamento sem gravar (PG-05).
func (s *Server) boPaymentPreview(w http.ResponseWriter, r *http.Request) {
	var req paymentRequestJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	list, err := s.backoffice.PreviewPayment(r.Context(), r.PathValue("id"), req.input())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type row struct {
		ChargeID     string `json:"charge_id"`
		Period       string `json:"period"`
		Cents        int64  `json:"cents"`
		BalanceAfter int64  `json:"balance_after_cents"`
	}
	items := make([]row, 0, len(list))
	for _, a := range list {
		items = append(items, row(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// boPayment registra um pagamento (PG-01..PG-04).
func (s *Server) boPayment(w http.ResponseWriter, r *http.Request) {
	var req paymentRequestJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.RegisterPayment(r.Context(), r.PathValue("id"),
		backoffice.PaymentRequest{PaymentInput: req.input(), LedgerVersion: req.LedgerVersion})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toContractView(v))
}

// boAdjustment registra desconto ou isenção numa mensalidade (AJ-01).
func (s *Server) boAdjustment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LedgerVersion int    `json:"ledger_version"`
		AmountCents   int64  `json:"amount_cents"`
		Reason        string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.AddAdjustment(r.Context(), r.PathValue("id"), r.PathValue("chargeId"), req.AmountCents, req.Reason, req.LedgerVersion)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toContractView(v))
}

func (s *Server) boReverse(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			LedgerVersion int `json:"ledger_version"`
		}
		if err := decodeJSON(r, &req); err != nil {
			s.writeError(w, r, err)
			return
		}
		v, err := s.backoffice.ReverseEntry(r.Context(), r.PathValue("id"), kind, r.PathValue("entryId"), req.LedgerVersion)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, toContractView(v))
	}
}

// boReversePayment estorna um pagamento inteiro (PG-06).
func (s *Server) boReversePayment(w http.ResponseWriter, r *http.Request) {
	s.boReverse(contract.EntryPayment)(w, r)
}

// boReverseAdjustment estorna um ajuste (AJ-03).
func (s *Server) boReverseAdjustment(w http.ResponseWriter, r *http.Request) {
	s.boReverse(contract.EntryAdjustment)(w, r)
}

var entryKindLabel = map[credits.Kind]string{
	credits.KindDebit: "uso", credits.KindRefund: "devolução", credits.KindGrant: "pacote",
	credits.KindAdjust: "ajuste", credits.KindOverage: "uso sem saldo",
}

// safeFileID é o id que pode entrar no nome do arquivo do CSV.
var safeFileID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// boSchoolStatementCSV exporta o extrato do mês (EX-01): `;` e BOM, para o
// Excel em português abrir com acentos. Mesmas linhas da tela; com `pessoa`
// (id do usuário), só os usos dela, como o filtro da tela.
func (s *Server) boSchoolStatementCSV(w http.ResponseWriter, r *http.Request) {
	sc, st, err := s.backoffice.SchoolStatement(r.Context(), r.PathValue("id"), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	person := strings.TrimSpace(r.URL.Query().Get("pessoa"))
	if person != "" && !safeFileID.MatchString(person) {
		s.writeError(w, r, lessonplan.Invalid("pessoa inválida"))
		return
	}
	name := fmt.Sprintf("extrato-%s-%s", sc.ID, st.Period)
	if person != "" {
		name += "-" + person
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, name))
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	_ = cw.Write([]string{"data", "tipo", "pessoa", "funcionalidade", "creditos", "origem", "motivo", "observacao"})
	zone := time.FixedZone("BRT", -3*3600)
	for _, e := range st.Entries {
		if person != "" && e.UserID != person {
			continue
		}
		kind := entryKindLabel[e.Kind]
		if kind == "" {
			kind = string(e.Kind)
		}
		_ = cw.Write([]string{
			e.At.In(zone).Format("2006-01-02 15:04"), kind, csvSafe(st.Names[e.UserID]), string(e.Feature),
			strconv.Itoa(e.Credits), e.Source, string(e.Reason), csvSafe(e.Note),
		})
	}
	cw.Flush()
}
