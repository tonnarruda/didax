package app

import (
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites de uso da main (BR-46): por processo, em memória.
const (
	UserLimit    = 60
	UserWindow   = time.Minute
	SchoolLimit  = 1000
	SchoolWindow = time.Hour
	// MsgRateLimited é a mensagem do 429.
	MsgRateLimited = "Muitas ações de IA em pouco tempo. Tente de novo em instantes."
)

// RateLimiter conta ações de IA em janelas fixas por usuário e por escola.
type RateLimiter struct {
	mu     sync.Mutex
	counts map[string]window
}

type window struct {
	start time.Time
	n     int
}

// NewRateLimiter cria o limitador.
func NewRateLimiter() *RateLimiter { return &RateLimiter{counts: map[string]window{}} }

// Allow conta uma ação e devolve 429 com Retry-After quando o usuário passou de
// 60 por minuto ou a escola de 1.000 por hora. A ação recusada não conta.
func (l *RateLimiter) Allow(userID, schoolID string, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	checks := []struct {
		key   string
		limit int
		size  time.Duration
	}{{"u:" + userID, UserLimit, UserWindow}, {"s:" + schoolID, SchoolLimit, SchoolWindow}}
	for _, c := range checks {
		w := l.counts[c.key]
		if now.Sub(w.start) >= c.size {
			w = window{start: now}
		}
		if w.n >= c.limit {
			return errs.NewRateLimited(MsgRateLimited, w.start.Add(c.size).Sub(now))
		}
	}
	for _, c := range checks {
		w := l.counts[c.key]
		if now.Sub(w.start) >= c.size {
			w = window{start: now}
		}
		w.n++
		l.counts[c.key] = w
	}
	return nil
}
