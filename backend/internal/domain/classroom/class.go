// Package classroom descreve a turma da escola e o vínculo do professor.
package classroom

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const maxNameLen = 120

// Status é a situação da turma.
type Status string

const (
	StatusActive   Status = "active"
	StatusEnded    Status = "ended"
	StatusArchived Status = "archived"
)

// Assignment liga um professor a uma disciplina da turma.
type Assignment struct {
	TeacherID string
	Subject   string
}

// Class é a turma da escola. O professor entra por vínculo e disciplina.
type Class struct {
	ID           string
	TenantID     string
	Name         string
	Grade        string
	Status       Status
	Teachers     []Assignment
	Coordinators []string
	SchoolYear   int
	PromotedFrom string
	PromotedTo   string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// New cria uma turma ativa no ano letivo do instante.
func New(id, tenantID, name, grade string, now time.Time) (*Class, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("nome da turma é obrigatório")
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return nil, errors.New("nome da turma muito longo")
	}
	if tenantID == "" {
		return nil, errors.New("turma precisa da escola")
	}
	return &Class{
		ID: id, TenantID: tenantID, Name: name, Grade: strings.TrimSpace(grade),
		Status: StatusActive, Teachers: []Assignment{}, Coordinators: []string{},
		SchoolYear: now.Year(), CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Rename altera nome e série.
func (c *Class) Rename(name, grade string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("nome da turma é obrigatório")
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return errors.New("nome da turma muito longo")
	}
	c.Name = name
	c.Grade = strings.TrimSpace(grade)
	c.UpdatedAt = now
	return nil
}

// Assign vincula o professor à disciplina. Uma disciplina tem um professor.
func (c *Class) Assign(teacherID, subject string, now time.Time) error {
	teacherID, subject = strings.TrimSpace(teacherID), strings.TrimSpace(subject)
	if teacherID == "" {
		return errors.New("informe o professor")
	}
	if subject == "" {
		return errors.New("informe a disciplina")
	}
	for _, item := range c.Teachers {
		if sameSubject(item.Subject, subject) {
			return errors.New("esta disciplina já tem professor nesta turma")
		}
	}
	c.Teachers = append(c.Teachers, Assignment{TeacherID: teacherID, Subject: subject})
	c.UpdatedAt = now
	return nil
}

// Unassign tira a disciplina da turma.
func (c *Class) Unassign(subject string, now time.Time) error {
	for i, item := range c.Teachers {
		if sameSubject(item.Subject, subject) {
			c.Teachers = append(c.Teachers[:i], c.Teachers[i+1:]...)
			c.UpdatedAt = now
			return nil
		}
	}
	return errors.New("disciplina não encontrada nesta turma")
}

// HasTeacher diz se o professor dá alguma disciplina na turma.
func (c *Class) HasTeacher(userID string) bool {
	for _, item := range c.Teachers {
		if item.TeacherID == userID {
			return true
		}
	}
	return false
}

// Teaches diz se o professor dá a disciplina na turma.
func (c *Class) Teaches(userID, subject string) bool {
	for _, item := range c.Teachers {
		if item.TeacherID == userID && sameSubject(item.Subject, subject) {
			return true
		}
	}
	return false
}

// HasCoordinator diz se o coordenador está no recorte da turma.
func (c *Class) HasCoordinator(userID string) bool {
	for _, id := range c.Coordinators {
		if id == userID {
			return true
		}
	}
	return false
}

// IsActive diz se a turma está em andamento.
func (c *Class) IsActive() bool {
	return c != nil && (c.Status == "" || c.Status == StatusActive)
}

// SetStatus encerra, arquiva ou reabre a turma.
func (c *Class) SetStatus(next Status, now time.Time) error {
	switch next {
	case StatusActive, StatusEnded, StatusArchived:
	default:
		return errors.New("situação inválida")
	}
	if c.Status == next {
		return errors.New("a turma já está nessa situação")
	}
	c.Status = next
	c.UpdatedAt = now
	return nil
}

// EnsureActive recusa mudar turma encerrada ou arquivada.
func (c *Class) EnsureActive() error {
	if c.IsActive() {
		return nil
	}
	return errors.New("a turma está encerrada")
}

// Year devolve o ano letivo da turma.
func (c *Class) Year() int {
	if c.SchoolYear > 0 {
		return c.SchoolYear
	}
	return c.CreatedAt.Year()
}

func sameSubject(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
