package assessments

import (
	"context"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// PeriodResolver liga a avaliação ao ano letivo da escola (SPEC-017 BL-03).
type PeriodResolver interface {
	PeriodAt(ctx context.Context, tenantID string, at time.Time) (term.Period, error)
	Resolve(ctx context.Context, tenantID, periodID string) (*term.Term, term.Period, error)
}

// WithPeriods liga o período letivo. Sem ele, period_id fica como veio.
func (s *Service) WithPeriods(p PeriodResolver) *Service {
	s.periods = p
	return s
}

// assignPeriod preenche o período padrão (o da data de hoje) ou confere o
// período escolhido.
func (s *Service) assignPeriod(ctx context.Context, value *assessment.Assessment) error {
	if s.periods == nil {
		return nil
	}
	value.PeriodID = strings.TrimSpace(value.PeriodID)
	if value.PeriodID == "" {
		p, err := s.periods.PeriodAt(ctx, value.TenantID, s.clock.Now())
		if err != nil {
			return err
		}
		value.PeriodID = p.ID
		return nil
	}
	_, _, err := s.periods.Resolve(ctx, value.TenantID, value.PeriodID)
	return err
}

// checkPeriodPatch confere a troca de período pedida no PATCH.
func (s *Service) checkPeriodPatch(ctx context.Context, tenantID string, periodID *string) error {
	if periodID == nil || s.periods == nil {
		return nil
	}
	if strings.TrimSpace(*periodID) == "" {
		return lessonplan.Invalid("informe o período", lessonplan.FieldError{Field: "period_id", Reason: "required"})
	}
	_, _, err := s.periods.Resolve(ctx, tenantID, strings.TrimSpace(*periodID))
	return err
}

// effectivePeriod completa o período de avaliações antigas pela data de
// criação, só na leitura (não grava).
func (s *Service) effectivePeriod(ctx context.Context, values ...*assessment.Assessment) {
	if s.periods == nil {
		return
	}
	for _, v := range values {
		if v == nil || v.PeriodID != "" {
			continue
		}
		if p, err := s.periods.PeriodAt(ctx, v.TenantID, v.CreatedAt); err == nil {
			v.PeriodID = p.ID
		}
	}
}
