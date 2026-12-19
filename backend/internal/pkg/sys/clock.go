// Package sys reúne relógio e geração de identificador.
package sys

import "time"

// Clock devolve o instante atual.
type Clock interface {
	Now() time.Time
}

// RealClock usa o relógio do sistema.
type RealClock struct{}

// Now devolve o instante atual.
func (RealClock) Now() time.Time { return time.Now() }
