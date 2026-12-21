package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fx"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Câmbio do backoffice (DIDAX-BACKOFFICE-001 §3.6).

type fxRateJSON struct {
	ID             string    `json:"id"`
	BRLPerUSDCents int64     `json:"brl_per_usd_cents"`
	ValidFrom      string    `json:"valid_from"`
	ValidTo        string    `json:"valid_to,omitempty"`
	Superseded     bool      `json:"superseded,omitempty"`
	Note           string    `json:"note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	CreatedBy      string    `json:"created_by"`
}

type fxRateRequest struct {
	BRLPerUSDCents int64  `json:"brl_per_usd_cents"`
	ValidFrom      string `json:"valid_from"`
	Note           string `json:"note"`
}

func (s *Server) registerBackofficeFX(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/fx-rates", s.operatorCan(operator.PermFinanceRead, s.boFXRates))
	mux.HandleFunc("POST /v1/backoffice/fx-rates", s.operatorCan(operator.PermFinanceWrite, s.boAddFXRate))
}

func toFXRate(r fx.Rate) fxRateJSON {
	return fxRateJSON{ID: r.ID, BRLPerUSDCents: r.BRLPerUSDCents, ValidFrom: r.ValidFrom, Note: r.Note,
		CreatedAt: r.CreatedAt.UTC(), CreatedBy: r.CreatedBy}
}

func (s *Server) boFXRates(w http.ResponseWriter, r *http.Request) {
	history, current, err := s.backoffice.FXRates(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]fxRateJSON, 0, len(history))
	for _, p := range history {
		j := toFXRate(p.Rate)
		j.ValidTo, j.Superseded = p.ValidTo, p.Superseded
		items = append(items, j)
	}
	var cur *fxRateJSON
	if current != nil {
		c := toFXRate(*current)
		cur = &c
	}
	writeJSON(w, http.StatusOK, map[string]any{"current": cur, "items": items})
}

func (s *Server) boAddFXRate(w http.ResponseWriter, r *http.Request) {
	var req fxRateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	rate, err := s.backoffice.AddFXRate(r.Context(), req.BRLPerUSDCents, req.ValidFrom, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toFXRate(*rate))
}
