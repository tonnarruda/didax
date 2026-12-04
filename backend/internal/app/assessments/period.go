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

// ChangeLock recusa mudar o que pesa na média de avaliação de período
// fechado (SPEC-017 BL-07).
type ChangeLock interface {
	CheckAssessmentChange(ctx context.Context, a *assessment.Assessment, targetPeriodID string) error
}

// WithChangeLock liga a trava do fechamento de período.
func (s *Service) WithChangeLock(l ChangeLock) *Service {
	s.lock = l
	return s
}

// touchesGrade indica se o PATCH muda de fato algo que pesa na média. O
// editor manda o formulário inteiro; corrigir o título não pode esbarrar
// na trava.
func touchesGrade(cur *assessment.Assessment, in assessment.Patch, effectivePeriod string) bool {
	if in.Kind != nil && in.Kind.Effective() != cur.Kind.Effective() {
		return true
	}
	if in.ResetCountsForGrade || in.CountsForGrade != nil {
		next := cur.Kind.CountsByDefault()
		if in.Kind != nil {
			next = in.Kind.CountsByDefault()
		}
		if in.CountsForGrade != nil {
			next = *in.CountsForGrade
		}
		if next != cur.CountsTowardGrade() {
			return true
		}
	}
	if in.PeriodID != nil && strings.TrimSpace(*in.PeriodID) != effectivePeriod {
		return true
	}
	if in.Items != nil && assessment.ItemsChangeGrading(cur.Items, *in.Items) {
		return true
	}
	if in.ClassIDs != nil && !sameSet(cur.ClassIDs, *in.ClassIDs) {
		return true
	}
	// Trocar os alunos da atividade direcionada (F2-06) muda quem tem nota.
	if in.StudentIDs != nil && !sameSet(cur.StudentIDs, *in.StudentIDs) {
		return true
	}
	return in.Status != nil && *in.Status != cur.Status
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]int{}
	for _, v := range a {
		seen[v]++
	}
	for _, v := range b {
		seen[v]--
		if seen[v] < 0 {
			return false
		}
	}
	return true
}

func (s *Service) checkChange(ctx context.Context, value *assessment.Assessment, target string) error {
	if s.lock == nil || value.Status == assessment.StatusDraft {
		return nil
	}
	return s.lock.CheckAssessmentChange(ctx, value, target)
}
