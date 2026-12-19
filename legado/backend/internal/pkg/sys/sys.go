// Package sys expõe as dependências de sistema (relógio e gerador de IDs) como
// portas, para que os casos de uso sejam determinísticos em teste — ver
// specs/002-plano-aula/plan.md D10.
package sys

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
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
	NewUUID() string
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

func (randIDs) NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("sys: gerador de aleatoriedade indisponível: " + err.Error())
	}
	// UUID v4 (RFC 4122): versão e variante nos nibbles reservados.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	const hexdigits = "0123456789abcdef"
	out := make([]byte, 36)
	j := 0
	for i, c := range b {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out[j] = '-'
			j++
		}
		out[j] = hexdigits[c>>4]
		out[j+1] = hexdigits[c&0x0f]
		j += 2
	}
	return string(out)
}

// SeqIDGen gera IDs sequenciais previsíveis, para testes.
type SeqIDGen struct{ n int }

func (g *SeqIDGen) NewID(prefix string) string {
	g.n++
	return prefix + "_" + itoa(g.n)
}

func (g *SeqIDGen) NewUUID() string {
	g.n++
	return "00000000-0000-4000-8000-" + pad12(g.n)
}

func pad12(n int) string {
	s := itoa(n)
	if len(s) >= 12 {
		return s
	}
	return strings.Repeat("0", 12-len(s)) + s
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
