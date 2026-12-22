package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Franquia mensal de IA da escola no backoffice (DIDAX-COM-003 §6): valor por
// mês, extra no mês corrente e o consumo em reais (só a Didax vê reais).
func (s *Server) registerBackofficeAIBudget(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/ai-budget", s.operatorCan(operator.PermContractsRead, s.boSchoolAIBudget))
	mux.HandleFunc("PUT /v1/backoffice/schools/{id}/ai-budget", s.operatorCan(operator.PermContractsWrite, s.boSetSchoolAIBudget))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/ai-budget/extra", s.operatorCan(operator.PermContractsWrite, s.boReleaseSchoolAIBudget))
}

type boAIBudgetJSON struct {
	Configured     bool       `json:"configured"`
	Month          string     `json:"month"`
	MonthlyCents   int64      `json:"monthly_cents"`
	ExtraCents     int64      `json:"extra_cents"`
	LimitCents     int64      `json:"limit_cents"`
	SpentCents     int64      `json:"spent_cents"`
	Percent        int        `json:"percent"`
	Level          string     `json:"level"`
	ResetsOn       string     `json:"resets_on"`
	ProjectedEndOn string     `json:"projected_end_on,omitempty"`
	SuggestedCents int64      `json:"suggested_cents"`
	BRLPerUSDCents int64      `json:"brl_per_usd_cents"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty"`
	UpdatedBy      string     `json:"updated_by,omitempty"`
}

func toBOAIBudgetJSON(b *backoffice.SchoolAIBudget) boAIBudgetJSON {
	out := boAIBudgetJSON{Configured: b.Configured, Month: b.Month, MonthlyCents: b.MonthlyCents, ExtraCents: b.ExtraCents,
		LimitCents: b.LimitCents, SpentCents: b.SpentCents, Percent: b.Percent, Level: b.Level, ResetsOn: b.ResetsOn,
		ProjectedEndOn: b.ProjectedEndOn, SuggestedCents: b.SuggestedCents, BRLPerUSDCents: b.BRLPerUSDCents, UpdatedBy: b.UpdatedBy}
	if !b.UpdatedAt.IsZero() {
		t := b.UpdatedAt.UTC()
		out.UpdatedAt = &t
	}
	return out
}

func (s *Server) boSchoolAIBudget(w http.ResponseWriter, r *http.Request) {
	b, err := s.backoffice.SchoolAIBudget(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOAIBudgetJSON(b))
}

func (s *Server) boSetSchoolAIBudget(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MonthlyCents int64 `json:"monthly_cents"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	b, err := s.backoffice.SetSchoolAIBudget(r.Context(), r.PathValue("id"), req.MonthlyCents)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOAIBudgetJSON(b))
}

func (s *Server) boReleaseSchoolAIBudget(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cents int64  `json:"cents"`
		Note  string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	b, err := s.backoffice.ReleaseSchoolAIBudget(r.Context(), r.PathValue("id"), req.Cents, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOAIBudgetJSON(b))
}
