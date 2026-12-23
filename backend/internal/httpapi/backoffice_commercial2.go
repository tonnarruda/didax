package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/commercialplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Planos, contratos 2.0 e indicadores financeiros (RF-005, RF-006).
func (s *Server) registerBackofficeCommercial2(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/plans", s.operatorCan(operator.PermContractsRead, s.boPlans))
	mux.HandleFunc("POST /v1/backoffice/plans", s.operatorCan(operator.PermContractsWrite, s.boCreatePlan))
	mux.HandleFunc("GET /v1/backoffice/plans/{id}", s.operatorCan(operator.PermContractsRead, s.boPlan))
	mux.HandleFunc("PUT /v1/backoffice/plans/{id}", s.operatorCan(operator.PermContractsWrite, s.boUpdatePlan))
	mux.HandleFunc("GET /v1/backoffice/contracts", s.operatorCan(operator.PermContractsRead, s.boContracts))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/terms", s.operatorCan(operator.PermContractsRead, s.boSchoolTerms))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/terms", s.operatorCan(operator.PermContractsWrite, s.boSetSchoolTerms))
	mux.HandleFunc("GET /v1/backoffice/finance/overview", s.operatorCan(operator.PermFinanceRead, s.boFinanceOverview))
}

type planTermsJSON struct {
	Pricing              string `json:"pricing"`
	PricePerStudentCents int64  `json:"price_per_student_cents"`
	MinimumCents         int64  `json:"minimum_cents"`
	FixedCents           int64  `json:"fixed_cents"`
	// Plano por correção (Letramento): preço por correção e mínimo por mês.
	PricePerCorrectionCents int64  `json:"price_per_correction_cents"`
	MinCorrections          int    `json:"min_corrections"`
	Periodicity             string `json:"periodicity"`
	StudentLimit            int    `json:"student_limit"`
}

func toPlanTermsJSON(t commercialplan.Terms) planTermsJSON {
	return planTermsJSON{Pricing: string(t.Pricing), PricePerStudentCents: t.PricePerStudentCents, MinimumCents: t.MinimumCents,
		FixedCents: t.FixedCents, Periodicity: string(t.Periodicity), StudentLimit: t.StudentLimit,
		PricePerCorrectionCents: t.PricePerCorrectionCents, MinCorrections: t.MinCorrections}
}

func (t planTermsJSON) terms() commercialplan.Terms {
	return commercialplan.Terms{Pricing: commercialplan.Pricing(t.Pricing), PricePerStudentCents: t.PricePerStudentCents, MinimumCents: t.MinimumCents,
		FixedCents: t.FixedCents, Periodicity: commercialplan.Periodicity(t.Periodicity), StudentLimit: t.StudentLimit,
		PricePerCorrectionCents: t.PricePerCorrectionCents, MinCorrections: t.MinCorrections}
}

type planVersionJSON struct {
	Version int       `json:"version"`
	At      time.Time `json:"at"`
	By      string    `json:"by"`
	planTermsJSON
}

type planJSON struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Modules são os recursos do plano (DIDAX-COM-004). Na leitura, plano
	// antigo vem com os recursos do nível mais os adicionais.
	Modules []string `json:"modules"`
	// Kind: principal ou adicional (proposta com vários planos).
	Kind     string   `json:"kind"`
	Package  string   `json:"package"`
	Addons   []string `json:"addons"`
	Features []string `json:"features"`
	planTermsJSON
	Status    string            `json:"status"`
	Version   int               `json:"version"`
	Versions  []planVersionJSON `json:"versions"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func toPlanJSON(p commercialplan.Plan) planJSON {
	vs := make([]planVersionJSON, 0, len(p.Versions))
	for i := len(p.Versions) - 1; i >= 0; i-- {
		v := p.Versions[i]
		vs = append(vs, planVersionJSON{Version: v.Version, At: v.At.UTC(), By: v.By, planTermsJSON: toPlanTermsJSON(v.Terms)})
	}
	return planJSON{ID: p.ID, Name: p.Name, Description: p.Description, Modules: modulesToStrings(p.ModuleList()), Kind: string(p.Normalize().Kind), Package: p.Package, Addons: nonNil(p.Addons), Features: nonNil(p.Features),
		planTermsJSON: toPlanTermsJSON(p.Terms), Status: string(p.Status), Version: p.Version, Versions: vs,
		CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC()}
}

func (p planJSON) plan() commercialplan.Plan {
	mods := make([]school.Module, len(p.Modules))
	for i, m := range p.Modules {
		mods[i] = school.Module(m)
	}
	return commercialplan.Plan{Name: p.Name, Description: p.Description, Modules: mods, Kind: commercialplan.Kind(p.Kind), Package: p.Package, Addons: p.Addons, Features: p.Features,
		Terms: p.planTermsJSON.terms(), Status: commercialplan.Status(p.Status)}
}

func (s *Server) boPlans(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListPlans(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]planJSON, 0, len(list))
	for _, p := range list {
		items = append(items, toPlanJSON(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boPlan(w http.ResponseWriter, r *http.Request) {
	p, err := s.backoffice.FindPlan(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toPlanJSON(*p))
}

func (s *Server) boCreatePlan(w http.ResponseWriter, r *http.Request) {
	var req planJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.backoffice.CreatePlan(r.Context(), req.plan())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPlanJSON(*p))
}

func (s *Server) boUpdatePlan(w http.ResponseWriter, r *http.Request) {
	var req planJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.backoffice.UpdatePlan(r.Context(), r.PathValue("id"), req.plan())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toPlanJSON(*p))
}

type termsChangeJSON struct {
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Detail string    `json:"detail"`
}

type termsJSON struct {
	PlanID           string            `json:"plan_id"`
	PlanVersion      int               `json:"plan_version"`
	LicensedStudents int               `json:"licensed_students"`
	DiscountCents    int64             `json:"discount_cents"`
	Conditions       string            `json:"conditions"`
	UpdatedAt        *time.Time        `json:"updated_at,omitempty"`
	UpdatedBy        string            `json:"updated_by,omitempty"`
	History          []termsChangeJSON `json:"history"`
}

func toTermsJSON(t backoffice.ContractTerms) termsJSON {
	out := termsJSON{PlanID: t.PlanID, PlanVersion: t.PlanVersion, LicensedStudents: t.LicensedStudents, DiscountCents: t.DiscountCents,
		Conditions: t.Conditions, UpdatedBy: t.UpdatedBy, History: []termsChangeJSON{}}
	if !t.UpdatedAt.IsZero() {
		u := t.UpdatedAt.UTC()
		out.UpdatedAt = &u
	}
	for _, h := range t.History {
		out.History = append(out.History, termsChangeJSON{At: h.At.UTC(), By: h.By, Detail: h.Detail})
	}
	return out
}

func (s *Server) boSchoolTerms(w http.ResponseWriter, r *http.Request) {
	t, err := s.backoffice.SchoolTerms(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toTermsJSON(t))
}

func (s *Server) boSetSchoolTerms(w http.ResponseWriter, r *http.Request) {
	var req termsJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.backoffice.SetSchoolTerms(r.Context(), r.PathValue("id"), backoffice.TermsInput{
		PlanID: req.PlanID, LicensedStudents: req.LicensedStudents, DiscountCents: req.DiscountCents, Conditions: req.Conditions,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toTermsJSON(t))
}

type licensingJSON struct {
	Licensed   int  `json:"licensed"`
	Registered int  `json:"registered"`
	Active     int  `json:"active"`
	Percent    int  `json:"percent"`
	Over       bool `json:"over"`
}

type contractRowJSON struct {
	SchoolID         string        `json:"school_id"`
	SchoolName       string        `json:"school_name"`
	SchoolStatus     string        `json:"school_status"`
	OrganizationID   string        `json:"organization_id"`
	OrganizationName string        `json:"organization_name"`
	Status           string        `json:"status"`
	Contract         *contractJSON `json:"contract"`
	Terms            termsJSON     `json:"terms"`
	PlanName         string        `json:"plan_name"`
	ReferenceCents   int64         `json:"reference_cents"`
	Licensing        licensingJSON `json:"licensing"`
	ProposalID       string        `json:"proposal_id,omitempty"`
	ProposalNumber   int           `json:"proposal_number,omitempty"`
}

func (s *Server) boContracts(w http.ResponseWriter, r *http.Request) {
	rows, err := s.backoffice.ContractsOverview(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]contractRowJSON, 0, len(rows))
	for _, row := range rows {
		item := contractRowJSON{
			SchoolID: row.SchoolID, SchoolName: row.SchoolName, SchoolStatus: row.SchoolStatus,
			OrganizationID: row.OrganizationID, OrganizationName: row.OrganizationName, Status: row.Status,
			Terms: toTermsJSON(row.Terms), PlanName: row.PlanName, ReferenceCents: row.ReferenceCents,
			Licensing:  licensingJSON{Licensed: row.Licensing.Licensed, Registered: row.Licensing.Registered, Active: row.Licensing.Active, Percent: row.Licensing.Percent, Over: row.Licensing.Over},
			ProposalID: row.ProposalID, ProposalNumber: row.ProposalNumber,
		}
		if row.Contract != nil {
			c := toContractJSON(*row.Contract)
			item.Contract = &c
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type monthValueJSON struct {
	Month string `json:"month"`
	Cents int64  `json:"cents"`
}

func (s *Server) boFinanceOverview(w http.ResponseWriter, r *http.Request) {
	fi, err := s.backoffice.FinanceOverview(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	series := make([]monthValueJSON, 0, len(fi.Series))
	for _, m := range fi.Series {
		series = append(series, monthValueJSON{Month: m.Month, Cents: m.Cents})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mrr_cents": fi.MRRCents, "arr_cents": fi.ARRCents,
		"overdue_cents": fi.OverdueCents, "overdue_count": fi.OverdueCount, "overdue_schools": fi.OverdueSchool,
		"paying_orgs": fi.PayingOrgs, "ticket_cents": fi.TicketCents,
		"churn_percent": fi.ChurnPercent, "churn_cents": fi.ChurnCents,
		"billed_month_cents": fi.BilledMonthCents, "received_month_cents": fi.ReceivedMonthCents,
		"upcoming_cents": fi.UpcomingCents, "upcoming_count": fi.UpcomingCount,
		"expiring_contracts": fi.ExpiringContracts, "expired_contracts": fi.ExpiredContracts,
		"mrr_series": series,
	})
}
