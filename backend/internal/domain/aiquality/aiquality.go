// Package aiquality acompanha o que acontece com o conteúdo gerado pela IA
// (F2-10, PRD §11): se o professor aprovou (publicou), quanto editou antes de
// publicar e se a atividade foi usada pelos alunos.
//
// Na geração, o conteúdo vira uma lista de "unidades" (cada questão da
// avaliação; o texto e cada slide do material) e cada unidade, uma
// impressão (hash). Na primeira publicação, a mesma conta sobre o conteúdo
// atual diz quantas unidades mudaram, entraram ou saíram. Mudar a ordem não
// é edição. O texto em si não é guardado.
package aiquality

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

// Track é o acompanhamento de um conteúdo gerado.
type Track struct {
	// Feature é a funcionalidade de IA que gerou ("prova", "recuperacao",
	// "material"), a mesma do custo (domain/usage).
	Feature     string
	GeneratedAt time.Time
	// Units são as impressões das unidades geradas.
	Units []string
	// PublishedAt é a primeira publicação; nil enquanto não publicou.
	PublishedAt *time.Time
	// Changed são as unidades mudadas, acrescentadas ou tiradas até a
	// primeira publicação; Total, as unidades publicadas.
	Changed int
	Total   int
}

// New começa o acompanhamento na geração.
func New(feature string, units []string, now time.Time) *Track {
	return &Track{Feature: feature, GeneratedAt: now, Units: append([]string(nil), units...)}
}

// Published registra a primeira publicação com o conteúdo atual. Publicar
// de novo (depois de despublicar) não muda o registro.
func (t *Track) Published(units []string, now time.Time) {
	if t == nil || t.PublishedAt != nil {
		return
	}
	at := now
	t.PublishedAt = &at
	t.Changed = Diff(t.Units, units)
	t.Total = len(units)
}

// Edited diz se houve edição antes de publicar; nil se não publicou.
func (t *Track) Edited() *bool {
	if t == nil || t.PublishedAt == nil {
		return nil
	}
	e := t.Changed > 0
	return &e
}

// Clone copia o acompanhamento.
func (t *Track) Clone() *Track {
	if t == nil {
		return nil
	}
	c := *t
	c.Units = append([]string(nil), t.Units...)
	if t.PublishedAt != nil {
		p := *t.PublishedAt
		c.PublishedAt = &p
	}
	return &c
}

// Diff conta as unidades diferentes entre o gerado e o atual, sem olhar a
// ordem: o maior entre as que entraram (ou foram mudadas) e as que saíram.
// Uma questão reescrita conta 1 (saiu a original, entrou a nova).
func Diff(generated, current []string) int {
	left := map[string]int{}
	for _, u := range generated {
		left[u]++
	}
	added := 0
	for _, u := range current {
		if left[u] > 0 {
			left[u]--
			continue
		}
		added++
	}
	removed := 0
	for _, n := range left {
		removed += n
	}
	if added > removed {
		return added
	}
	return removed
}

// Fingerprint é a impressão de uma unidade a partir dos seus campos.
func Fingerprint(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return hex.EncodeToString(h[:12])
}
