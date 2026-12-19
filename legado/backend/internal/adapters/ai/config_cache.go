package ai

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Pricer dá o custo de uma chamada pelo cadastro de preços (DIDAX-RF-001).
type Pricer interface {
	Cost(ctx context.Context, provider, model string, at time.Time, t usage.Tokens) (int64, bool)
}

// SetPricer liga o cadastro de preços. nil usa a tabela de lista do código
// (testes e CLI).
func (c *Engine) SetPricer(p Pricer) *Engine {
	c.pricer = p
	return c
}

func (c *Engine) cost(ctx context.Context, provider, model string, t usage.Tokens) (int64, bool) {
	if c.pricer != nil {
		return c.pricer.Cost(ctx, provider, model, time.Now(), t)
	}
	return usage.CostMicroUSD(model, t)
}

// refreshing guarda um valor carregado do banco por ttl. Falha ao recarregar
// mantém o último valor bom: configuração não derruba chamada de IA.
type refreshing[T any] struct {
	load   func(ctx context.Context) (T, error)
	ttl    time.Duration
	log    *slog.Logger
	name   string
	mu     sync.Mutex
	val    T
	loaded time.Time
	ok     bool
}

func (r *refreshing[T]) get() (T, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ok && time.Since(r.loaded) < r.ttl {
		return r.val, true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	v, err := r.load(ctx)
	if err != nil {
		if r.log != nil {
			r.log.Warn("ia: configuração não recarregada; segue a última", slog.String("config", r.name), slog.String("error", err.Error()))
		}
		// Tenta de novo só depois do ttl, para não martelar o banco fora do ar.
		r.loaded = time.Now()
		return r.val, r.ok
	}
	r.val, r.loaded, r.ok = v, time.Now(), true
	return v, true
}

// CachedRoutes é a RouteSource lida do banco, guardada por ttl.
type CachedRoutes struct{ c *refreshing[map[string]Route] }

// NewCachedRoutes monta a fonte de rotas.
func NewCachedRoutes(load func(ctx context.Context) (map[string]Route, error), ttl time.Duration, log *slog.Logger) *CachedRoutes {
	return &CachedRoutes{c: &refreshing[map[string]Route]{load: load, ttl: ttl, log: log, name: "rotas"}}
}

// RouteFor devolve a rota da tarefa.
func (r *CachedRoutes) RouteFor(_ context.Context, task string) (Route, bool) {
	m, ok := r.c.get()
	if !ok {
		return Route{}, false
	}
	rt, ok := m[task]
	return rt, ok
}

// CachedPricer é o Pricer lido do banco, guardado por ttl.
type CachedPricer struct{ c *refreshing[modelprice.Book] }

// NewCachedPricer monta o cadastro de preços em memória.
func NewCachedPricer(load func(ctx context.Context) ([]modelprice.Price, error), ttl time.Duration, log *slog.Logger) *CachedPricer {
	return &CachedPricer{c: &refreshing[modelprice.Book]{
		load: func(ctx context.Context) (modelprice.Book, error) {
			ps, err := load(ctx)
			if err != nil {
				return modelprice.Book{}, err
			}
			return modelprice.NewBook(ps), nil
		},
		ttl: ttl, log: log, name: "preços",
	}}
}

// Cost é o custo pelo preço em vigor no dia da chamada (horário de Brasília).
func (p *CachedPricer) Cost(_ context.Context, provider, model string, at time.Time, t usage.Tokens) (int64, bool) {
	b, ok := p.c.get()
	if !ok {
		return 0, false
	}
	return b.Cost(provider, model, usage.Day(at), t)
}
