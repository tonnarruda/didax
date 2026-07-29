// Package sys expõe as dependências de sistema (relógio e gerador de IDs) como
// portas, para que os casos de uso sejam determinísticos em teste — ver
// specs/002-plano-aula/plan.md D10.
package sys

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// Clock devolve o instante atual. Sempre em UTC.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

// NewClock devolve o relógio do sistema.
func NewClock() Clock { return realClock{} }

// FixedClock é um relógio controlado, para testes.
type FixedClock struct{ T time.Time }

func (c *FixedClock) Now() time.Time { return c.T }

// Advance move o relógio para frente.
func (c *FixedClock) Advance(d time.Duration) { c.T = c.T.Add(d) }

// IDGen gera identificadores de entidade.
type IDGen interface {
	NewID(prefix string) string
}

type randIDs struct{}

// NewIDGen devolve um gerador baseado em crypto/rand.
func NewIDGen() IDGen { return randIDs{} }

func (randIDs) NewID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand só falha se o SO não tiver entropia — situação em que
		// não há nada sensato a fazer além de interromper.
		panic("sys: gerador de aleatoriedade indisponível: " + err.Error())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}

// SeqIDGen gera IDs sequenciais previsíveis, para testes.
type SeqIDGen struct{ n int }

func (g *SeqIDGen) NewID(prefix string) string {
	g.n++
	return prefix + "_" + itoa(g.n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
