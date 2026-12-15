package app

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/billing/internal/domain"
	"github.com/tonnarruda/didax/backend/services/billing/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newID() string { return bson.NewObjectID().Hex() }

// flakyRepo falha as primeiras n criações, como um banco fora do ar.
type flakyRepo struct {
	*store.Repo
	mu   sync.Mutex
	fail int
}

func (r *flakyRepo) CreateIfAbsent(ctx context.Context, s domain.Subscription) (bool, error) {
	r.mu.Lock()
	if r.fail > 0 {
		r.fail--
		r.mu.Unlock()
		return false, errors.New("billing fora do ar")
	}
	r.mu.Unlock()
	return r.Repo.CreateIfAbsent(ctx, s)
}

// memOutbox é o outbox da escola visto pelo despachante (a escola real é testada
// no school-service; aqui importa o lado do billing).
type memOutbox struct {
	mu      sync.Mutex
	pending map[string]events.PendingEvent
}

func (m *memOutbox) add(ev events.PendingEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pending[ev.EventID] = ev
}

func (m *memOutbox) Pending(context.Context, int) ([]events.PendingEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []events.PendingEvent
	for _, ev := range m.pending {
		out = append(out, ev)
	}
	return out, nil
}

func (m *memOutbox) MarkPublished(_ context.Context, ev events.PendingEvent, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.pending, ev.EventID)
	return nil
}

func (m *memOutbox) MarkFailed(_ context.Context, ev events.PendingEvent, _ time.Time, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ev.Attempts++
	m.pending[ev.EventID] = ev
	return nil
}

type env struct {
	svc   *Service
	repo  *flakyRepo
	db    *mongo.Database
	bus   *events.MemoryBus
	clock *sys.FixedClock
	mu    sync.Mutex
	got   []api.SubscriptionUpdated
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db := mongotest.Database(t)
	r := store.New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := sys.NewFixedClock(t0)
	e := &env{repo: &flakyRepo{Repo: r}, db: db, clock: clock}
	e.wire()
	return e
}

// wire monta bus e serviço do zero, como num reinício do processo.
func (e *env) wire() {
	e.bus = events.NewMemoryBus(e.clock)
	e.svc = New(e.repo, e.bus, e.clock, sys.ObjectIDGen{})
	e.svc.Subscribe(e.bus)
	events.Subscribe(e.bus, api.TopicSubscriptionUpdated, "school.test", func(_ context.Context, ev events.Envelope[api.SubscriptionUpdated]) error {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.got = append(e.got, ev.Payload)
		return nil
	})
}

func (e *env) count(t *testing.T) int64 {
	t.Helper()
	n, err := e.db.Collection(store.CollSubscriptions).CountDocuments(context.Background(), bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func schoolCreated(t *testing.T, schoolID string, seats int, plan string) events.PendingEvent {
	t.Helper()
	p, err := json.Marshal(schoolapi.SchoolCreated{SchoolID: schoolID, SchoolName: "Escola", CreatedByUserID: "ops", InitialAcademicYear: 2026, TeacherSeats: seats, PlanCode: plan})
	if err != nil {
		t.Fatal(err)
	}
	return events.PendingEvent{EventID: newID(), Type: schoolapi.TopicSchoolCreated.Name, Payload: p, OwnerID: schoolID}
}

// AC-42: o assinante falha; a nova rodada cria; a reentrega depois de reiniciar não cria outra.
func TestIntegrationAC42(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	outbox := &memOutbox{pending: map[string]events.PendingEvent{}}
	ev := schoolCreated(t, school, 10, "")
	outbox.add(ev)
	e.repo.fail = 1

	d := events.NewDispatcher(e.bus, e.clock, time.Hour, outbox)
	if res, err := d.RunOnce(ctx); err != nil || res.Failed != 1 || e.count(t) != 0 {
		t.Fatalf("1ª rodada: %+v %v, %d assinaturas", res, err, e.count(t))
	}
	if res, err := d.RunOnce(ctx); err != nil || res.Published != 1 {
		t.Fatalf("2ª rodada: %+v %v", res, err)
	}
	sub, err := e.svc.GetSubscription(ctx, school)
	if err != nil || sub.TeacherSeats != 10 || sub.Status != api.StatusActive || sub.PlanCode != api.DefaultPlanCode || sub.UpdatedBy != "ops" {
		t.Fatalf("assinatura = %+v %v", sub, err)
	}

	// Reinício: o bus esquece o que entregou e o evento volta (marcação perdida).
	e.wire()
	outbox.add(ev)
	d = events.NewDispatcher(e.bus, e.clock, time.Hour, outbox)
	if res, err := d.RunOnce(ctx); err != nil || res.Published != 1 {
		t.Fatalf("reentrega: %+v %v", res, err)
	}
	if e.count(t) != 1 {
		t.Fatalf("%d assinaturas depois da reentrega", e.count(t))
	}
	// Reentrega com payload diferente (ex.: corrigido à mão) não muda a primeira.
	if err := e.svc.HandleSchoolCreated(ctx, events.Envelope[schoolapi.SchoolCreated]{EventID: "x", Payload: schoolapi.SchoolCreated{SchoolID: school, TeacherSeats: 99}}); err != nil {
		t.Fatal(err)
	}
	if again, _ := e.svc.GetSubscription(ctx, school); again != sub {
		t.Fatalf("mudou: %+v", again)
	}
}

// FR-48: plano do evento; payload inválido deixa o evento pendente.
func TestIntegrationHandleSchoolCreated(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	handle := func(p schoolapi.SchoolCreated) error {
		return e.svc.HandleSchoolCreated(ctx, events.Envelope[schoolapi.SchoolCreated]{EventID: newID(), Payload: p})
	}
	if err := handle(schoolapi.SchoolCreated{SchoolID: school, TeacherSeats: 3, PlanCode: "PRO"}); err != nil {
		t.Fatal(err)
	}
	if sub, _ := e.svc.GetSubscription(ctx, school); sub.PlanCode != "PRO" || sub.TeacherSeats != 3 || !sub.CurrentPeriodStart.Equal(t0) {
		t.Fatalf("= %+v", sub)
	}
	if err := handle(schoolapi.SchoolCreated{SchoolID: newID(), TeacherSeats: -1}); !errs.Is(err, errs.Invalid) {
		t.Fatalf("vagas negativas: %v", err)
	}
	if err := handle(schoolapi.SchoolCreated{SchoolID: "x"}); !errs.Is(err, errs.Invalid) {
		t.Fatalf("schoolId mal formado: %v", err)
	}
	if e.count(t) != 1 {
		t.Fatalf("%d assinaturas", e.count(t))
	}
}

// FR-49, AC-54 (lado do billing): o PATCH publica SubscriptionUpdated; sem mudança, nada.
func TestIntegrationUpdateSubscription(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	_ = e.svc.HandleSchoolCreated(ctx, events.Envelope[schoolapi.SchoolCreated]{Payload: schoolapi.SchoolCreated{SchoolID: school, TeacherSeats: 10}})
	ptr := func(s string) *string { return &s }

	e.clock.Advance(time.Hour)
	sub, err := e.svc.UpdateSubscription(ctx, "ops2", school, domain.SubscriptionChange{Status: ptr(api.StatusSuspended)})
	if err != nil || sub.Status != api.StatusSuspended || sub.UpdatedBy != "ops2" || !sub.UpdatedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("= %+v %v", sub, err)
	}
	if stored, _ := e.svc.GetSubscription(ctx, school); stored != sub {
		t.Fatalf("gravado = %+v", stored)
	}
	seats := 3
	if _, err := e.svc.UpdateSubscription(ctx, "ops2", school, domain.SubscriptionChange{Status: ptr(api.StatusActive), TeacherSeats: &seats}); err != nil {
		t.Fatal(err)
	}
	// Sem mudança: não grava nem publica.
	if _, err := e.svc.UpdateSubscription(ctx, "outro", school, domain.SubscriptionChange{Status: ptr(api.StatusActive)}); err != nil {
		t.Fatal(err)
	}
	want := []api.SubscriptionUpdated{
		{SchoolID: school, PlanCode: api.DefaultPlanCode, Status: api.StatusSuspended, TeacherSeats: 10},
		{SchoolID: school, PlanCode: api.DefaultPlanCode, Status: api.StatusActive, TeacherSeats: 3},
	}
	if !reflect.DeepEqual(e.got, want) {
		t.Fatalf("eventos = %+v", e.got)
	}
	if stored, _ := e.svc.GetSubscription(ctx, school); stored.UpdatedBy != "ops2" {
		t.Fatalf("PATCH sem mudança regravou: %+v", stored)
	}

	_, err = e.svc.UpdateSubscription(ctx, "ops", school, domain.SubscriptionChange{Status: ptr("TRIALING")})
	if !errs.Is(err, errs.Invalid) {
		t.Fatal(err)
	}
	_, err = e.svc.UpdateSubscription(ctx, "ops", newID(), domain.SubscriptionChange{Status: ptr(api.StatusActive)})
	if !errs.Is(err, errs.NotFound) {
		t.Fatalf("sem assinatura: %v", err)
	}
	// Sem bus: altera sem publicar.
	e.svc.bus = nil
	if _, err := e.svc.UpdateSubscription(ctx, "ops", school, domain.SubscriptionChange{Status: ptr(api.StatusCanceled)}); err != nil || len(e.got) != 2 {
		t.Fatal(err, len(e.got))
	}
}

// FR-50: BillingClient.
func TestIntegrationBillingClient(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a, b, none := newID(), newID(), newID()
	var client api.BillingClient = e.svc
	for _, s := range []string{a, b} {
		_ = e.svc.HandleSchoolCreated(ctx, events.Envelope[schoolapi.SchoolCreated]{Payload: schoolapi.SchoolCreated{SchoolID: s, TeacherSeats: 5}})
	}
	ptr := func(s string) *string { return &s }
	_, _ = e.svc.UpdateSubscription(ctx, "ops", b, domain.SubscriptionChange{Status: ptr(api.StatusPastDue)})

	if got, err := client.TeacherSeats(ctx, a); err != nil || got != (api.TeacherSeats{Total: 5, Status: api.StatusActive}) {
		t.Fatal(got, err)
	}
	if _, err := client.TeacherSeats(ctx, none); !errs.Is(err, errs.NotFound) {
		t.Fatal(err)
	}
	subs, err := client.GetSubscriptions(ctx, []string{a, b, none})
	if err != nil || len(subs) != 2 || subs[b].Status != api.StatusPastDue || subs[a] != (api.Subscription{SchoolID: a, PlanCode: api.DefaultPlanCode, Status: api.StatusActive, TeacherSeats: 5}) {
		t.Fatal(subs, err)
	}
	if _, err := client.GetSubscriptions(ctx, make([]string, api.MaxBatchIDs+1)); !errs.Is(err, errs.Invalid) {
		t.Fatal(err)
	}
	for school, want := range map[string]bool{a: true, b: false, none: false} {
		if ok, err := client.CanConsumeAi(ctx, school); err != nil || ok != want {
			t.Errorf("CanConsumeAi(%s) = %v %v", school, ok, err)
		}
	}
}

// FR-52, FR-54: CheckSeatEntry com a assinatura atual; sem assinatura = ACTIVE com zero vagas.
func TestIntegrationCheckSeatEntry(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school, none := newID(), newID()
	_ = e.svc.HandleSchoolCreated(ctx, events.Envelope[schoolapi.SchoolCreated]{Payload: schoolapi.SchoolCreated{SchoolID: school, TeacherSeats: 2}})
	teacher := func(used int) api.SeatEntry {
		return api.SeatEntry{Kind: api.SeatEntryInvite, AsTeacher: true, UsedSeats: used}
	}
	if err := e.svc.CheckSeatEntry(ctx, school, teacher(1)); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.CheckSeatEntry(ctx, school, teacher(2)); !errs.Is(err, errs.PaymentRequired) {
		t.Fatal(err)
	}
	// Escola cujo SchoolCreated ainda não chegou: coordenador entra, professor não.
	if err := e.svc.CheckSeatEntry(ctx, none, api.SeatEntry{Kind: api.SeatEntryInvite}); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.CheckSeatEntry(ctx, none, teacher(0)); !errs.Is(err, errs.PaymentRequired) {
		t.Fatal(err)
	}
	ptr := func(s string) *string { return &s }
	_, _ = e.svc.UpdateSubscription(ctx, "ops", school, domain.SubscriptionChange{Status: ptr(api.StatusSuspended)})
	err := e.svc.CheckSeatEntry(ctx, school, api.SeatEntry{Kind: api.SeatEntryReactivate})
	if pe, ok := errs.As(err); !ok || pe.Kind != errs.PaymentRequired || pe.Message != domain.MsgBlocked {
		t.Fatal(err)
	}
	if err := e.svc.CheckSeatEntry(ctx, school, api.SeatEntry{Kind: "OUTRO"}); !errs.Is(err, errs.Internal) {
		t.Fatalf("tipo desconhecido: %v", err)
	}
	if err := e.svc.CheckSeatEntry(ctx, "x", api.SeatEntry{Kind: api.SeatEntryInvite}); err != nil {
		t.Fatalf("ID mal formado conta como sem assinatura: %v", err)
	}
}

// SPEC-004 FR-62: a cota negociada vem do SchoolCreated, sai no SubscriptionUpdated e no client.
func TestIntegrationAIMonthlyCredits(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	school := newID()
	if err := e.svc.HandleSchoolCreated(ctx, events.Envelope[schoolapi.SchoolCreated]{Payload: schoolapi.SchoolCreated{SchoolID: school, TeacherSeats: 10, AIMonthlyCredits: 600}}); err != nil {
		t.Fatal(err)
	}
	if sub, _ := e.svc.GetSubscription(ctx, school); sub.AIMonthlyCredits != 600 {
		t.Fatalf("= %+v", sub)
	}
	credits := 720
	if _, err := e.svc.UpdateSubscription(ctx, "ops", school, domain.SubscriptionChange{AIMonthlyCredits: &credits}); err != nil {
		t.Fatal(err)
	}
	if len(e.got) != 1 || e.got[0].AIMonthlyCredits != 720 || e.got[0].TeacherSeats != 10 {
		t.Fatalf("evento = %+v", e.got)
	}
	subs, _ := e.svc.GetSubscriptions(ctx, []string{school})
	if subs[school].AIMonthlyCredits != 720 {
		t.Fatalf("client = %+v", subs)
	}
}
