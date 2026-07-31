package classroom

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const (
	maxNameLen  = 120
	maxEmailLen = 254
)

// Student é um aluno cadastrado manualmente pelo professor na turma.
type Student struct {
	ID        string
	Name      string
	Email     string
	CreatedAt time.Time
}

// Class é uma turma do professor.
type Class struct {
	ID        string
	TenantID  string
	OwnerID   string
	Name      string
	Grade     string
	Subject   string
	Students  []Student
	CreatedAt time.Time
	UpdatedAt time.Time
}

// New cria uma turma validando o nome.
func New(id, tenantID, ownerID, name, grade, subject string, now time.Time) (*Class, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, lessonplan.Invalid("nome da turma é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return nil, lessonplan.Invalid("nome da turma muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	c := &Class{
		ID:        id,
		TenantID:  tenantID,
		OwnerID:   ownerID,
		Name:      name,
		Grade:     strings.TrimSpace(grade),
		Subject:   strings.TrimSpace(subject),
		Students:  []Student{},
		CreatedAt: now,
		UpdatedAt: now,
	}
	return c, nil
}

// CanManage indica se o ator pode alterar a turma (dono no mesmo tenant).
func (c *Class) CanManage(actor lessonplan.Actor) bool {
	return c != nil && c.TenantID == actor.TenantID && c.OwnerID == actor.UserID
}

// CanView indica se o ator pode ver a turma (dono, coordenador/admin ou aluno matriculado).
func (c *Class) CanView(actor lessonplan.Actor) bool {
	if c == nil || c.TenantID != actor.TenantID {
		return false
	}
	if lessonplan.CanViewTenant(actor) {
		return true
	}
	if c.OwnerID == actor.UserID {
		return true
	}
	if lessonplan.IsStudent(actor) && c.HasStudent(actor.UserID) {
		return true
	}
	return false
}

// HasStudent informa se o aluno está matriculado na turma.
func (c *Class) HasStudent(userID string) bool {
	if c == nil {
		return false
	}
	for _, s := range c.Students {
		if s.ID == userID {
			return true
		}
	}
	return false
}

// Rename altera o nome e metadados da turma.
func (c *Class) Rename(name, grade, subject string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return lessonplan.Invalid("nome da turma é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return lessonplan.Invalid("nome da turma muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	c.Name = name
	c.Grade = strings.TrimSpace(grade)
	c.Subject = strings.TrimSpace(subject)
	c.UpdatedAt = now
	return nil
}

// AddStudent inclui um aluno manualmente.
func (c *Class) AddStudent(id, name, email string, now time.Time) (Student, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(strings.ToLower(email))
	if name == "" {
		return Student{}, lessonplan.Invalid("nome do aluno é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return Student{}, lessonplan.Invalid("nome do aluno muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	if utf8.RuneCountInString(email) > maxEmailLen {
		return Student{}, lessonplan.Invalid("e-mail muito longo",
			lessonplan.FieldError{Field: "email", Reason: "too_long"})
	}
	if email != "" && !strings.Contains(email, "@") {
		return Student{}, lessonplan.Invalid("e-mail inválido",
			lessonplan.FieldError{Field: "email", Reason: "invalid"})
	}
	for _, s := range c.Students {
		if email != "" && s.Email != "" && s.Email == email {
			return Student{}, lessonplan.Conflict("já existe um aluno com este e-mail nesta turma")
		}
	}
	st := Student{ID: id, Name: name, Email: email, CreatedAt: now}
	c.Students = append(c.Students, st)
	c.UpdatedAt = now
	return st, nil
}

// RemoveStudent remove um aluno pelo ID.
func (c *Class) RemoveStudent(studentID string, now time.Time) error {
	for i, s := range c.Students {
		if s.ID == studentID {
			c.Students = append(c.Students[:i], c.Students[i+1:]...)
			c.UpdatedAt = now
			return nil
		}
	}
	return lessonplan.NotFound("aluno não encontrado nesta turma")
}
