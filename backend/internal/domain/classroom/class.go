package classroom

import (
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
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
	ID       string
	TenantID string
	OwnerID  string
	Name     string
	Grade    string
	Subject  string
	Students []Student
	// Weekdays são os dias da semana com aula (0=domingo … 6=sábado), em
	// ordem. Vazio: a turma ainda não informou a grade.
	Weekdays []int
	// StartTime é o horário de início da aula ("HH:MM"). Vazio: usa
	// DefaultStartTime.
	StartTime string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// DefaultStartTime é o horário usado quando a turma não informou o dela.
const DefaultStartTime = "07:30"

var hhmm = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// SetSchedule define a grade da turma: dias da semana e horário de início.
// Repetições são removidas e os dias ficam em ordem.
func (c *Class) SetSchedule(weekdays []int, startTime string, now time.Time) error {
	seen := map[int]bool{}
	days := make([]int, 0, len(weekdays))
	for _, d := range weekdays {
		if d < 0 || d > 6 {
			return lessonplan.Invalid("dia da semana inválido",
				lessonplan.FieldError{Field: "weekdays", Reason: "invalid"})
		}
		if !seen[d] {
			seen[d] = true
			days = append(days, d)
		}
	}
	sort.Ints(days)
	startTime = strings.TrimSpace(startTime)
	if startTime != "" && !hhmm.MatchString(startTime) {
		return lessonplan.Invalid("horário inválido: use HH:MM",
			lessonplan.FieldError{Field: "start_time", Reason: "invalid"})
	}
	c.Weekdays = days
	c.StartTime = startTime
	c.UpdatedAt = now
	return nil
}

// LessonStart devolve o horário de início efetivo ("HH:MM").
func (c *Class) LessonStart() string {
	if c.StartTime == "" {
		return DefaultStartTime
	}
	return c.StartTime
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

// CanManage indica se o ator pode alterar a turma: o professor dono ou a
// administração da escola (matriz em domain/access), no mesmo tenant.
func (c *Class) CanManage(actor lessonplan.Actor) bool {
	return c != nil && c.TenantID == actor.TenantID && access.AllowsOn(actor, access.Class, access.Manage, c.OwnerID)
}

// CanView indica se o ator pode ver a turma (dono, coordenador/admin ou aluno matriculado).
func (c *Class) CanView(actor lessonplan.Actor) bool {
	if c == nil || c.TenantID != actor.TenantID {
		return false
	}
	if access.AllowsOn(actor, access.Class, access.View, c.OwnerID) {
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
