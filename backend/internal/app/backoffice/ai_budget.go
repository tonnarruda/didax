package backoffice

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Franquia mensal de IA da escola (DIDAX-COM-003 §6): o operador define o
// valor por mês e libera extra no mês corrente. O contrato aplicado sem
// franquia ganha a reserva de IA sugerida (D-20) como ponto de partida.

// SchoolAIBudget é a franquia da escola para a tela do contrato.
type SchoolAIBudget struct {
	aibudget.Status
	// SuggestedCents é a reserva mensal do contrato vigente (0 sem estimativa).
	SuggestedCents int64
	UpdatedAt      time.Time
	UpdatedBy      string
}

func (s *Service) needBudget() error {
	if s.aiBudget == nil {
		return lessonplan.Internal("franquia de IA indisponível", nil)
	}
	return nil
}

// SchoolAIBudget lê a franquia e o consumo do mês da escola.
func (s *Service) SchoolAIBudget(ctx context.Context, schoolID string) (*SchoolAIBudget, error) {
	if err := s.needBudget(); err != nil {
		return nil, err
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	st, err := s.aiBudget.Status(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	out := &SchoolAIBudget{Status: st}
	if b, ok, err := s.aiBudget.Budget(ctx, schoolID); err != nil {
		return nil, err
	} else if ok {
		out.UpdatedAt, out.UpdatedBy = b.UpdatedAt, b.UpdatedBy
	}
	if s.contracts != nil {
		cur, err := s.contracts.CurrentContract(ctx, schoolID)
		if err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
		if r, err := s.SchoolAIReserve(ctx, cur); err != nil {
			return nil, err
		} else if r != nil {
			out.SuggestedCents = r.MonthlyCents
		}
	}
	return out, nil
}

// SetSchoolAIBudget grava o valor mensal da franquia (0 desliga).
func (s *Service) SetSchoolAIBudget(ctx context.Context, schoolID string, cents int64) (*SchoolAIBudget, error) {
	if err := s.needBudget(); err != nil {
		return nil, err
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	prev, _, err := s.aiBudget.Budget(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if _, err := s.aiBudget.SetMonthly(ctx, schoolID, cents, s.actor(ctx)); err != nil {
		return nil, err
	}
	if prev.MonthlyCents != cents {
		if err := s.record(ctx, operator.ActionAIBudget, schoolID, schoolID,
			fmt.Sprintf("franquia mensal de IA %s → %s", budgetLabel(prev.MonthlyCents), budgetLabel(cents))); err != nil {
			return nil, err
		}
	}
	return s.SchoolAIBudget(ctx, schoolID)
}

// ReleaseSchoolAIBudget libera mais valor no mês corrente.
func (s *Service) ReleaseSchoolAIBudget(ctx context.Context, schoolID string, cents int64, note string) (*SchoolAIBudget, error) {
	if err := s.needBudget(); err != nil {
		return nil, err
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	b, ok, err := s.aiBudget.Budget(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if !ok || b.MonthlyCents == 0 {
		return nil, lessonplan.Invalid("defina a franquia mensal antes de liberar extra",
			lessonplan.FieldError{Field: "cents", Reason: "no_budget"})
	}
	month, err := s.aiBudget.ReleaseExtra(ctx, schoolID, cents)
	if err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("%s extra em %s", brl(cents), month)
	if n := strings.TrimSpace(note); n != "" {
		detail += ": " + n
	}
	if err := s.record(ctx, operator.ActionAIBudgetExtra, schoolID, schoolID, detail); err != nil {
		return nil, err
	}
	return s.SchoolAIBudget(ctx, schoolID)
}

// ensureContractBudget dá ao contrato aplicado a franquia sugerida, se a
// escola ainda não tem um (o operador ajusta depois).
func (s *Service) ensureContractBudget(ctx context.Context, schoolID string, c contract.Contract) error {
	if s.aiBudget == nil {
		return nil
	}
	if b, ok, err := s.aiBudget.Budget(ctx, schoolID); err != nil || (ok && b.MonthlyCents > 0) {
		return err
	}
	r, err := s.SchoolAIReserve(ctx, &c)
	if err != nil || r == nil || r.MonthlyCents <= 0 {
		return err
	}
	if _, err := s.aiBudget.SetMonthly(ctx, schoolID, r.MonthlyCents, s.actor(ctx)); err != nil {
		return err
	}
	return s.record(ctx, operator.ActionAIBudget, schoolID, schoolID,
		fmt.Sprintf("franquia mensal de IA sem franquia → %s (reserva sugerida do contrato)", brl(r.MonthlyCents)))
}

// budgetAttention diz se a franquia da escola pede ação da operação.
func (s *Service) budgetAttention(ctx context.Context, schoolID string) (string, bool, error) {
	st, err := s.aiBudget.Status(ctx, schoolID)
	if err != nil || !st.Configured {
		return "", false, err
	}
	switch st.Level {
	case aibudget.LevelExhausted:
		return fmt.Sprintf("franquia de IA esgotada (%s de %s): a IA da escola está parada", brl(st.SpentCents), brl(st.LimitCents)), true, nil
	case aibudget.LevelWarn:
		detail := fmt.Sprintf("franquia de IA em %d%% (%s de %s)", st.Percent, brl(st.SpentCents), brl(st.LimitCents))
		if st.ProjectedEndOn != "" {
			if t, err := time.Parse(time.DateOnly, st.ProjectedEndOn); err == nil {
				detail += ", acaba em " + t.Format("02/01")
			}
		}
		return detail, true, nil
	}
	return "", false, nil
}

func budgetLabel(cents int64) string {
	if cents == 0 {
		return "sem franquia"
	}
	return brl(cents)
}
