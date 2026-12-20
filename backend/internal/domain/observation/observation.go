// Package observation é a observação pedagógica sobre um aluno.
package observation

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// MaxText é o tamanho máximo do texto.
const MaxText = 2000

// Author é quem escreve a observação.
type Author struct {
	ID   string        `json:"id"`
	Name string        `json:"name"`
	Role identity.Role `json:"role"`
}

// Observation é o registro sobre um aluno numa turma.
type Observation struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"-"`
	ClassID    string    `json:"class_id"`
	StudentID  string    `json:"student_id"`
	AuthorID   string    `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// New cria a observação validada.
func New(id, tenantID, classID, studentID string, author Author, text string, now time.Time) (*Observation, error) {
	item := &Observation{
		ID: id, TenantID: tenantID, ClassID: strings.TrimSpace(classID), StudentID: strings.TrimSpace(studentID),
		AuthorID: author.ID, AuthorName: author.Name, CreatedAt: now, UpdatedAt: now,
	}
	if item.ClassID == "" || item.StudentID == "" {
		return nil, errors.New("turma e aluno são obrigatórios")
	}
	if err := item.set(text); err != nil {
		return nil, err
	}
	return item, nil
}

// Edit troca o texto.
func (o *Observation) Edit(text string, now time.Time) error {
	if err := o.set(text); err != nil {
		return err
	}
	o.UpdatedAt = now
	return nil
}

func (o *Observation) set(text string) error {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return errors.New("escreva a observação")
	case utf8.RuneCountInString(text) > MaxText:
		return errors.New("a observação passa de 2.000 caracteres")
	}
	o.Text = text
	return nil
}
