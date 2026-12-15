package events

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Outbox (SPEC-003 BR-36): o evento é gravado junto com o agregado, na mesma escrita,
// e o Dispatcher o publica depois. Entrega pelo menos uma vez: assinante que falha
// deixa o evento pendente para a próxima rodada. Sem serviço de terceiros.

// PendingEvent é um evento gravado no outbox e ainda não publicado.
type PendingEvent struct {
	EventID  string
	Type     string
	Payload  json.RawMessage
	OwnerID  string // agregado que guarda o evento (ex.: _id da escola)
	Attempts int
}

// OutboxStore é a porta do outbox de um serviço.
type OutboxStore interface {
	// Pending devolve até limit eventos pendentes, mais antigos primeiro.
	Pending(ctx context.Context, limit int) ([]PendingEvent, error)
	// MarkPublished marca o evento como publicado.
	MarkPublished(ctx context.Context, ev PendingEvent, at time.Time) error
	// MarkFailed registra mais uma tentativa e o erro.
	MarkFailed(ctx context.Context, ev PendingEvent, at time.Time, reason string) error
}

// Padrões do despachante.
const (
	DefaultOutboxInterval = 30 * time.Second
	defaultOutboxBatch    = 100
	maxReasonLength       = 500
	loudAfterAttempts     = 10 // a partir daqui a falha vira log de erro
)

// Dispatcher publica os eventos pendentes dos outboxes no bus.
type Dispatcher struct {
	bus      Bus
	clock    sys.Clock
	interval time.Duration
	stores   []OutboxStore

	mu      sync.Mutex
	running bool
	stop    chan struct{}
	done    chan struct{}
}

// NewDispatcher cria o despachante. interval <= 0 usa DefaultOutboxInterval.
func NewDispatcher(bus Bus, clock sys.Clock, interval time.Duration, stores ...OutboxStore) *Dispatcher {
	if interval <= 0 {
		interval = DefaultOutboxInterval
	}
	return &Dispatcher{bus: bus, clock: clock, interval: interval, stores: stores}
}

// RunResult conta o que uma rodada fez.
type RunResult struct {
	Published int
	Failed    int
}

// RunOnce publica os pendentes de todos os outboxes. Um evento só é marcado como
// publicado quando todos os assinantes tiveram sucesso.
func (d *Dispatcher) RunOnce(ctx context.Context) (RunResult, error) {
	var res RunResult
	var errs []error
	for _, store := range d.stores {
		pending, err := store.Pending(ctx, defaultOutboxBatch)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, ev := range pending {
			pubErr := d.bus.Publish(ctx, ev.Type, ev.EventID, ev.Payload)
			now := d.clock.Now()
			if pubErr != nil {
				res.Failed++
				level := slog.LevelWarn
				if ev.Attempts+1 >= loudAfterAttempts {
					level = slog.LevelError
				}
				slog.Log(ctx, level, "outbox: falha ao publicar", "event_id", ev.EventID, "type", ev.Type,
					"owner_id", ev.OwnerID, "attempts", ev.Attempts+1, "err", pubErr)
				if err := store.MarkFailed(ctx, ev, now, truncate(pubErr.Error(), maxReasonLength)); err != nil {
					errs = append(errs, err)
				}
				continue
			}
			if err := store.MarkPublished(ctx, ev, now); err != nil {
				errs = append(errs, err)
				continue
			}
			res.Published++
		}
	}
	return res, errors.Join(errs...)
}

// Start roda uma rodada agora e depois a cada intervalo, até Stop ou o fim de ctx.
// Chamar Start com o despachante já rodando não faz nada.
func (d *Dispatcher) Start(ctx context.Context) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.running {
		return
	}
	d.running = true
	d.stop, d.done = make(chan struct{}), make(chan struct{})
	go d.loop(ctx, d.stop, d.done)
}

// Stop para o despachante e espera a rodada em andamento terminar. Idempotente.
func (d *Dispatcher) Stop() {
	d.mu.Lock()
	if !d.running {
		d.mu.Unlock()
		return
	}
	d.running = false
	stop, done := d.stop, d.done
	d.mu.Unlock()
	close(stop)
	<-done
}

func (d *Dispatcher) loop(ctx context.Context, stop, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		if _, err := d.RunOnce(ctx); err != nil {
			slog.ErrorContext(ctx, "outbox: rodada com erro", "err", err)
		}
		select {
		case <-stop:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
