// Package aibudget é a franquia mensal de IA de cada escola (DIDAX-COM-003
// §6). A Didax libera um valor em reais por mês; toda a IA da escola, exceto
// o Letramento (pacote próprio), desconta dele pelo custo real de cada
// chamada. Acabou, a IA da escola para até virar o mês ou a Didax liberar
// mais. A gestão da escola vê a franquia secando em percentual, nunca em reais.
package aibudget

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// WarnPercent é a partir de quando a franquia está acabando (aviso à gestão).
const WarnPercent = 80

// MaxCents limita a franquia e o extra: R$ 1 milhão.
const MaxCents = 100_000_000

// Níveis da franquia no mês.
const (
	LevelOK        = "ok"
	LevelWarn      = "warn"
	LevelExhausted = "exhausted"
)

var zone = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// Month é o mês de t no horário de Brasília: "2026-12".
func Month(t time.Time) string { return t.In(zone).Format("2006-01") }

// FX devolve o câmbio em centavos de real por dólar.
type FX func(ctx context.Context) (int64, error)

// DefaultBRLPerUSDCents vale sem câmbio configurado (R$ 6,00).
const DefaultBRLPerUSDCents = 600

// Service é o caso de uso da franquia.
type Service struct {
	store ports.AIBudgetStore
	clock sys.Clock
	fx    FX
	log   *slog.Logger
}

// New monta o serviço. fx nil usa R$ 6,00.
func New(store ports.AIBudgetStore, clock sys.Clock, fx FX, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{store: store, clock: clock, fx: fx, log: log}
}

// Status é a franquia da escola no mês corrente.
type Status struct {
	// Configured false: escola sem franquia, a IA não é limitada por ela.
	Configured   bool
	Month        string
	MonthlyCents int64
	ExtraCents   int64
	// LimitCents = MonthlyCents + ExtraCents.
	LimitCents    int64
	SpentCents    int64
	SpentMicroUSD int64
	// Percent é o gasto sobre o limite, arredondado para baixo; passa de 100
	// quando a última chamada estourou.
	Percent int
	Level   string
	// ResetsOn é o 1º dia do mês seguinte (AAAA-MM-DD).
	ResetsOn string
	// ProjectedEndOn é o dia em que, no ritmo do mês, a franquia acaba;
	// vazio se dura até o fim do mês (ou ainda sem consumo).
	ProjectedEndOn string
	BRLPerUSDCents int64
}

// Exhausted diz se a IA da escola está parada pela franquia.
func (st Status) Exhausted() bool { return st.Level == LevelExhausted }

func (s *Service) rate(ctx context.Context) int64 {
	if s.fx == nil {
		return DefaultBRLPerUSDCents
	}
	v, err := s.fx(ctx)
	if err != nil || v <= 0 {
		if err != nil {
			s.log.WarnContext(ctx, "franquia de IA: câmbio indisponível, usando o padrão", slog.String("erro", err.Error()))
		}
		return DefaultBRLPerUSDCents
	}
	return v
}

// Status calcula a franquia da escola no mês corrente.
func (s *Service) Status(ctx context.Context, tenantID string) (Status, error) {
	now := s.clock.Now()
	month := Month(now)
	b, ok, err := s.store.FindAIBudget(ctx, tenantID)
	if err != nil {
		return Status{}, err
	}
	m, err := s.store.AIBudgetMonth(ctx, tenantID, month)
	if err != nil {
		return Status{}, err
	}
	return compute(now, b, ok, m, s.rate(ctx)), nil
}

// compute monta o Status; puro, para teste.
func compute(now time.Time, b ports.AIBudget, configured bool, m ports.AIBudgetMonth, fx int64) Status {
	local := now.In(zone)
	start := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, zone)
	next := start.AddDate(0, 1, 0)
	st := Status{
		Configured: configured && b.MonthlyCents > 0, Month: Month(now),
		MonthlyCents: b.MonthlyCents, ExtraCents: m.ExtraCents,
		SpentMicroUSD: m.SpentMicroUSD, BRLPerUSDCents: fx,
		ResetsOn: next.Format(time.DateOnly), Level: LevelOK,
	}
	st.LimitCents = st.MonthlyCents + st.ExtraCents
	// micro-dólares × centavos por dólar ÷ 1e6 = centavos de real.
	st.SpentCents = (m.SpentMicroUSD*fx + 500_000) / 1_000_000
	if !st.Configured {
		return st
	}
	if st.LimitCents > 0 {
		st.Percent = int(st.SpentCents * 100 / st.LimitCents)
	}
	switch {
	case st.SpentCents >= st.LimitCents:
		st.Level = LevelExhausted
	case st.Percent >= WarnPercent:
		st.Level = LevelWarn
	}
	// Projeção pelo ritmo do mês; no 1º dia, conta pelo menos um dia inteiro
	// para um pico da manhã não virar "acaba hoje".
	if st.SpentCents > 0 && st.Level != LevelExhausted {
		elapsed := max(local.Sub(start).Hours()/24, 1)
		perDay := float64(st.SpentCents) / elapsed
		left := float64(st.LimitCents-st.SpentCents) / perDay
		end := local.Add(time.Duration(left * 24 * float64(time.Hour)))
		if end.Before(next) {
			st.ProjectedEndOn = end.Format(time.DateOnly)
		}
	}
	return st
}

// Allow diz se a escola ainda pode usar a IA (exceto o Letramento). Escola
// sem franquia sempre pode.
func (s *Service) Allow(ctx context.Context, tenantID string) (Status, bool, error) {
	st, err := s.Status(ctx, tenantID)
	if err != nil {
		return st, true, err
	}
	return st, !st.Exhausted(), nil
}

// Budget devolve a franquia configurada; ok false se nunca configurada.
func (s *Service) Budget(ctx context.Context, tenantID string) (ports.AIBudget, bool, error) {
	return s.store.FindAIBudget(ctx, tenantID)
}

// List lista as franquias configuradas de todas as escolas.
func (s *Service) List(ctx context.Context) ([]ports.AIBudget, error) {
	return s.store.ListAIBudgets(ctx)
}

// SetMonthly grava o valor mensal da franquia. 0 desliga a franquia.
func (s *Service) SetMonthly(ctx context.Context, tenantID string, cents int64, by string) (ports.AIBudget, error) {
	if cents < 0 || cents > MaxCents {
		return ports.AIBudget{}, lessonplan.Invalid("a franquia mensal deve ficar entre R$ 0 e R$ 1.000.000",
			lessonplan.FieldError{Field: "monthly_cents", Reason: "out_of_range"})
	}
	b := ports.AIBudget{TenantID: tenantID, MonthlyCents: cents, UpdatedAt: s.clock.Now(), UpdatedBy: by}
	return b, s.store.PutAIBudget(ctx, b)
}

// ReleaseExtra libera mais valor no mês corrente (some na virada do mês).
func (s *Service) ReleaseExtra(ctx context.Context, tenantID string, cents int64) (string, error) {
	if cents < 100 || cents > MaxCents {
		return "", lessonplan.Invalid("o valor extra deve ficar entre R$ 1 e R$ 1.000.000",
			lessonplan.FieldError{Field: "cents", Reason: "out_of_range"})
	}
	month := Month(s.clock.Now())
	return month, s.store.AddAIBudgetExtra(ctx, tenantID, month, cents)
}

// Recorder envolve o contador de uso de IA: cada chamada com custo, fora do
// Letramento, também desconta da franquia do mês da escola.
func (s *Service) Recorder(next ports.AIUsageRecorder) ports.AIUsageRecorder {
	return recorder{next: next, s: s}
}

type recorder struct {
	next ports.AIUsageRecorder
	s    *Service
}

func (r recorder) RecordAICall(ctx context.Context, call ports.AICall) error {
	err := r.next.RecordAICall(ctx, call)
	if call.TenantID == "" || call.CostMicroUSD <= 0 || call.Feature.Literacy() {
		return err
	}
	if e := r.s.store.AddAIBudgetSpend(ctx, call.TenantID, Month(call.At), call.CostMicroUSD); e != nil {
		r.s.log.ErrorContext(ctx, "franquia de IA: consumo não somado", slog.String("tenant", call.TenantID), slog.String("erro", e.Error()))
		if err == nil {
			err = fmt.Errorf("franquia de IA: %w", e)
		}
	}
	return err
}
