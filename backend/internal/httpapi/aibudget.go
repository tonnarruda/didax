package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Franquia mensal de IA da escola (DIDAX-COM-003 §6): toda a IA, exceto o
// Letramento, para quando a franquia do mês acaba. A gestão vê o percentual.

type aiBudgetChecker interface {
	Allow(ctx context.Context, tenantID string) (aibudget.Status, bool, error)
	Status(ctx context.Context, tenantID string) (aibudget.Status, error)
}

// SetAIBudget liga a franquia de IA.
func (s *Server) SetAIBudget(b aiBudgetChecker) *Server {
	s.aiBudget = b
	return s
}

// allowBudget responde 429 ai_budget_exhausted quando a franquia acabou. Falha
// na leitura não bloqueia (só registra).
func (s *Server) allowBudget(w http.ResponseWriter, r *http.Request, actor lessonplan.Actor, feature usage.Feature) bool {
	if s.aiBudget == nil || feature.Literacy() || actor.TenantID == "" {
		return true
	}
	st, ok, err := s.aiBudget.Allow(r.Context(), actor.TenantID)
	if err != nil {
		s.log.ErrorContext(r.Context(), "ia: franquia indisponível", slog.String("erro", err.Error()))
		return true
	}
	if !ok {
		s.log.InfoContext(r.Context(), "ia: franquia da escola esgotada",
			slog.String("tenant", actor.TenantID), slog.String("mes", st.Month))
		s.writeError(w, r, errAIBudgetExhausted(st.ResetsOn))
		return false
	}
	return true
}

// aiBudgetJSON é a franquia para a escola: percentual, nunca reais.
type aiBudgetJSON struct {
	Configured     bool   `json:"configured"`
	Month          string `json:"month"`
	Percent        int    `json:"percent"`
	Level          string `json:"level"`
	ResetsOn       string `json:"resets_on"`
	ProjectedEndOn string `json:"projected_end_on,omitempty"`
}

// getAIBudget é a franquia do mês para coordenação, direção e administração.
func (s *Server) getAIBudget(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	if !access.Allows(actor, access.AIBudget, access.View) {
		s.writeError(w, r, lessonplan.Forbidden("sem permissão para ver o uso de IA da escola"))
		return
	}
	if s.aiBudget == nil {
		writeJSON(w, http.StatusOK, aiBudgetJSON{Level: aibudget.LevelOK})
		return
	}
	st, err := s.aiBudget.Status(r.Context(), actor.TenantID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, aiBudgetJSON{Configured: st.Configured, Month: st.Month, Percent: st.Percent,
		Level: st.Level, ResetsOn: st.ResetsOn, ProjectedEndOn: st.ProjectedEndOn})
}
