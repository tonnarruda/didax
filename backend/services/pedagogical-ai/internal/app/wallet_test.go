package app

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newID() string { return bson.NewObjectID().Hex() }

type env struct {
	svc   *Service
	repo  *store.Repo
	db    *mongo.Database
	clock *sys.FixedClock
}

func newEnv(t *testing.T, mod ...func(*Deps)) *env {
	t.Helper()
	db := mongotest.Database(t)
	repo := store.New(db)
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := sys.NewFixedClock(t0)
	d := Deps{Repo: repo, Clock: clock, IDs: sys.ObjectIDGen{}, Timeout: time.Minute}
	for _, m := range mod {
		m(&d)
	}
	return &env{svc: New(d), repo: repo, db: db, clock: clock}
}

func kindOf(t *testing.T, err error, k errs.Kind) {
	t.Helper()
	if !errs.Is(err, k) {
		t.Fatalf("erro = %v, quero %v", err, k)
	}
}

func schoolCreated(school string, credits int) events.Envelope[schoolapi.SchoolCreated] {
	return events.Envelope[schoolapi.SchoolCreated]{EventID: newID(), Payload: schoolapi.SchoolCreated{SchoolID: school, AIMonthlyCredits: credits}}
}

func subUpdated(school string, credits int) events.Envelope[billingapi.SubscriptionUpdated] {
	return events.Envelope[billingapi.SubscriptionUpdated]{EventID: newID(), Payload: billingapi.SubscriptionUpdated{SchoolID: school, AIMonthlyCredits: credits}}
}

func (e *env) wallet(t *testing.T, school string) domain.Wallet {
	t.Helper()
	w, err := e.repo.WalletBySchool(context.Background(), school)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// reserve grava uma reserva direto pelo domínio (as ações vêm na T-10).
func (e *env) reserve(t *testing.T, school, op string, a domain.Action) {
	t.Helper()
	if _, err := e.svc.updateWallet(context.Background(), school, func(w *domain.Wallet) error {
		_, err := w.Reserve(op, a, e.clock.Now())
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// AC-58: a carteira nasce com a cota negociada, e a 2ª entrega não muda nada.
func TestIntegrationSchoolCreatedIdempotent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	if err := e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 60)); err != nil {
		t.Fatal(err)
	}
	e.reserve(t, school, "op1", domain.ActionGenerateLesson)
	if err := e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 500)); err != nil {
		t.Fatal(err)
	}
	w := e.wallet(t, school)
	if w.MonthlyAllowance != 60 || w.MonthlyRemaining != 54 || len(w.Reservations) != 1 || w.Period != "2026-12" {
		t.Fatalf("carteira = %+v", w)
	}
	kindOf(t, e.svc.HandleSchoolCreated(ctx, schoolCreated(school, -1)), errs.Invalid)
}

// AC-77: aumento vale já, redução no mês seguinte; escola sem carteira ganha uma.
func TestIntegrationSubscriptionUpdated(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	if err := e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 60)); err != nil {
		t.Fatal(err)
	}
	e.reserve(t, school, "op1", domain.ActionGenerateLesson) // 54 restantes
	if err := e.svc.HandleSubscriptionUpdated(ctx, subUpdated(school, 100)); err != nil {
		t.Fatal(err)
	}
	if w := e.wallet(t, school); w.MonthlyAllowance != 100 || w.MonthlyRemaining != 94 {
		t.Fatalf("aumento: %+v", w)
	}
	if err := e.svc.HandleSubscriptionUpdated(ctx, subUpdated(school, 10)); err != nil {
		t.Fatal(err)
	}
	if w := e.wallet(t, school); w.MonthlyAllowance != 10 || w.MonthlyRemaining != 94 {
		t.Fatalf("redução vale só no mês seguinte: %+v", w)
	}
	e.clock.Set(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
	if err := e.svc.HandleSubscriptionUpdated(ctx, subUpdated(school, 10)); err != nil {
		t.Fatal(err)
	}
	w := e.wallet(t, school)
	if w.Period != "2027-01" || w.MonthlyRemaining != 10 {
		t.Fatalf("mês novo: %+v", w)
	}
	if ok, _ := e.repo.LedgerExists(ctx, domain.ResetEntryID(school, "2027-01")); !ok {
		t.Fatal("renovação sem MONTHLY_RESET no ledger")
	}
	other := newID()
	if err := e.svc.HandleSubscriptionUpdated(ctx, subUpdated(other, 30)); err != nil {
		t.Fatal(err)
	}
	if w := e.wallet(t, other); w.MonthlyAllowance != 30 || w.MonthlyRemaining != 30 {
		t.Fatalf("escola antiga sem carteira: %+v", w)
	}
	kindOf(t, e.svc.HandleSubscriptionUpdated(ctx, subUpdated(school, -5)), errs.Invalid)
}

func TestIntegrationSubscribeThroughBus(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	bus := events.NewMemoryBus(e.clock)
	e.svc.Subscribe(bus)
	school := newID()
	if err := events.Publish(ctx, bus, schoolapi.TopicSchoolCreated, newID(), schoolapi.SchoolCreated{SchoolID: school, AIMonthlyCredits: 40}); err != nil {
		t.Fatal(err)
	}
	if err := events.Publish(ctx, bus, billingapi.TopicSubscriptionUpdated, newID(), billingapi.SubscriptionUpdated{SchoolID: school, AIMonthlyCredits: 45}); err != nil {
		t.Fatal(err)
	}
	if w := e.wallet(t, school); w.MonthlyAllowance != 45 || w.MonthlyRemaining != 45 {
		t.Fatalf("carteira = %+v", w)
	}
}

// AC-65: professor vê só o disponível; admin e coordenador veem tudo.
func TestIntegrationWalletView(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 60))
	if _, err := e.svc.Grant(ctx, "ops", school, 5, "cortesia de dezembro"); err != nil {
		t.Fatal(err)
	}
	e.reserve(t, school, "op1", domain.ActionClarify)
	for _, role := range []reqctx.Role{reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator} {
		v, err := e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", ActiveSchoolID: school, Role: role})
		if err != nil {
			t.Fatal(err)
		}
		if !v.Full || v.MonthlyAllowance != 60 || v.MonthlyRemaining != 59 || v.ExtraCredits != 5 || v.Available != 64 || v.Reserved != 1 || len(v.Ledger) != 1 {
			t.Fatalf("%s: %+v", role, v)
		}
	}
	v, err := e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", ActiveSchoolID: school, Role: reqctx.RoleTeacher})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v, WalletView{Period: "2026-12", Available: 64}) {
		t.Fatalf("professor: %+v", v)
	}
	// virada de mês só na exibição: cota cheia, nada gravado
	e.clock.Set(time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC))
	v, _ = e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", ActiveSchoolID: school, Role: reqctx.RoleSchoolAdmin})
	if v.Period != "2027-01" || v.MonthlyRemaining != 60 || v.Available != 65 {
		t.Fatalf("mês novo na exibição: %+v", v)
	}
	if w := e.wallet(t, school); w.Period != "2026-12" {
		t.Fatalf("exibição gravou a renovação: %+v", w)
	}
	_, err = e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", Role: reqctx.RoleTeacher})
	kindOf(t, err, errs.Forbidden)
	_, err = e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", ActiveSchoolID: school, Role: reqctx.RolePlatformAdmin})
	kindOf(t, err, errs.Forbidden)
	_, err = e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", ActiveSchoolID: newID(), Role: reqctx.RoleTeacher})
	kindOf(t, err, errs.NotFound)
}

// AC-78: o backoffice concede extras, que entram no ledger e somam ao disponível.
func TestIntegrationGrantAndBackofficeWallet(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 10))
	v, err := e.svc.Grant(ctx, "ops-1", school, 20, "  piloto   de janeiro ")
	if err != nil {
		t.Fatal(err)
	}
	if v.ExtraCredits != 20 || v.Available != 30 {
		t.Fatalf("grant: %+v", v)
	}
	_, err = e.svc.Grant(ctx, "ops-1", school, 0, "motivo válido")
	kindOf(t, err, errs.Invalid)
	_, err = e.svc.Grant(ctx, "ops-1", school, 5, "x")
	kindOf(t, err, errs.Invalid)
	_, err = e.svc.Grant(ctx, "ops-1", newID(), 5, "motivo válido")
	kindOf(t, err, errs.NotFound)

	// custo do mês: só as chamadas do mês civil de Brasília
	calls := []time.Time{
		time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC),  // 00:00 de 1/12 em Brasília: entra
		time.Date(2026, 12, 1, 2, 59, 0, 0, time.UTC), // 23:59 de 30/11: fora
		time.Date(2027, 1, 1, 2, 59, 0, 0, time.UTC),  // 23:59 de 31/12: entra
		time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC),   // 00:00 de 1/1: fora
	}
	for i, at := range calls {
		if err := e.repo.InsertCall(ctx, store.CallRecord{SchoolID: school, Action: domain.ActionClarify, Model: "m", OK: true, CostMicroUSD: int64(1000 * (i + 1)), Priced: true, CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	bo, err := e.svc.BackofficeWallet(ctx, school)
	if err != nil {
		t.Fatal(err)
	}
	if bo.MonthCostMicroUSD != 4000 || bo.UnpricedCalls != 0 || len(bo.Ledger) != 1 || bo.Ledger[0].Kind != domain.LedgerGrant ||
		bo.Ledger[0].Reason != "piloto de janeiro" || bo.Ledger[0].UserID != "ops-1" || bo.Ledger[0].Credits != 20 {
		t.Fatalf("backoffice: %+v", bo)
	}
	_, err = e.svc.BackofficeWallet(ctx, newID())
	kindOf(t, err, errs.NotFound)
}

func TestMonthBounds(t *testing.T) {
	from, to := monthBounds(time.Date(2027, 1, 1, 2, 0, 0, 0, time.UTC)) // ainda 31/12 em Brasília
	if !from.Equal(time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)) || !to.Equal(time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("%v %v", from, to)
	}
}

// AC-63: reserva esquecida com débito é retirada; sem débito, devolvida.
func TestIntegrationSweep(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 60))
	e.reserve(t, school, "debited", domain.ActionGenerateLesson)
	e.reserve(t, school, "lost", domain.ActionGenerateAnnual)
	e.clock.Advance(e.svc.StaleAfter() - time.Second)
	e.reserve(t, school, "fresh", domain.ActionClarify)
	w := e.wallet(t, school)
	r := w.Reservations[0]
	if _, err := e.repo.InsertLedger(ctx, domain.DebitEntry(school, "u", r, "plan", e.clock.Now())); err != nil {
		t.Fatal(err)
	}
	if n, err := e.svc.Sweep(ctx); err != nil || n != 0 {
		t.Fatalf("antes do prazo: n=%d err=%v", n, err)
	}
	e.clock.Advance(time.Second)
	if n, err := e.svc.Sweep(ctx); err != nil || n != 0 {
		t.Fatalf("no limite exato ainda não é esquecida: n=%d err=%v", n, err)
	}
	e.clock.Advance(time.Millisecond)
	n, err := e.svc.Sweep(ctx)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	w = e.wallet(t, school)
	// 60 - 6 (debitado) - 1 (fresh, ainda reservado) = 53; os 7 do anual voltaram
	if w.MonthlyRemaining != 53 || len(w.Reservations) != 1 || w.Reservations[0].OperationID != "fresh" {
		t.Fatalf("carteira = %+v", w)
	}
	if n, err := e.svc.Sweep(ctx); err != nil || n != 0 {
		t.Fatalf("2ª rodada: n=%d err=%v", n, err)
	}
}

func TestStaleAfter(t *testing.T) {
	s := New(Deps{Timeout: 2 * time.Minute})
	if s.ActionDeadline() != 6*time.Minute || s.StaleAfter() != 12*time.Minute {
		t.Fatal(s.ActionDeadline(), s.StaleAfter())
	}
}

// failingLedger falha LedgerExists, como um banco instável.
type failingLedger struct{ *store.Repo }

func (failingLedger) LedgerExists(context.Context, string) (bool, error) {
	return false, errors.New("fora do ar")
}

func TestIntegrationSweepKeepsGoingOnError(t *testing.T) {
	var repo *store.Repo
	e := newEnv(t, func(d *Deps) { repo = d.Repo.(*store.Repo); d.Repo = failingLedger{repo} })
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 60))
	e.reserve(t, school, "a", domain.ActionClarify)
	e.reserve(t, school, "b", domain.ActionClarify)
	e.clock.Advance(e.svc.StaleAfter() + time.Millisecond)
	n, err := e.svc.Sweep(ctx)
	if err == nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if w := e.wallet(t, school); len(w.Reservations) != 2 {
		t.Fatalf("sem saber do débito não pode mexer: %+v", w)
	}
}

// BR-41: muitas escritas concorrentes na mesma carteira não perdem nenhuma.
func TestIntegrationUpdateWalletConcurrent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 0))
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.svc.Grant(ctx, "ops", school, 1, "concorrência"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if w := e.wallet(t, school); w.ExtraCredits != 10 {
		t.Fatalf("extras = %d", w.ExtraCredits)
	}
}

// staleRepo sempre perde o compare-and-set.
type staleRepo struct {
	*store.Repo
	saves int
}

func (r *staleRepo) SaveWallet(context.Context, domain.Wallet, int64) (domain.Wallet, error) {
	r.saves++
	return domain.Wallet{}, errs.NewConflict(store.MsgStale)
}

func TestIntegrationUpdateWalletGivesUp(t *testing.T) {
	var stale *staleRepo
	e := newEnv(t, func(d *Deps) { stale = &staleRepo{Repo: d.Repo.(*store.Repo)}; d.Repo = stale })
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 0))
	_, err := e.svc.Grant(ctx, "ops", school, 1, "motivo válido")
	kindOf(t, err, errs.Internal)
	if stale.saves != maxCASAttempts {
		t.Fatalf("tentativas = %d", stale.saves)
	}
}

func TestIntegrationSweeperStartStop(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 60))
	e.reserve(t, school, "lost", domain.ActionClarify)
	e.clock.Advance(e.svc.StaleAfter() + time.Millisecond)
	sw := NewSweeper(e.svc, time.Hour)
	sw.Stop() // parar antes de começar não trava
	sw.Start(ctx)
	sw.Start(ctx) // 2ª vez não abre outra rodada
	deadline := time.Now().Add(5 * time.Second)
	for len(e.wallet(t, school).Reservations) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("o varredor não rodou no boot")
		}
		time.Sleep(10 * time.Millisecond)
	}
	sw.Stop()
	sw.Stop()
	if NewSweeper(e.svc, 0).interval != SweepInterval {
		t.Fatal("intervalo padrão")
	}
}

// FR-59/FR-60: a escola vê os 50 movimentos mais recentes; o backoffice, 100.
func TestIntegrationLedgerLimits(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, schoolCreated(school, 10))
	for i := 0; i < 105; i++ {
		en := domain.GrantEntry(newID(), school, "ops", 1, "lote de teste", "2026-12", t0.Add(time.Duration(i)*time.Second))
		if _, err := e.repo.InsertLedger(ctx, en); err != nil {
			t.Fatal(err)
		}
	}
	v, err := e.svc.Wallet(ctx, reqctx.RequestContext{UserID: "u", ActiveSchoolID: school, Role: reqctx.RoleSchoolAdmin})
	if err != nil || len(v.Ledger) != 50 || !v.Ledger[0].CreatedAt.Equal(t0.Add(104*time.Second)) {
		t.Fatalf("escola: %d itens, err=%v", len(v.Ledger), err)
	}
	bo, err := e.svc.BackofficeWallet(ctx, school)
	if err != nil || len(bo.Ledger) != 100 {
		t.Fatalf("backoffice: %d itens, err=%v", len(bo.Ledger), err)
	}
}
