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

// Allow registra a chamada e devolve false quando a cota estourou.
func (l *aiLimiter) Allow(key string) bool {
	if l == nil {
		return true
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
	q = q[i:]
	if len(q) >= l.max {
		l.hits[key] = q
		return false
	}
	l.hits[key] = append(q, now)
	return true
}
