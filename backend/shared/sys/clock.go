// Package sys reúne as dependências de sistema injetáveis (relógio e gerador de IDs),
// para que domínio e casos de uso sejam determinísticos em teste (SPEC-001 T-02).
package sys

import (
	"sync"
	"time"
)

// Clock fornece o instante atual.
type Clock interface {
	Now() time.Time
}

// SystemClock é o relógio real. Devolve UTC truncado em milissegundos, a precisão
// do BSON Date: assim um valor gravado e relido do Mongo é igual ao original.
type SystemClock struct{}

// Now devolve o instante atual em UTC, truncado em milissegundos.
func (SystemClock) Now() time.Time {
	return time.Now().UTC().Truncate(time.Millisecond)
}

// FixedClock é o relógio de teste: devolve sempre o mesmo instante até ser movido.
// Seguro para uso concorrente.
type FixedClock struct {
	mu sync.Mutex
	t  time.Time
}

// NewFixedClock cria um relógio parado em t (normalizado como em SystemClock).
func NewFixedClock(t time.Time) *FixedClock {
	return &FixedClock{t: normalize(t)}
}

// Now devolve o instante atual do relógio.
func (c *FixedClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// Set move o relógio para t.
func (c *FixedClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = normalize(t)
}

// Advance avança o relógio em d (d negativo recua).
func (c *FixedClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = normalize(c.t.Add(d))
}

func normalize(t time.Time) time.Time {
	return t.UTC().Truncate(time.Millisecond)
}
