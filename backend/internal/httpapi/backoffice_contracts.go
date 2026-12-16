package httpapi

import (
	"encoding/csv"
	"fmt"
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

// Contrato da escola, billing e extrato em CSV (SPEC-024). Valores em centavos.

func (s *Server) registerBackofficeContracts(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/contract", s.operatorOnly(s.boSchoolContract))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/contract", s.operatorOnly(s.boUpdateContract))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/contract", s.operatorOnly(s.boRegisterContract))
	mux.HandleFunc("POST /v1/backoffice/proposals/{id}/apply", s.operatorOnly(s.boApplyProposal))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/charges/{chargeId}/paid", s.operatorOnly(s.boChargePaid))
	mux.HandleFunc("DELETE /v1/backoffice/schools/{id}/charges/{chargeId}/paid", s.operatorOnly(s.boChargeUnpaid))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/credits/statement.csv", s.operatorOnly(s.boSchoolStatementCSV))
	mux.HandleFunc("GET /v1/backoffice/billing", s.operatorOnly(s.boBilling))
}

// boBilling lista as cobranças de todas as escolas e os totais (BL-06).
func (s *Server) boBilling(w http.ResponseWriter, r *http.Request) {
	list, totals, err := s.backoffice.Billing(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type item struct {
		chargeJSON
		SchoolID   string `json:"school_id"`
		SchoolName string `json:"school_name"`
	}
	items := make([]item, 0, len(list))
	for _, ch := range list {
		items = append(items, item{chargeJSON: chargeJSON{ID: ch.ID, Period: ch.Period, AmountCents: ch.AmountCents, DueOn: ch.DueOn,
			PaidOn: ch.PaidOn, PaidNote: ch.PaidNote, PaidBy: ch.PaidBy, Status: ch.Status}, SchoolID: ch.SchoolID, SchoolName: ch.SchoolName})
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
	CreatedBy          string    `json:"created_by"`
	CreatedAt          time.Time `json:"created_at"`
}

func toContractJSON(c contract.Contract) contractJSON {
	return contractJSON{
		ID: c.ID, SchoolID: c.SchoolID, ProposalID: c.ProposalID, Version: c.Version, Status: c.Status, Mode: c.Mode,
		Package: c.Package, Fluency: c.Fluency, LetramentoTeachers: c.LetramentoTeachers, Teachers: c.Teachers,
		CreditsPerTeacher: c.CreditsPerTeacher, Franchise: c.Franchise(), MonthlyCents: c.MonthlyCents,
		AnnualCents: c.AnnualCents, BRLPerUSDCents: c.BRLPerUSDCents, StartsOn: c.StartsOn, EndsOn: c.EndsOn,
		BillingDay: c.BillingDay, Notes: c.Notes, CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt.UTC(),
	}
}

type chargeJSON struct {
	ID          string `json:"id"`
	Period      string `json:"period"`
	AmountCents int64  `json:"amount_cents"`
	DueOn       string `json:"due_on"`
	PaidOn      string `json:"paid_on"`
	PaidNote    string `json:"paid_note"`
	PaidBy      string `json:"paid_by"`
	Status      string `json:"status"`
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
		out.Charges = append(out.Charges, chargeJSON{ID: ch.ID, Period: ch.Period, AmountCents: ch.AmountCents, DueOn: ch.DueOn,
			PaidOn: ch.PaidOn, PaidNote: ch.PaidNote, PaidBy: ch.PaidBy, Status: ch.Status})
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

// boUpdateContract grava uma versão nova do contrato (CT-05).
func (s *Server) boUpdateContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version           int     `json:"version"`
		Teachers          *int    `json:"teachers"`
		CreditsPerTeacher *int    `json:"credits_per_teacher"`
		MonthlyCents      *int64  `json:"monthly_cents"`
		EndsOn            *string `json:"ends_on"`
		BillingDay        *int    `json:"billing_day"`
		Notes             *string `json:"notes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	id := r.PathValue("id")
	v, err := s.backoffice.UpdateContract(r.Context(), id, req.Version, contract.Edit{
		Teachers: req.Teachers, CreditsPerTeacher: req.CreditsPerTeacher, MonthlyCents: req.MonthlyCents,
		EndsOn: req.EndsOn, BillingDay: req.BillingDay, Notes: req.Notes,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.schoolGate.Invalidate(id)
	writeJSON(w, http.StatusOK, toContractView(v))
}

// boChargePaid marca a cobrança como paga (BL-03).
func (s *Server) boChargePaid(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PaidOn string `json:"paid_on"`
		Note   string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.backoffice.SetChargePaid(r.Context(), r.PathValue("id"), r.PathValue("chargeId"), req.PaidOn, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toContractView(v))
}

// boChargeUnpaid desfaz o pagamento (BL-03).
func (s *Server) boChargeUnpaid(w http.ResponseWriter, r *http.Request) {
	v, err := s.backoffice.ClearChargePaid(r.Context(), r.PathValue("id"), r.PathValue("chargeId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toContractView(v))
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
