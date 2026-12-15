package events

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/sys"
)

// memStore é um outbox em memória para os testes.
type memStore struct {
	mu        sync.Mutex
	events    []PendingEvent
	published map[string]time.Time
	reasons   map[string]string
	failPend  error
	failMark  error
}

func newMemStore(evs ...PendingEvent) *memStore {
	return &memStore{events: evs, published: map[string]time.Time{}, reasons: map[string]string{}}
}

func (m *memStore) Pending(_ context.Context, limit int) ([]PendingEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failPend != nil {
		return nil, m.failPend
	}
	var out []PendingEvent
	for _, e := range m.events {
		if _, ok := m.published[e.EventID]; !ok && len(out) < limit {
			out = append(out, e)
		}
	}
	return out, nil
}

func (m *memStore) MarkPublished(_ context.Context, ev PendingEvent, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failMark != nil {
		return m.failMark
	}
	m.published[ev.EventID] = at
	return nil
}

func (m *memStore) MarkFailed(_ context.Context, ev PendingEvent, _ time.Time, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.events {
		if m.events[i].EventID == ev.EventID {
			m.events[i].Attempts++
		}
	}
	m.reasons[ev.EventID] = reason
	return nil
}

func (m *memStore) attempts(id string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.events {
		if e.EventID == id {
			return e.Attempts
		}
	}
	return -1
}

func (m *memStore) isPublished(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.published[id]
	return ok
}

type created struct {
	SchoolID string `json:"schoolId"`
}

var topicCreated = Topic[created]{Name: "SchoolCreated"}

func pending(id, school string) PendingEvent {
	p, _ := json.Marshal(created{SchoolID: school})
	return PendingEvent{EventID: id, Type: "SchoolCreated", Payload: p, OwnerID: school}
}

// AC-42 no despachante: falha deixa pendente, nova rodada entrega, entrega dupla tolerada.
func TestDispatcherRetriesUntilDelivered(t *testing.T) {
	quietLogs(t)
	bus := newBus()
	var billingCalls, walletCalls atomic.Int32
	billingDown := atomic.Bool{}
	billingDown.Store(true)
	effects := map[string]int{} // efeito idempotente: uma assinatura por escola
	Subscribe(bus, topicCreated, "billing.provision", func(_ context.Context, ev Envelope[created]) error {
		billingCalls.Add(1)
		if billingDown.Load() {
			return errors.New("mongo do billing fora")
		}
		effects[ev.Payload.SchoolID] = 1
		return nil
	})
	Subscribe(bus, topicCreated, "ai.wallet", func(context.Context, Envelope[created]) error {
		walletCalls.Add(1)
		return nil
	})
	store := newMemStore(pending("e1", "s1"))
	d := NewDispatcher(bus, sys.NewFixedClock(t0), time.Hour, store)

	res, err := d.RunOnce(context.Background())
	if err != nil || res.Failed != 1 || res.Published != 0 || store.isPublished("e1") || store.attempts("e1") != 1 {
		t.Fatalf("1ª rodada: %+v %v (tentativas %d)", res, err, store.attempts("e1"))
	}
	if !strings.Contains(store.reasons["e1"], "mongo do billing fora") {
		t.Fatalf("motivo não registrado: %q", store.reasons["e1"])
	}

	billingDown.Store(false)
	res, err = d.RunOnce(context.Background())
	if err != nil || res.Published != 1 || !store.isPublished("e1") || effects["s1"] != 1 {
		t.Fatalf("2ª rodada: %+v %v", res, err)
	}
	// O bus não repete para quem já teve sucesso: a carteira rodou uma vez só.
	if walletCalls.Load() != 1 || billingCalls.Load() != 2 {
		t.Fatalf("chamadas: carteira %d (quero 1), billing %d (quero 2)", walletCalls.Load(), billingCalls.Load())
	}
	if res, _ := d.RunOnce(context.Background()); res.Published != 0 {
		t.Fatal("evento publicado não pode sair de novo")
	}
}

// Depois de reiniciar, o bus esquece o que entregou: o assinante idempotente absorve.
func TestDispatcherAfterRestartRedelivers(t *testing.T) {
	quietLogs(t)
	store := newMemStore(pending("e1", "s1"))
	subs := map[string]int{}
	for range 2 { // dois "processos" sobre o mesmo outbox, com o evento ainda pendente
		bus := newBus()
		Subscribe(bus, topicCreated, "billing.provision", func(_ context.Context, ev Envelope[created]) error {
			subs[ev.Payload.SchoolID] = 1 // upsert por escola: entrega repetida não duplica
			return nil
		})
		d := NewDispatcher(bus, sys.NewFixedClock(t0), time.Hour, store)
		store.mu.Lock()
		delete(store.published, "e1")
		store.mu.Unlock()
		if _, err := d.RunOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if len(subs) != 1 {
		t.Fatalf("efeitos: %v", subs)
	}
}

func TestDispatcherStoreErrors(t *testing.T) {
	quietLogs(t)
	bus := newBus()
	broken := newMemStore()
	broken.failPend = errors.New("sem conexão")
	ok := newMemStore(pending("e2", "s2"))
	d := NewDispatcher(bus, sys.NewFixedClock(t0), time.Hour, broken, ok)
	res, err := d.RunOnce(context.Background())
	if err == nil || res.Published != 1 || !ok.isPublished("e2") {
		t.Fatalf("um outbox quebrado não pode parar os outros: %+v %v", res, err)
	}
	markFails := newMemStore(pending("e3", "s3"))
	markFails.failMark = errors.New("falha ao marcar")
	d = NewDispatcher(bus, sys.NewFixedClock(t0), time.Hour, markFails)
	if res, err := d.RunOnce(context.Background()); err == nil || res.Published != 0 {
		t.Fatalf("falha ao marcar deveria aparecer: %+v %v", res, err)
	}
}

// O payload chega íntegro ao assinante tipado.
func TestDispatcherPayloadIntact(t *testing.T) {
	bus := newBus()
	var got Envelope[created]
	Subscribe(bus, topicCreated, "x", func(_ context.Context, ev Envelope[created]) error { got = ev; return nil })
	d := NewDispatcher(bus, sys.NewFixedClock(t0), time.Hour, newMemStore(pending("e9", "escola-9")))
	if _, err := d.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got.EventID != "e9" || got.Type != "SchoolCreated" || got.Payload.SchoolID != "escola-9" {
		t.Fatalf("envelope: %+v", got)
	}
}

// Motivo longo é cortado; a falha vira log de erro a partir da 10ª tentativa.
func TestDispatcherFailureLogging(t *testing.T) {
	logs := quietLogs(t)
	bus := newBus()
	bus.Subscribe("SchoolCreated", "falha", func(context.Context, RawEnvelope) error { return errors.New(strings.Repeat("x", 2000)) })
	ev := pending("e1", "s1")
	ev.Attempts = 9
	store := newMemStore(ev)
	d := NewDispatcher(bus, sys.NewFixedClock(t0), time.Hour, store)
	_, _ = d.RunOnce(context.Background())
	if len(store.reasons["e1"]) != maxReasonLength {
		t.Fatalf("motivo com %d caracteres", len(store.reasons["e1"]))
	}
	if !strings.Contains(logs.String(), `"level":"ERROR"`) || !strings.Contains(logs.String(), `"attempts":10`) {
		t.Fatalf("10ª tentativa deveria ser log de erro: %s", logs.String())
	}
}

// Start roda já e a cada intervalo; Stop espera e é idempotente.
func TestDispatcherStartStop(t *testing.T) {
	quietLogs(t)
	bus := newBus()
	var calls atomic.Int32
	bus.Subscribe("SchoolCreated", "conta", func(context.Context, RawEnvelope) error { calls.Add(1); return nil })
	store := newMemStore(pending("e1", "s1"))
	d := NewDispatcher(bus, sys.NewFixedClock(t0), 20*time.Millisecond, store)
	d.Start(context.Background())
	d.Start(context.Background()) // segunda chamada não cria outro laço
	deadline := time.Now().Add(2 * time.Second)
	for !store.isPublished("e1") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !store.isPublished("e1") {
		t.Fatal("a primeira rodada não publicou")
	}
	// Evento novo aparece depois: o próximo tique o pega.
	store.mu.Lock()
	store.events = append(store.events, pending("e2", "s2"))
	store.mu.Unlock()
	for !store.isPublished("e2") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !store.isPublished("e2") {
		t.Fatal("o intervalo não rodou")
	}
	d.Stop()
	d.Stop()
	before := calls.Load()
	store.mu.Lock()
	store.events = append(store.events, pending("e3", "s3"))
	store.mu.Unlock()
	time.Sleep(60 * time.Millisecond)
	if calls.Load() != before {
		t.Fatal("o despachante continuou depois do Stop")
	}
}

// O fim do contexto também para o laço.
func TestDispatcherStopsWithContext(t *testing.T) {
	quietLogs(t)
	d := NewDispatcher(newBus(), sys.NewFixedClock(t0), time.Hour, newMemStore())
	ctx, cancel := context.WithCancel(context.Background())
	d.Start(ctx)
	cancel()
	select {
	case <-d.done:
	case <-time.After(time.Second):
		t.Fatal("o laço não parou com o contexto")
	}
	d.Stop()
	if NewDispatcher(newBus(), sys.NewFixedClock(t0), 0).interval != DefaultOutboxInterval {
		t.Fatal("intervalo padrão")
	}
}
