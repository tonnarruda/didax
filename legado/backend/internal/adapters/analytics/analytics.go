// Package analytics implementa a porta ports.Analytics.
//
// Track nunca devolve erro: telemetria não pode falhar uma operação de negócio
// (FR-36, plan.md D9).
package analytics

import (
	"context"
	"log/slog"
	"sync"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Logger emite eventos analíticos no log estruturado.
//
// É a implementação de partida. Quando houver um destino real (fila, Amplitude),
// ele substitui esta sem mudar nenhum caso de uso.
type Logger struct {
	log *slog.Logger
}

// NewLogger cria o emissor baseado em slog.
func NewLogger(log *slog.Logger) *Logger {
	if log == nil {
		log = slog.Default()
	}
	return &Logger{log: log}
}

// Track registra o evento.
func (l *Logger) Track(ctx context.Context, e ports.Event) {
	attrs := []any{
		slog.String("event", e.Name),
		slog.String("actor_id", e.ActorID),
		slog.String("tenant_id", e.TenantID),
	}
	if e.PlanID != "" {
		attrs = append(attrs, slog.String("plan_id", e.PlanID))
	}
	for k, v := range e.Props {
		attrs = append(attrs, slog.Any("prop."+k, v))
	}
	l.log.InfoContext(ctx, "analytics", attrs...)
}

// Recorder guarda os eventos em memória, para asserções em teste — FR-35.
type Recorder struct {
	mu     sync.Mutex
	Events []ports.Event
}

// NewRecorder cria um coletor vazio.
func NewRecorder() *Recorder { return &Recorder{} }

// Track guarda o evento.
func (r *Recorder) Track(_ context.Context, e ports.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Events = append(r.Events, e)
}

// Names devolve os nomes dos eventos na ordem em que ocorreram.
func (r *Recorder) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.Events))
	for _, e := range r.Events {
		out = append(out, e.Name)
	}
	return out
}

// Count conta quantas vezes um evento foi emitido.
func (r *Recorder) Count(name string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, e := range r.Events {
		if e.Name == name {
			n++
		}
	}
	return n
}

// Has informa se o evento foi emitido ao menos uma vez.
func (r *Recorder) Has(name string) bool { return r.Count(name) > 0 }

// Reset esvazia o coletor.
func (r *Recorder) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Events = nil
}
