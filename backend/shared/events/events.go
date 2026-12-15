// Package events é o EventBus da plataforma (SPEC-001 §4.2, RF-SH-02).
//
// Serviços publicam e assinam eventos só por aqui; os contratos (Topic e tipo do
// payload) ficam em specs/contracts/events e no pacote de contratos de cada spec.
//
// A implementação em memória converte o payload para JSON e de volta a cada
// entrega. Assim um assinante não altera o que o próximo recebe, e o contrato
// já é exercitado no formato que um transporte HTTP/fila usará no futuro.
package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Envelope é a forma de todo evento (PRD §5).
type Envelope[P any] struct {
	EventID    string    `json:"eventId"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurredAt"`
	Payload    P         `json:"payload"`
}

// RawEnvelope é o envelope com o payload ainda em JSON.
type RawEnvelope = Envelope[json.RawMessage]

// Handler processa um evento. Deve ser idempotente: o bus deduplica por
// (tipo, subscriber, eventId), mas um transporte futuro pode entregar mais de uma vez.
type Handler func(ctx context.Context, ev RawEnvelope) error

// Bus publica e entrega eventos.
type Bus interface {
	// Publish entrega o evento a todos os assinantes do tipo (BR-05..BR-07).
	Publish(ctx context.Context, eventType, eventID string, payload any) error
	// Subscribe registra h para eventType sob um nome estável, como
	// "billing.provision-trial". Nome repetido para o mesmo tipo entra em pânico (BR-08).
	Subscribe(eventType, subscriber string, h Handler)
}

// Topic liga o nome de um evento ao tipo do seu payload, para que publicar ou
// assinar com o payload errado seja erro de compilação.
type Topic[P any] struct {
	Name string
}

// Publish publica um evento tipado.
func Publish[P any](ctx context.Context, bus Bus, topic Topic[P], eventID string, payload P) error {
	return bus.Publish(ctx, topic.Name, eventID, payload)
}

// Subscribe assina um evento tipado. Payload que não decodifica em P vira erro
// do assinante, sem afetar os demais.
func Subscribe[P any](bus Bus, topic Topic[P], subscriber string, h func(ctx context.Context, ev Envelope[P]) error) {
	bus.Subscribe(topic.Name, subscriber, func(ctx context.Context, raw RawEnvelope) error {
		var payload P
		if err := json.Unmarshal(raw.Payload, &payload); err != nil {
			return fmt.Errorf("decodificar payload de %s: %w", raw.Type, err)
		}
		return h(ctx, Envelope[P]{
			EventID:    raw.EventID,
			Type:       raw.Type,
			OccurredAt: raw.OccurredAt,
			Payload:    payload,
		})
	})
}

// SubscriberError identifica qual assinante falhou.
type SubscriberError struct {
	EventType  string
	EventID    string
	Subscriber string
	Err        error
}

func (e *SubscriberError) Error() string {
	return fmt.Sprintf("evento %s %s, assinante %s: %v", e.EventType, e.EventID, e.Subscriber, e.Err)
}

func (e *SubscriberError) Unwrap() error { return e.Err }

type subscription struct {
	name    string
	handler Handler
}

// deliveryKey inclui o tipo porque o mesmo nome de assinante pode existir em
// tipos diferentes (BR-08) e eventIds de tipos diferentes podem coincidir.
type deliveryKey struct {
	eventType  string
	subscriber string
	eventID    string
}

// MemoryBus é o Bus em memória.
//
// Limitações conhecidas (SPEC-001 §4.2): não sobrevive a reinício; o registro de
// entregas cresce sem limite durante a vida do processo; duas publicações
// simultâneas do mesmo eventId podem entregar duas vezes ao mesmo assinante.
type MemoryBus struct {
	clock sys.Clock

	mu        sync.Mutex
	subs      map[string][]subscription // por tipo, na ordem de inscrição
	delivered map[deliveryKey]bool
}

// NewMemoryBus cria um bus vazio. OccurredAt vem de clock.
func NewMemoryBus(clock sys.Clock) *MemoryBus {
	return &MemoryBus{
		clock:     clock,
		subs:      map[string][]subscription{},
		delivered: map[deliveryKey]bool{},
	}
}

// Subscribe implementa Bus.
func (b *MemoryBus) Subscribe(eventType, subscriber string, h Handler) {
	if eventType == "" || subscriber == "" || h == nil {
		panic("events: Subscribe exige eventType, subscriber e handler")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, s := range b.subs[eventType] {
		if s.name == subscriber {
			panic(fmt.Sprintf("events: assinante %q já inscrito em %q (BR-08)", subscriber, eventType))
		}
	}
	b.subs[eventType] = append(b.subs[eventType], subscription{name: subscriber, handler: h})
}

// Publish implementa Bus.
//
// Entrega síncrona, na ordem de inscrição (BR-05). Falha ou pânico de um
// assinante não impede os demais; o retorno junta as falhas (BR-06). Um
// assinante que já processou o mesmo (tipo, eventId) com sucesso não recebe de novo (BR-07).
func (b *MemoryBus) Publish(ctx context.Context, eventType, eventID string, payload any) error {
	if eventType == "" || eventID == "" {
		return errors.New("events: Publish exige eventType e eventID")
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("events: payload de %s não serializa em JSON: %w", eventType, err)
	}
	occurredAt := b.clock.Now()

	b.mu.Lock()
	subs := append([]subscription(nil), b.subs[eventType]...)
	b.mu.Unlock()

	var failures []error
	for _, s := range subs {
		key := deliveryKey{eventType: eventType, subscriber: s.name, eventID: eventID}
		b.mu.Lock()
		done := b.delivered[key]
		b.mu.Unlock()
		if done {
			continue
		}

		// Cada assinante recebe sua própria cópia do JSON.
		ev := RawEnvelope{
			EventID:    eventID,
			Type:       eventType,
			OccurredAt: occurredAt,
			Payload:    append(json.RawMessage(nil), data...),
		}
		if err := deliver(ctx, s.handler, ev); err != nil {
			serr := &SubscriberError{EventType: eventType, EventID: eventID, Subscriber: s.name, Err: err}
			slog.ErrorContext(ctx, "falha de assinante de evento",
				"event_type", eventType, "event_id", eventID, "subscriber", s.name, "err", err)
			failures = append(failures, serr)
			continue
		}

		b.mu.Lock()
		b.delivered[key] = true
		b.mu.Unlock()
	}
	return errors.Join(failures...)
}

// deliver chama o handler convertendo pânico em erro.
func deliver(ctx context.Context, h Handler, ev RawEnvelope) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("pânico no assinante: %v", r)
		}
	}()
	return h(ctx, ev)
}
