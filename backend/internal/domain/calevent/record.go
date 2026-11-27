package calevent

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Registro pós-aula (P3.1): depois de dar a aula, o professor diz como foi.
// O registro mora na própria aula (evento do calendário) e alimenta a
// geração da aula seguinte da sequência.

// Outcome é como a aula terminou.
type Outcome string

const (
	OutcomeComplete Outcome = "completa" // deu tudo o que estava planejado
	OutcomePartial  Outcome = "parcial"  // parte ficou para depois
	OutcomeNotGiven Outcome = "nao_dada" // a aula não aconteceu
)

func (o Outcome) Valid() bool {
	return o == OutcomeComplete || o == OutcomePartial || o == OutcomeNotGiven
}

// Label em português, para o prompt da IA e a tela.
func (o Outcome) Label() string {
	switch o {
	case OutcomeComplete:
		return "deu tudo o que estava planejado"
	case OutcomePartial:
		return "deu só parte do planejado"
	case OutcomeNotGiven:
		return "a aula não aconteceu"
	}
	return string(o)
}

const maxRecordText = 2000

// LessonRecord é o que o professor registrou sobre a aula.
type LessonRecord struct {
	Outcome Outcome `json:"outcome"`
	// Carryover é o que ficou para a próxima aula.
	Carryover  string    `json:"carryover,omitempty"`
	Notes      string    `json:"notes,omitempty"`
	RecordedBy string    `json:"recorded_by"`
	RecordedAt time.Time `json:"recorded_at"`
}

// SetRecord grava (ou substitui) o registro. Só depois de a aula começar:
// não se registra como foi uma aula que ainda não aconteceu.
func (e *Event) SetRecord(outcome Outcome, carryover, notes, by string, now time.Time) error {
	var fields []lessonplan.FieldError
	if !outcome.Valid() {
		fields = append(fields, lessonplan.FieldError{Field: "outcome", Reason: "invalid"})
	}
	carryover, notes = strings.TrimSpace(carryover), strings.TrimSpace(notes)
	if utf8.RuneCountInString(carryover) > maxRecordText {
		fields = append(fields, lessonplan.FieldError{Field: "carryover", Reason: "too_long"})
	}
	if utf8.RuneCountInString(notes) > maxRecordText {
		fields = append(fields, lessonplan.FieldError{Field: "notes", Reason: "too_long"})
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("registro da aula inválido", fields...)
	}
	if now.Before(e.StartsAt) {
		return lessonplan.Invalid("a aula ainda não aconteceu",
			lessonplan.FieldError{Field: "starts_at", Reason: "in_future"})
	}
	e.Record = &LessonRecord{Outcome: outcome, Carryover: carryover, Notes: notes, RecordedBy: by, RecordedAt: now}
	e.UpdatedAt = now
	return nil
}
