// Package dbstats soma, por requisição, o tempo e o volume das idas ao banco.
//
// Em produção a API e o Atlas ficam em regiões diferentes e cada ida custa
// ~180 ms: saber quantas idas uma rota faz, quanto tempo esperou o banco e
// quantos bytes vieram é o que separa "consulta demais", "dado demais" e
// "CPU demais". O resultado sai no cabeçalho Server-Timing e no log http.
package dbstats

import (
	"context"
	"sort"
	"sync"
	"time"
)

// Coll é o total de uma coleção numa requisição.
type Coll struct {
	Name  string
	Cmds  int
	Dur   time.Duration
	Bytes int64
}

// Stats é o total de uma requisição. Seguro para uso concorrente: consultas
// em paralelo somam no mesmo Stats.
type Stats struct {
	mu     sync.Mutex
	cmds   int
	dur    time.Duration
	bytes  int64
	byColl map[string]*Coll
}

type key struct{}

// With devolve um contexto que acumula as idas ao banco em s.
func With(ctx context.Context, s *Stats) context.Context {
	return context.WithValue(ctx, key{}, s)
}

// From devolve o Stats da requisição, ou nil fora de uma.
func From(ctx context.Context) *Stats {
	s, _ := ctx.Value(key{}).(*Stats)
	return s
}

// Add registra uma ida ao banco. coll vazia conta só no total.
func (s *Stats) Add(coll string, dur time.Duration, bytes int64) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cmds++
	s.dur += dur
	s.bytes += bytes
	if coll == "" {
		return
	}
	if s.byColl == nil {
		s.byColl = map[string]*Coll{}
	}
	c := s.byColl[coll]
	if c == nil {
		c = &Coll{Name: coll}
		s.byColl[coll] = c
	}
	c.Cmds++
	c.Dur += dur
	c.Bytes += bytes
}

// Totals devolve comandos, tempo somado no banco e bytes recebidos.
func (s *Stats) Totals() (cmds int, dur time.Duration, bytes int64) {
	if s == nil {
		return 0, 0, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cmds, s.dur, s.bytes
}

// Colls devolve as coleções da mais demorada para a menos.
func (s *Stats) Colls() []Coll {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Coll, 0, len(s.byColl))
	for _, c := range s.byColl {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dur != out[j].Dur {
			return out[i].Dur > out[j].Dur
		}
		return out[i].Name < out[j].Name
	})
	return out
}
