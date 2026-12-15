package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/sys"
)

type schoolCreated struct {
	SchoolID   string   `json:"schoolId"`
	SchoolName string   `json:"schoolName"`
	Tags       []string `json:"tags,omitempty"`
}

var topicSchoolCreated = Topic[schoolCreated]{Name: "SchoolCreated"}

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newBus() *MemoryBus { return NewMemoryBus(sys.NewFixedClock(t0)) }

func quietLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// AC-13: 2 assinantes, o 1º falha; o mesmo eventId publicado 2 vezes.
func TestAC13FailingSubscriberDoesNotBlockAndDedupe(t *testing.T) {
	logs := quietLogs(t)
	bus := newBus()
	var calls1, calls2 int
	bus.Subscribe("SchoolCreated", "billing.provision-trial", func(context.Context, RawEnvelope) error {
		calls1++
		return errors.New("banco fora")
	})
	bus.Subscribe("SchoolCreated", "ai.init-wallet", func(context.Context, RawEnvelope) error {
		calls2++
		return nil
	})

	for i := range 2 {
		err := bus.Publish(context.Background(), "SchoolCreated", "evt-1", schoolCreated{SchoolID: "s1"})
		if err == nil {
			t.Fatalf("publicação %d: quero erro do 1º assinante", i+1)
		}
		var serr *SubscriberError
		if !errors.As(err, &serr) || serr.Subscriber != "billing.provision-trial" || serr.EventID != "evt-1" {
			t.Fatalf("publicação %d: erro sem identificar o assinante: %v", i+1, err)
		}
	}
	if calls1 != 2 {
		t.Fatalf("assinante que falha executou %d vezes, quero 2", calls1)
	}
	if calls2 != 1 {
		t.Fatalf("assinante que teve sucesso executou %d vezes, quero 1", calls2)
	}
	if !strings.Contains(logs.String(), "billing.provision-trial") || !strings.Contains(logs.String(), "evt-1") {
		t.Fatalf("falha não foi logada com assinante e eventId: %s", logs.String())
	}
}

// BR-07: eventIds diferentes são entregues; dedupe é por assinante.
func TestDedupeIsPerSubscriberAndEventID(t *testing.T) {
	bus := newBus()
	var got []string
	bus.Subscribe("X", "a", func(_ context.Context, ev RawEnvelope) error { got = append(got, "a:"+ev.EventID); return nil })
	bus.Subscribe("Y", "a", func(_ context.Context, ev RawEnvelope) error { got = append(got, "a/Y:"+ev.EventID); return nil })

	ctx := context.Background()
	for _, p := range []struct{ typ, id string }{{"X", "1"}, {"X", "1"}, {"X", "2"}, {"Y", "1"}} {
		if err := bus.Publish(ctx, p.typ, p.id, nil); err != nil {
			t.Fatal(err)
		}
	}
	want := "a:1,a:2,a/Y:1"
	if strings.Join(got, ",") != want {
		t.Fatalf("entregas = %v, quero %s", got, want)
	}
}

// BR-05: entrega síncrona, na ordem de inscrição.
func TestDeliveryOrderAndSynchronous(t *testing.T) {
	bus := newBus()
	var order []string
	for _, name := range []string{"c", "a", "b"} {
		bus.Subscribe("X", name, func(context.Context, RawEnvelope) error {
			order = append(order, name)
			return nil
		})
	}
	if err := bus.Publish(context.Background(), "X", "1", nil); err != nil {
		t.Fatal(err)
	}
	// Síncrona: ao voltar de Publish, todos já rodaram.
	if strings.Join(order, "") != "cab" {
		t.Fatalf("ordem = %v, quero c,a,b", order)
	}
}

// BR-06: pânico vira erro do assinante e os demais continuam.
func TestPanicInSubscriberIsContained(t *testing.T) {
	quietLogs(t)
	bus := newBus()
	ran := false
	bus.Subscribe("X", "explode", func(context.Context, RawEnvelope) error { panic("boom") })
	bus.Subscribe("X", "segue", func(context.Context, RawEnvelope) error { ran = true; return nil })

	err := bus.Publish(context.Background(), "X", "1", nil)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("erro = %v, quero o pânico convertido", err)
	}
	if !ran {
		t.Fatal("assinante depois do pânico não rodou")
	}
}

// BR-06: várias falhas aparecem todas no retorno.
func TestAllFailuresJoined(t *testing.T) {
	quietLogs(t)
	bus := newBus()
	e1, e2 := errors.New("e1"), errors.New("e2")
	bus.Subscribe("X", "s1", func(context.Context, RawEnvelope) error { return e1 })
	bus.Subscribe("X", "s2", func(context.Context, RawEnvelope) error { return e2 })
	err := bus.Publish(context.Background(), "X", "1", nil)
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Fatalf("erro = %v, quero e1 e e2", err)
	}
}

// BR-08: assinante repetido no mesmo tipo é erro de composição.
func TestDuplicateSubscriberPanics(t *testing.T) {
	bus := newBus()
	h := func(context.Context, RawEnvelope) error { return nil }
	bus.Subscribe("X", "billing.provision-trial", h)
	bus.Subscribe("Y", "billing.provision-trial", h) // outro tipo: permitido

	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "BR-08") {
			t.Fatalf("recover = %v, quero pânico citando BR-08", r)
		}
	}()
	bus.Subscribe("X", "billing.provision-trial", h)
}

func TestSubscribeRejectsEmptyArguments(t *testing.T) {
	h := func(context.Context, RawEnvelope) error { return nil }
	cases := []struct {
		typ, name string
		h         Handler
	}{{"", "a", h}, {"X", "", h}, {"X", "a", nil}}
	for _, c := range cases {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Subscribe(%q, %q, nil=%v) deveria entrar em pânico", c.typ, c.name, c.h == nil)
				}
			}()
			newBus().Subscribe(c.typ, c.name, c.h)
		}()
	}
}

func TestPublishValidation(t *testing.T) {
	bus := newBus()
	if err := bus.Publish(context.Background(), "", "1", nil); err == nil {
		t.Error("eventType vazio deveria falhar")
	}
	if err := bus.Publish(context.Background(), "X", "", nil); err == nil {
		t.Error("eventID vazio deveria falhar")
	}
	if err := bus.Publish(context.Background(), "X", "1", map[string]any{"f": func() {}}); err == nil {
		t.Error("payload que não serializa deveria falhar")
	}
	if err := bus.Publish(context.Background(), "SemAssinante", "1", nil); err != nil {
		t.Errorf("tipo sem assinante: %v", err)
	}
}

// Envelope completo e tipado; OccurredAt vem do relógio injetado.
func TestTypedPublishAndSubscribe(t *testing.T) {
	bus := newBus()
	var got Envelope[schoolCreated]
	Subscribe(bus, topicSchoolCreated, "billing.provision-trial", func(_ context.Context, ev Envelope[schoolCreated]) error {
		got = ev
		return nil
	})
	err := Publish(context.Background(), bus, topicSchoolCreated, "evt-9", schoolCreated{SchoolID: "s1", SchoolName: "Escola Azul"})
	if err != nil {
		t.Fatal(err)
	}
	want := Envelope[schoolCreated]{EventID: "evt-9", Type: "SchoolCreated", OccurredAt: t0, Payload: schoolCreated{SchoolID: "s1", SchoolName: "Escola Azul"}}
	if got.EventID != want.EventID || got.Type != want.Type || !got.OccurredAt.Equal(want.OccurredAt) ||
		got.Payload.SchoolID != "s1" || got.Payload.SchoolName != "Escola Azul" {
		t.Fatalf("envelope = %+v, quero %+v", got, want)
	}
}

// O envelope serializa nos nomes do contrato do PRD §5.
func TestEnvelopeJSONShape(t *testing.T) {
	data, err := json.Marshal(Envelope[schoolCreated]{EventID: "e", Type: "T", OccurredAt: t0, Payload: schoolCreated{SchoolID: "s"}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"eventId":"e","type":"T","occurredAt":"2026-12-15T12:00:00Z","payload":{"schoolId":"s","schoolName":""}}`
	if string(data) != want {
		t.Fatalf("JSON = %s\nquero  %s", data, want)
	}
}

// Payload que não decodifica no tipo do assinante vira erro só dele.
func TestTypedSubscriberDecodeError(t *testing.T) {
	quietLogs(t)
	bus := newBus()
	Subscribe(bus, topicSchoolCreated, "tipado", func(context.Context, Envelope[schoolCreated]) error {
		t.Fatal("não deveria rodar com payload inválido")
		return nil
	})
	ran := false
	bus.Subscribe("SchoolCreated", "cru", func(context.Context, RawEnvelope) error { ran = true; return nil })

	err := bus.Publish(context.Background(), "SchoolCreated", "1", map[string]int{"schoolId": 7})
	if err == nil || !strings.Contains(err.Error(), "decodificar payload") {
		t.Fatalf("erro = %v", err)
	}
	if !ran {
		t.Fatal("o outro assinante deveria ter rodado")
	}
}

// Um assinante não altera o payload que o próximo recebe.
func TestSubscribersGetIsolatedPayloads(t *testing.T) {
	bus := newBus()
	Subscribe(bus, topicSchoolCreated, "muda", func(_ context.Context, ev Envelope[schoolCreated]) error {
		ev.Payload.Tags[0] = "alterado"
		return nil
	})
	var seen string
	Subscribe(bus, topicSchoolCreated, "le", func(_ context.Context, ev Envelope[schoolCreated]) error {
		seen = ev.Payload.Tags[0]
		return nil
	})
	original := schoolCreated{SchoolID: "s", Tags: []string{"original"}}
	if err := Publish(context.Background(), bus, topicSchoolCreated, "1", original); err != nil {
		t.Fatal(err)
	}
	if seen != "original" || original.Tags[0] != "original" {
		t.Fatalf("payload vazou entre assinantes: visto=%q original=%q", seen, original.Tags[0])
	}
}

// Assinante que publica outro evento não trava o bus.
func TestNestedPublishDoesNotDeadlock(t *testing.T) {
	bus := newBus()
	done := false
	bus.Subscribe("A", "encadeia", func(ctx context.Context, ev RawEnvelope) error {
		return bus.Publish(ctx, "B", ev.EventID+"-b", nil)
	})
	bus.Subscribe("B", "fim", func(context.Context, RawEnvelope) error { done = true; return nil })

	finished := make(chan error, 1)
	go func() { finished <- bus.Publish(context.Background(), "A", "1", nil) }()
	select {
	case err := <-finished:
		if err != nil || !done {
			t.Fatalf("err=%v done=%v", err, done)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock: Publish aninhado não terminou")
	}
}

// O ctx do publicador chega ao assinante.
func TestContextPropagates(t *testing.T) {
	type key struct{}
	bus := newBus()
	var got any
	bus.Subscribe("X", "a", func(ctx context.Context, _ RawEnvelope) error { got = ctx.Value(key{}); return nil })
	ctx := context.WithValue(context.Background(), key{}, "req-1")
	if err := bus.Publish(ctx, "X", "1", nil); err != nil {
		t.Fatal(err)
	}
	if got != "req-1" {
		t.Fatalf("ctx.Value = %v", got)
	}
}

// Uso concorrente com eventIds distintos: cada um entregue uma vez (rodar com -race).
func TestConcurrentPublishAndSubscribe(t *testing.T) {
	bus := newBus()
	var mu sync.Mutex
	count := map[string]int{}
	bus.Subscribe("X", "conta", func(_ context.Context, ev RawEnvelope) error {
		mu.Lock()
		defer mu.Unlock()
		count[ev.EventID]++
		return nil
	})
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = bus.Publish(context.Background(), "X", fmt.Sprintf("e%d", i), nil)
		}()
		go func() {
			defer wg.Done()
			bus.Subscribe("Z", fmt.Sprintf("z%d", i), func(context.Context, RawEnvelope) error { return nil })
		}()
	}
	wg.Wait()
	if len(count) != 50 {
		t.Fatalf("%d eventos entregues, quero 50", len(count))
	}
	for id, n := range count {
		if n != 1 {
			t.Fatalf("%s entregue %d vezes", id, n)
		}
	}
}
