package school

import (
	"errors"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// MaxTeacherLimit é o maior limite de professores que o backoffice grava.
const MaxTeacherLimit = 100_000

// TeacherLimitWarnPercent é a faixa do aviso à escola (SPEC-022 LP-03).
const TeacherLimitWarnPercent = 90

// SetTeacherLimit troca o limite de professores (LP-01). 0 = sem limite.
func (s *School) SetTeacherLimit(n int) error {
	if n < 0 || n > MaxTeacherLimit {
		return lessonplan.Invalid("o limite de professores deve ficar entre 0 (sem limite) e 100.000",
			lessonplan.FieldError{Field: "teacher_limit", Reason: "out_of_range"})
	}
	s.TeacherLimit = n
	return nil
}

// TeacherSeatsFree diz se cabem mais adding professores, com seats ocupados.
// Limite 0 = sem limite.
func (s School) TeacherSeatsFree(seats, adding int) bool {
	return s.TeacherLimit == 0 || seats+adding <= s.TeacherLimit
}

// TeacherLimitError é a escola sem vaga de professor (LP-04). A API responde
// 422 teacher_limit_reached.
type TeacherLimitError struct {
	Limit, Seats int
}

func (e *TeacherLimitError) Error() string {
	noun := "professores"
	if e.Limit == 1 {
		noun = "professor"
	}
	return fmt.Sprintf("A escola chegou ao limite de %d %s do plano (%d ocupados). Para aumentar, fale com o Didax.", e.Limit, noun, e.Seats)
}

// ErrTeacherLimit devolve o erro de limite atingido.
func ErrTeacherLimit(limit, seats int) error { return &TeacherLimitError{Limit: limit, Seats: seats} }

// IsTeacherLimit diz se o erro é o de limite de professores.
func IsTeacherLimit(err error) (*TeacherLimitError, bool) {
	var e *TeacherLimitError
	ok := errors.As(err, &e)
	return e, ok
}
