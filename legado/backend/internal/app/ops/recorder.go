// Package ops registra as falhas da API e monta a visão de saúde do
// backoffice (F0-07), no lugar de uma ferramenta externa como o Sentry.
package ops

import (
	"context"
	"log/slog"
	"slices"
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

	// Contagem dos 4xx, somada em memória e gravada a cada every.
	clients ports.ClientErrorStore
	cmu     sync.Mutex
	counts  map[string]*ops.ClientErrorBucket
}

// maxBuckets limita a contagem em memória entre duas gravações. As rotas são
// os padrões do roteador (não os caminhos), então o normal fica bem abaixo.
const maxBuckets = 2000

// maxSchoolsPerBucket limita as escolas guardadas por balde.
const maxSchoolsPerBucket = 50

// NewRecorder liga o gravador; Close descarrega a fila.
func NewRecorder(store ports.OpsStore, log *slog.Logger) *Recorder {
	r := &Recorder{store: store, log: log, queue: make(chan ops.ErrorEvent, 256), done: make(chan struct{}), every: 2 * time.Second, batch: 50,
		counts: map[string]*ops.ClientErrorBucket{}}
	r.clients, _ = store.(ports.ClientErrorStore)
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

// CountClientError soma uma resposta 4xx sem bloquear nem tocar no banco.
func (r *Recorder) CountClientError(e ops.ClientError) {
	if r == nil || r.clients == nil {
		return
	}
	b := ops.ClientErrorBucket{Minute: e.At.UTC().Truncate(time.Minute), Method: e.Method, Route: e.Route, Status: e.Status, Code: e.Code}
	key := b.Key()
	r.cmu.Lock()
	defer r.cmu.Unlock()
	cur := r.counts[key]
	if cur == nil {
		if len(r.counts) >= maxBuckets {
			r.dropped.Add(1)
			return
		}
		cur = &b
		r.counts[key] = cur
	}
	cur.Count++
	if e.At.After(cur.LastAt) {
		cur.LastAt = e.At.UTC()
	}
	if e.TenantID != "" && len(cur.Schools) < maxSchoolsPerBucket && !slices.Contains(cur.Schools, e.TenantID) {
		cur.Schools = append(cur.Schools, e.TenantID)
	}
}

// flushCounts grava a contagem dos 4xx acumulada.
func (r *Recorder) flushCounts() {
	if r.clients == nil {
		return
	}
	r.cmu.Lock()
	if len(r.counts) == 0 {
		r.cmu.Unlock()
		return
	}
	pending := make([]ops.ClientErrorBucket, 0, len(r.counts))
	for _, b := range r.counts {
		pending = append(pending, *b)
	}
	r.counts = map[string]*ops.ClientErrorBucket{}
	r.cmu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.clients.AddClientErrors(ctx, pending); err != nil {
		lost := 0
		for _, b := range pending {
			lost += b.Count
		}
		r.dropped.Add(int64(lost))
		if r.log != nil {
			r.log.Error("observabilidade: falha ao gravar a contagem de 4xx", slog.Int("respostas", lost), slog.String("error", err.Error()))
		}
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
				r.flushCounts()
				return
			}
			pending = append(pending, e)
			if len(pending) >= r.batch {
				flush()
			}
		case <-tick.C:
			flush()
			r.flushCounts()
		}
	}
}
