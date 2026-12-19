// Package observation é a observação pedagógica sobre um aluno (F2-05, PRD
// §7.2): um registro do professor ou da coordenação sobre como o aluno está
// aprendendo. É dado sensível de criança e adolescente (LGPD art. 14): só os
// professores da turma e a coordenação acessam, todo acesso vai para o
// histórico da escola (sem o texto), e a anonimização (F4-03) apaga.
package observation

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// MaxText é o tamanho máximo do texto: uma observação é um registro curto,
// não um relatório.
const MaxText = 2000

// Observation é uma observação sobre um aluno numa turma.
type Observation struct {
	ID, TenantID         string
	ClassID, StudentID   string
	AuthorID, AuthorName string
	Text                 string
	// SkillCode liga a observação a uma habilidade BNCC do diagnóstico
	// (opcional).
	SkillCode            string
	CreatedAt, UpdatedAt time.Time
}

// New cria uma observação validada.
func New(id, tenantID, classID, studentID string, author lessonplan.Actor, text, skill string, now time.Time) (*Observation, error) {
	o := &Observation{ID: id, TenantID: tenantID, ClassID: strings.TrimSpace(classID), StudentID: strings.TrimSpace(studentID),
		AuthorID: author.UserID, AuthorName: author.Name, CreatedAt: now, UpdatedAt: now}
	if o.ClassID == "" || o.StudentID == "" {
		return nil, lessonplan.Invalid("turma e aluno são obrigatórios")
	}
	if err := o.set(text, skill); err != nil {
		return nil, err
	}
	return o, nil
}

// Edit troca o texto e a habilidade. Só o autor edita (o serviço confere).
func (o *Observation) Edit(text, skill string, now time.Time) error {
	if err := o.set(text, skill); err != nil {
		return err
	}
	o.UpdatedAt = now
	return nil
}

func (o *Observation) set(text, skill string) error {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return lessonplan.Invalid("escreva a observação", lessonplan.FieldError{Field: "text", Reason: "required"})
	case utf8.RuneCountInString(text) > MaxText:
		return lessonplan.Invalid("a observação passa de 2.000 caracteres", lessonplan.FieldError{Field: "text", Reason: "too_long"})
	}
	o.Text, o.SkillCode = text, strings.ToUpper(strings.TrimSpace(skill))
	return nil
}

// IsAuthor diz se o ator escreveu a observação.
func (o *Observation) IsAuthor(actor lessonplan.Actor) bool {
	return o != nil && actor.UserID != "" && o.AuthorID == actor.UserID
}
