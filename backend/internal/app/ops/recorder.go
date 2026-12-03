// Package ops registra as falhas da API e monta a visão de saúde do
// backoffice (F0-07), no lugar de uma ferramenta externa como o Sentry.
package ops

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/ops"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Recorder grava os eventos em segundo plano. Record nunca espera o banco:
// se a fila encher (banco lento ou fora do ar), o evento é descartado e
// contado, e a requisição segue. O log de erro continua sendo escrito.
type Recorder struct {
	store   ports.OpsStore
	log     *slog.Logger
	queue   chan ops.ErrorEvent
	dropped atomic.Int64
	done    chan struct{}
	once    sync.Once
	every   time.Duration
	batch   int
}

// NewRecorder liga o gravador; Close descarrega a fila.
func NewRecorder(store ports.OpsStore, log *slog.Logger) *Recorder {
	r := &Recorder{store: store, log: log, queue: make(chan ops.ErrorEvent, 256), done: make(chan struct{}), every: 2 * time.Second, batch: 50}
	go r.loop()
	return r
}

// Record enfileira o evento sem bloquear.
func (r *Recorder) Record(e ops.ErrorEvent) {
	if r == nil {
		return
	}
	select {
	case r.queue <- e:
	default:
		r.dropped.Add(1)
	}
}

// Dropped diz quantos eventos foram descartados com a fila cheia.
func (r *Recorder) Dropped() int64 {
	if r == nil {
		return 0
	}
	return r.dropped.Load()
}

// Close grava o que ainda está na fila e para o gravador.
func (r *Recorder) Close() {
	if r == nil {
		return
	}
	r.once.Do(func() {
		close(r.queue)
		<-r.done
	})
}

func (r *Recorder) loop() {
	defer close(r.done)
	tick := time.NewTicker(r.every)
	defer tick.Stop()
	var pending []ops.ErrorEvent
	flush := func() {
		if len(pending) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.store.InsertErrorEvents(ctx, pending); err != nil {
			r.dropped.Add(int64(len(pending)))
			if r.log != nil {
				r.log.Error("observabilidade: falha ao gravar eventos de erro", slog.Int("eventos", len(pending)), slog.String("error", err.Error()))
			}
		}
		pending = nil
	}
	for {
		select {
		case e, ok := <-r.queue:
			if !ok {
				flush()
				return
			}
			pending = append(pending, e)
			if len(pending) >= r.batch {
				flush()
			}
		case <-tick.C:
			flush()
		}
	}
}
