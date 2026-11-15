package httpapi

import (
	"sync"
	"time"
)

// aiLimiter é uma janela deslizante por chave sub+tenant.
type aiLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newAILimiter(max int, window time.Duration) *aiLimiter {
	if max < 1 {
		max = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &aiLimiter{max: max, window: window, hits: map[string][]time.Time{}}
}

// Exceeded informa se a chave já atingiu o teto da janela, sem registrar nada.
// Usado no login, que só conta tentativas que falharam (Record).
func (l *aiLimiter) Exceeded(key string) bool {
	if l == nil {
		return false
	}
	cutoff := time.Now().Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, t := range l.hits[key] {
		if !t.Before(cutoff) {
			n++
		}
	}
	return n >= l.max
}

// Record registra uma ocorrência para a chave, descartando as que saíram da janela.
func (l *aiLimiter) Record(key string) {
	if l == nil {
		return
	}
	now := time.Now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	q := l.hits[key]
	i := 0
	for i < len(q) && q[i].Before(cutoff) {
		i++
	}
	l.hits[key] = append(q[i:], now)
}

// Allow registra a chamada e devolve false quando a cota estourou.
func (l *aiLimiter) Allow(key string) bool {
	if l == nil {
		return true
	}
	now := time.Now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.hits) > maxLimiterKeys {
		l.sweep(cutoff)
	}
	q := l.hits[key]
	i := 0
	for i < len(q) && q[i].Before(cutoff) {
		i++
	}
	q = q[i:]
	if len(q) >= l.max {
		l.hits[key] = q
		return false
	}
	l.hits[key] = append(q, now)
	return true
}

// maxLimiterKeys dispara a limpeza de chaves sem chamadas na janela. Chave por
// IP (rotas de convite) cresceria sem limite.
const maxLimiterKeys = 10000

func (l *aiLimiter) sweep(cutoff time.Time) {
	for k, q := range l.hits {
		if len(q) == 0 || q[len(q)-1].Before(cutoff) {
			delete(l.hits, k)
		}
	}
}
