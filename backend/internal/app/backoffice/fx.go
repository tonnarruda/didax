package backoffice

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/fx"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Câmbio do backoffice (DIDAX-BACKOFFICE-001 §3.6): cadastro manual, com
// histórico e vigência, auditado. É a fonte do câmbio de custo de IA em reais,
// da tabela de preços e das propostas novas. Contrato já fechado guarda a
// cotação da época.

// FXRates devolve o histórico, do mais novo para o mais antigo, e a cotação de hoje.
func (s *Service) FXRates(ctx context.Context) ([]fx.Period, *fx.Rate, error) {
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return nil, nil, err
	}
	var current *fx.Rate
	if r, ok := sched.On(s.today()); ok {
		current = &r
	}
	return sched.History(), current, nil
}

// AddFXRate cadastra uma cotação que vale a partir de validFrom (hoje ou depois).
func (s *Service) AddFXRate(ctx context.Context, brlPerUSDCents int64, validFrom, note string) (*fx.Rate, error) {
	if s.fx == nil {
		return nil, lessonplan.Internal("cadastro de câmbio indisponível", nil)
	}
	op := OperatorFrom(ctx)
	r := fx.Rate{
		ID: s.ids.NewID("fx"), BRLPerUSDCents: brlPerUSDCents, ValidFrom: strings.TrimSpace(validFrom),
		Note: strings.TrimSpace(note), CreatedAt: s.clock.Now(), CreatedBy: op.Email,
	}
	if r.ValidFrom == "" {
		r.ValidFrom = s.today()
	}
	if err := r.Validate(s.today()); err != nil {
		return nil, err
	}
	if err := s.fx.AppendFXRate(ctx, r); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("US$ 1 = %s a partir de %s", brl(r.BRLPerUSDCents), r.ValidFrom)
	if before, ok := s.fxBefore(ctx, r); ok {
		detail = fmt.Sprintf("US$ 1: %s → %s a partir de %s", brl(before), brl(r.BRLPerUSDCents), r.ValidFrom)
	}
	return &r, s.record(ctx, operator.ActionFXRate, "", r.ID, detail)
}

// EnsureFXSeed cria a primeira cotação a partir da tabela de preços, uma vez,
// quando o cadastro está vazio. Vale a partir de hoje: antes dela, o custo
// segue convertido como era (câmbio do contrato ou da tabela).
func (s *Service) EnsureFXSeed(ctx context.Context) error {
	if s.fx == nil {
		return nil
	}
	list, err := s.fx.ListFXRates(ctx)
	if err != nil || len(list) > 0 {
		return err
	}
	cents := int64(0)
	if s.proposals != nil {
		t, err := s.proposals.PriceTable(ctx)
		if err != nil {
			return err
		}
		cents = t.Current().BRLPerUSDCents
	}
	if cents < fx.MinBRLPerUSDCents || cents > fx.MaxBRLPerUSDCents {
		return nil
	}
	return s.fx.AppendFXRate(ctx, fx.Rate{
		ID: s.ids.NewID("fx"), BRLPerUSDCents: cents, ValidFrom: s.today(),
		Note: "Migrada da tabela de preços ao criar o cadastro de câmbio", CreatedAt: s.clock.Now(), CreatedBy: "migracao",
	})
}

func (s *Service) fxSchedule(ctx context.Context) (fx.Schedule, error) {
	if s.fx == nil {
		return fx.Schedule{}, nil
	}
	list, err := s.fx.ListFXRates(ctx)
	if err != nil {
		return fx.Schedule{}, err
	}
	return fx.NewSchedule(list), nil
}

// fxBefore é a cotação que valia no dia anterior ao início da nova (para a auditoria).
func (s *Service) fxBefore(ctx context.Context, r fx.Rate) (int64, bool) {
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return 0, false
	}
	for _, p := range sched.History() {
		if p.ID != r.ID && !p.Superseded && p.ValidFrom <= r.ValidFrom {
			return p.BRLPerUSDCents, true
		}
	}
	return 0, false
}

// currentFX é a cotação de hoje; ok false sem cadastro.
func (s *Service) currentFX(ctx context.Context) (int64, bool, error) {
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return 0, false, err
	}
	r, ok := sched.On(s.today())
	return r.BRLPerUSDCents, ok, nil
}

// rateOn é o câmbio do dia: o do cadastro, ou fallback (regra anterior) para
// dias antes da primeira cotação.
func rateOn(sched fx.Schedule, day string, fallback int64) int64 {
	if r, ok := sched.On(day); ok {
		return r.BRLPerUSDCents
	}
	return fallback
}
