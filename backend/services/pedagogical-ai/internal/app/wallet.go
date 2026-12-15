package app

import (
	"context"
	"errors"
	"sync"
	"time"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Nomes estáveis dos assinantes (BR-08 do bus).
const (
	SubscriberWallet    = "pedagogical-ai.create-wallet"
	SubscriberAllowance = "pedagogical-ai.update-allowance"
)

// maxCASAttempts limita o laço do compare-and-set da carteira (BR-41).
const maxCASAttempts = 20

// updateWallet aplica fn à carteira da escola e grava pela versão (BR-41):
// conflito → relê e refaz. Quando a operação renovou o mês, grava o
// MONTHLY_RESET no ledger (idempotente pelo _id). Erro de fn não grava nada.
func (s *Service) updateWallet(ctx context.Context, schoolID string, fn func(w *domain.Wallet) error) (domain.Wallet, error) {
	for attempt := 0; attempt < maxCASAttempts; attempt++ {
		w, err := s.Repo.WalletBySchool(ctx, schoolID)
		if err != nil {
			return domain.Wallet{}, err
		}
		version, period := w.Version, w.Period
		if err := fn(&w); err != nil {
			return domain.Wallet{}, err
		}
		saved, err := s.Repo.SaveWallet(ctx, w, version)
		if store.IsStale(err) {
			continue
		}
		if err != nil {
			return domain.Wallet{}, err
		}
		if saved.Period != period {
			if _, err := s.Repo.InsertLedger(ctx, domain.ResetEntry(schoolID, saved.Period, saved.MonthlyAllowance, s.Clock.Now())); err != nil {
				s.logger().ErrorContext(ctx, "renovação do mês sem registro no ledger", "school_id", schoolID, "period", saved.Period, "err", err)
			}
		}
		return saved, nil
	}
	return domain.Wallet{}, errs.Wrap(errs.Internal, "", errors.New("ai: carteira disputada demais (compare-and-set)"))
}

// Subscribe registra os assinantes no bus (FR-57, FR-58).
func (s *Service) Subscribe(bus events.Bus) {
	events.Subscribe(bus, schoolapi.TopicSchoolCreated, SubscriberWallet, s.HandleSchoolCreated)
	events.Subscribe(bus, billingapi.TopicSubscriptionUpdated, SubscriberAllowance, s.HandleSubscriptionUpdated)
}

// HandleSchoolCreated cria a carteira com a cota negociada (FR-57). Idempotente:
// a 2ª entrega não cria outra nem muda a primeira (AC-58).
func (s *Service) HandleSchoolCreated(ctx context.Context, ev events.Envelope[schoolapi.SchoolCreated]) error {
	return s.ensureWallet(ctx, ev.Payload.SchoolID, ev.Payload.AIMonthlyCredits)
}

func (s *Service) ensureWallet(ctx context.Context, schoolID string, allowance int) error {
	w, err := domain.NewWallet("", schoolID, allowance, s.Clock.Now())
	if err != nil {
		return err
	}
	created, err := s.Repo.CreateWallet(ctx, w)
	if err != nil {
		return err
	}
	if created {
		s.logger().InfoContext(ctx, "carteira de IA criada", "school_id", schoolID, "monthly_allowance", allowance)
	}
	return nil
}

// HandleSubscriptionUpdated aplica a nova cota negociada (FR-58, AC-77): aumento
// vale já, redução no mês seguinte. Escola sem carteira (antiga) ganha uma.
func (s *Service) HandleSubscriptionUpdated(ctx context.Context, ev events.Envelope[billingapi.SubscriptionUpdated]) error {
	p := ev.Payload
	_, err := s.updateWallet(ctx, p.SchoolID, func(w *domain.Wallet) error {
		_, err := w.SetAllowance(p.AIMonthlyCredits, s.Clock.Now())
		return err
	})
	if errs.Is(err, errs.NotFound) {
		return s.ensureWallet(ctx, p.SchoolID, p.AIMonthlyCredits)
	}
	return err
}

// WalletView é a carteira como sai na API (FR-59, FR-60).
type WalletView struct {
	Period           string
	MonthlyAllowance int
	MonthlyRemaining int
	ExtraCredits     int
	Available        int
	Reserved         int
	Ledger           []domain.LedgerEntry
	// Full é false para o professor: só Period e Available valem (FR-59).
	Full bool
	// MonthCostMicroUSD e UnpricedCalls só no backoffice (FR-60).
	MonthCostMicroUSD int64
	UnpricedCalls     int
}

func viewOf(w domain.Wallet, now time.Time) WalletView {
	w.Rollover(now) // só para mostrar: quem grava a renovação é a próxima escrita
	return WalletView{Period: w.Period, MonthlyAllowance: w.MonthlyAllowance, MonthlyRemaining: w.MonthlyRemaining,
		ExtraCredits: w.ExtraCredits, Available: w.Available(), Reserved: w.Reserved(), Full: true}
}

// Wallet é o GET /ai/wallet (FR-59): completa para admin e coordenador, só o disponível para o professor.
func (s *Service) Wallet(ctx context.Context, rc reqctx.RequestContext) (WalletView, error) {
	if rc.ActiveSchoolID == "" || !domain.CanUseAI(rc.Role) {
		return WalletView{}, errs.NewForbidden("sem permissão para ver a carteira")
	}
	w, err := s.Repo.WalletBySchool(ctx, rc.ActiveSchoolID)
	if err != nil {
		return WalletView{}, err
	}
	v := viewOf(w, s.Clock.Now())
	if !domain.SeesFullWallet(rc.Role) {
		return WalletView{Period: v.Period, Available: v.Available}, nil
	}
	if v.Ledger, err = s.Repo.LedgerOfSchool(ctx, rc.ActiveSchoolID, 50); err != nil {
		return WalletView{}, err
	}
	return v, nil
}

// BackofficeWallet é o GET /backoffice/schools/{id}/ai-wallet (FR-60): carteira,
// 100 movimentos e o custo do mês em US$ (mês civil de Brasília).
func (s *Service) BackofficeWallet(ctx context.Context, schoolID string) (WalletView, error) {
	w, err := s.Repo.WalletBySchool(ctx, schoolID)
	if err != nil {
		return WalletView{}, err
	}
	now := s.Clock.Now()
	v := viewOf(w, now)
	if v.Ledger, err = s.Repo.LedgerOfSchool(ctx, schoolID, 100); err != nil {
		return WalletView{}, err
	}
	from, to := monthBounds(now)
	if v.MonthCostMicroUSD, v.UnpricedCalls, err = s.Repo.CostBetween(ctx, schoolID, from, to); err != nil {
		return WalletView{}, err
	}
	return v, nil
}

// monthBounds é o mês civil de now em America/Sao_Paulo, em UTC.
func monthBounds(now time.Time) (time.Time, time.Time) {
	p, _ := time.Parse("2006-01", domain.Period(now))
	loc := time.FixedZone("-03", -3*60*60) // Brasil sem horário de verão desde 2019
	from := time.Date(p.Year(), p.Month(), 1, 0, 0, 0, 0, loc)
	return from.UTC(), from.AddDate(0, 1, 0).UTC()
}

// Grant soma créditos extras pelo backoffice (FR-61). A carteira é gravada
// primeiro; o GRANT entra no ledger em seguida (se o ledger falhar, o crédito
// fica e o erro vai para o log: melhor a escola ter o crédito sem a linha do
// que a linha sem o crédito).
func (s *Service) Grant(ctx context.Context, operatorID, schoolID string, credits int, reason string) (WalletView, error) {
	var clean string
	w, err := s.updateWallet(ctx, schoolID, func(w *domain.Wallet) error {
		r, err := w.Grant(credits, reason, s.Clock.Now())
		clean = r
		return err
	})
	if err != nil {
		return WalletView{}, err
	}
	entry := domain.GrantEntry(s.IDs.NewID(), schoolID, operatorID, credits, clean, w.Period, s.Clock.Now())
	if _, err := s.Repo.InsertLedger(ctx, entry); err != nil {
		s.logger().ErrorContext(ctx, "crédito extra sem registro no ledger", "school_id", schoolID, "credits", credits, "err", err)
	}
	s.logger().InfoContext(ctx, "créditos extras concedidos", "school_id", schoolID, "credits", credits, "by", operatorID)
	return viewOf(w, s.Clock.Now()), nil
}

// Sweep trata as reservas esquecidas (BR-44, AC-63): com débito no ledger, retira
// a reserva; sem débito, devolve. Devolve quantas tratou.
func (s *Service) Sweep(ctx context.Context) (int, error) {
	now := s.Clock.Now()
	wallets, err := s.Repo.WalletsWithReservationsBefore(ctx, now.Add(-s.StaleAfter()))
	if err != nil {
		return 0, err
	}
	handled := 0
	var errsAll []error
	for _, w := range wallets {
		for _, r := range w.Stale(now, s.StaleAfter()) {
			debited, err := s.Repo.LedgerExists(ctx, r.OperationID)
			if err != nil {
				errsAll = append(errsAll, err)
				continue
			}
			_, err = s.updateWallet(ctx, w.SchoolID, func(w *domain.Wallet) error {
				if debited {
					_, err := w.Confirm(r.OperationID, s.Clock.Now())
					return err
				}
				_, _, err := w.Release(r.OperationID, s.Clock.Now())
				return err
			})
			if errs.Is(err, errs.NotFound) {
				continue // outra rodada ou a própria ação já tratou
			}
			if err != nil {
				errsAll = append(errsAll, err)
				continue
			}
			handled++
			s.logger().WarnContext(ctx, "reserva esquecida tratada", "school_id", w.SchoolID, "operation_id", r.OperationID, "debited", debited)
		}
	}
	return handled, errors.Join(errsAll...)
}

// SweepInterval é o intervalo do varredor (BR-44).
const SweepInterval = 5 * time.Minute

// Sweeper roda o varredor no boot e a cada SweepInterval, até Stop.
type Sweeper struct {
	svc      *Service
	interval time.Duration
	mu       sync.Mutex
	stop     chan struct{}
	done     chan struct{}
}

// NewSweeper cria o varredor; interval ≤ 0 usa SweepInterval.
func NewSweeper(svc *Service, interval time.Duration) *Sweeper {
	if interval <= 0 {
		interval = SweepInterval
	}
	return &Sweeper{svc: svc, interval: interval}
}

// Start começa a rodar (uma vez; chamadas repetidas não fazem nada).
func (w *Sweeper) Start(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stop != nil {
		return
	}
	w.stop, w.done = make(chan struct{}), make(chan struct{})
	go func(stop, done chan struct{}) {
		defer close(done)
		t := time.NewTicker(w.interval)
		defer t.Stop()
		for {
			if _, err := w.svc.Sweep(ctx); err != nil {
				w.svc.logger().ErrorContext(ctx, "varredor de reservas com erro", "err", err)
			}
			select {
			case <-stop:
				return
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}(w.stop, w.done)
}

// Stop para e espera a rodada em andamento.
func (w *Sweeper) Stop() {
	w.mu.Lock()
	stop, done := w.stop, w.done
	w.stop = nil
	w.mu.Unlock()
	if stop == nil {
		return
	}
	close(stop)
	<-done
}
