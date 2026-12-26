package literacy

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Conferência por amostragem (PRD FL-001 §6.1): a coordenação confere 10% das
// leituras aprovadas de cada turma, no mínimo uma. O sorteio guarda a semente e
// o universo, então dá para refazê-lo e chegar às mesmas leituras.

// SamplePercent é a parte de cada turma sorteada, arredondada para cima.
const SamplePercent = 10

// SampleAudioWindow é até quando a gravação serve para conferência: o áudio é
// apagado em 90 dias, e a folga dá tempo de ouvir depois do sorteio.
const SampleAudioWindow = 80 * 24 * time.Hour

// PublishedReading é o que o sorteio precisa de uma leitura aprovada.
type PublishedReading struct {
	ID, ClassID string
	PublishedAt time.Time
	SubmittedAt time.Time
	HasAudio    bool // false: aluno anonimizado
	Checks      []SampleCheck
}

// Published resume a leitura aprovada para o sorteio.
func (t *ReadingAttempt) Published() PublishedReading {
	p := PublishedReading{ID: t.ID, ClassID: t.ClassID, PublishedAt: *t.PublishedAt, Checks: slices.Clone(t.Checks)}
	if t.SubmittedAt != nil {
		p.SubmittedAt = *t.SubmittedAt
	}
	p.HasAudio = slices.ContainsFunc(t.Parts, func(r ReadingPartResult) bool { return r.AudioKey != "" })
	return p
}

// SampleEntry é uma leitura no universo do sorteio. A mesma leitura aprovada
// de novo (depois de nova análise) é outra entrada.
type SampleEntry struct {
	AttemptID   string
	PublishedAt time.Time
}

func (e SampleEntry) key() string {
	return e.AttemptID + "|" + e.PublishedAt.UTC().Format("20060102150405.000")
}

// SampleClass é o sorteio de uma turma.
type SampleClass struct {
	ClassID  string
	Universe []SampleEntry
	Chosen   []string
}

// ReadingDraw é um sorteio, que não muda depois de gravado.
type ReadingDraw struct {
	ID       string
	TenantID string
	Number   int
	At       time.Time
	By       string
	Seed     string
	Percent  int
	Classes  []SampleClass
}

// SampleCheck é a conferência de uma leitura sorteada.
type SampleCheck struct {
	DrawID string
	At     time.Time
	By     string
	OK     bool // false: devolvida ao professor
	Note   string
}

// SampleSize é o tamanho da amostra: percent de n para cima, no mínimo uma.
func SampleSize(n, percent int) int { return min(n, max(1, (n*percent+99)/100)) }

// pickSample ordena pelo resumo da semente com o ID e fica com as primeiras: a
// ordem de entrada não influi e ninguém prevê o resultado sem a semente.
func pickSample(seed string, universe []SampleEntry, percent int) []string {
	type ranked struct{ id, rank string }
	list := make([]ranked, len(universe))
	for i, e := range universe {
		h := sha256.Sum256([]byte(seed + "|" + e.AttemptID))
		list[i] = ranked{e.AttemptID, hex.EncodeToString(h[:])}
	}
	slices.SortFunc(list, func(a, b ranked) int { return cmp.Compare(a.rank, b.rank) })
	out := []string{}
	for _, r := range list[:SampleSize(len(list), percent)] {
		out = append(out, r.id)
	}
	return out
}

// Reproduces refaz o sorteio e diz se ele dá as mesmas leituras.
func (d *ReadingDraw) Reproduces() bool {
	for _, c := range d.Classes {
		if !slices.Equal(pickSample(d.Seed, c.Universe, d.Percent), c.Chosen) {
			return false
		}
	}
	return true
}

// Size conta as leituras do universo e as sorteadas.
func (d *ReadingDraw) Size() (universe, chosen int) {
	for _, c := range d.Classes {
		universe, chosen = universe+len(c.Universe), chosen+len(c.Chosen)
	}
	return universe, chosen
}

// lastCheck é a conferência mais recente do sorteio.
func lastCheck(checks []SampleCheck, drawID string) *SampleCheck {
	for i := len(checks) - 1; i >= 0; i-- {
		if checks[i].DrawID == drawID {
			return &checks[i]
		}
	}
	return nil
}

// SampleCandidates junta por turma as leituras aprovadas que ainda não passaram
// por sorteio. Ficam de fora a sorteada que segue em conferência e a que a
// coordenação já conferiu depois desta aprovação. expired conta as
// que ninguém sorteou enquanto havia áudio para ouvir.
func SampleCandidates(published []PublishedReading, draws []*ReadingDraw, now time.Time) (classes []SampleClass, expired int) {
	drawn, chosenIn := map[string]bool{}, map[string][]string{}
	for _, d := range draws {
		for _, c := range d.Classes {
			for _, e := range c.Universe {
				drawn[e.key()] = true
			}
			for _, id := range c.Chosen {
				chosenIn[id] = append(chosenIn[id], d.ID)
			}
		}
	}
	byClass := map[string][]SampleEntry{}
	for _, p := range published {
		e := SampleEntry{AttemptID: p.ID, PublishedAt: p.PublishedAt}
		open := slices.ContainsFunc(chosenIn[p.ID], func(drawID string) bool {
			c := lastCheck(p.Checks, drawID)
			return c == nil || !c.OK
		})
		checked := slices.ContainsFunc(p.Checks, func(c SampleCheck) bool { return c.OK && !c.At.Before(p.PublishedAt) })
		if drawn[e.key()] || open || checked {
			continue
		}
		if !p.HasAudio || now.Sub(p.SubmittedAt) > SampleAudioWindow {
			expired++
		} else {
			byClass[p.ClassID] = append(byClass[p.ClassID], e)
		}
	}
	out := []SampleClass{}
	for id, entries := range byClass {
		slices.SortFunc(entries, func(a, b SampleEntry) int { return cmp.Compare(a.AttemptID, b.AttemptID) })
		out = append(out, SampleClass{ClassID: id, Universe: entries})
	}
	slices.SortFunc(out, func(a, b SampleClass) int { return cmp.Compare(a.ClassID, b.ClassID) })
	return out, expired
}

// NewReadingDraw sorteia em cada turma.
func NewReadingDraw(id, tenantID string, number int, by, seed string, classes []SampleClass, now time.Time) (*ReadingDraw, error) {
	if len(classes) == 0 {
		return nil, lessonplan.Conflict("não há leitura aprovada nova para sortear")
	}
	d := &ReadingDraw{ID: id, TenantID: tenantID, Number: number, At: now, By: by, Seed: seed, Percent: SamplePercent}
	for _, c := range classes {
		c.Chosen = pickSample(seed, c.Universe, d.Percent)
		d.Classes = append(d.Classes, c)
	}
	return d, nil
}

// SampleState é a situação de uma leitura sorteada.
type SampleState string

const (
	SamplePending  SampleState = "pendente"      // espera a coordenação
	SampleReturned SampleState = "com_professor" // devolvida ou fora do ar: espera nova aprovação
	SampleDone     SampleState = "conferida"
	SampleDropped  SampleState = "retirada" // rejeitada pelo professor: não há resultado a conferir
)

// SampleState diz em que pé está a leitura no sorteio. A devolvida volta à
// coordenação quando o professor aprova de novo.
func (t *ReadingAttempt) SampleState(drawID string) SampleState {
	if c := lastCheck(t.Checks, drawID); c != nil && c.OK {
		return SampleDone
	}
	switch t.Status {
	case ReadingPublished:
		return SamplePending
	case ReadingRejected:
		return SampleDropped
	}
	return SampleReturned
}

// CheckSample registra a conferência. A coordenação não muda a medida: se
// discorda, devolve com o motivo e o resultado sai do aluno até nova aprovação.
func (t *ReadingAttempt) CheckSample(drawID string, ok bool, by, note string, now time.Time) error {
	if t.SampleState(drawID) != SamplePending {
		return lessonplan.Conflict("esta leitura não está esperando conferência")
	}
	if d := t.lastDecision(); d != nil && d.By == by {
		return lessonplan.Forbidden("quem aprovou a leitura não pode conferi-la")
	}
	note = strings.TrimSpace(note)
	if !ok && note == "" {
		return lessonplan.Invalid("diga o que o professor precisa rever", lessonplan.FieldError{Field: "note", Reason: "required"})
	}
	t.Checks = append(t.Checks, SampleCheck{DrawID: drawID, At: now, By: by, OK: ok, Note: note})
	t.UpdatedAt = now
	if !ok {
		t.decide(ReadingCompleted, by, returnedPrefix+note, now)
		t.PublishedAt, t.NeedsReview = nil, true
	}
	return nil
}

// ---------------------------------------------------- fila do professor ----

const returnedPrefix = "devolvida pela coordenação: "

// QueueReasons são os motivos para o professor olhar a leitura, sem repetição.
func (t *ReadingAttempt) QueueReasons() []string {
	out := []string{}
	add := func(s string) {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if d := t.lastDecision(); d != nil && d.After == string(ReadingCompleted) && strings.HasPrefix(d.Reason, returnedPrefix) {
		add(d.Reason)
	}
	if t.ProfileNeedsConfirm {
		add("confirme o perfil de leitor")
	}
	for _, p := range t.Parts {
		if p.Metrics != nil {
			for _, r := range p.Metrics.ReviewReasons {
				add(r)
			}
		}
	}
	return out
}

func (t *ReadingAttempt) lastDecision() *Adjustment {
	for i := len(t.Adjustments) - 1; i >= 0; i-- {
		if t.Adjustments[i].Field == "decisao" {
			return &t.Adjustments[i]
		}
	}
	return nil
}

// WaitingSince é desde quando a leitura espera a decisão: a medição mais
// recente, ou a reabertura ou devolução, se veio depois.
func (t *ReadingAttempt) WaitingSince() time.Time {
	at := t.CreatedAt
	if t.SubmittedAt != nil {
		at = *t.SubmittedAt
	}
	for _, p := range t.Parts {
		if p.Analysis != nil && p.Analysis.At.After(at) {
			at = p.Analysis.At
		}
	}
	if d := t.lastDecision(); d != nil && d.At.After(at) {
		at = d.At
	}
	return at
}
