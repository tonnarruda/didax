// Package intervention é a intervenção pedagógica da escola.
package intervention

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Status é a situação da intervenção.
type Status string

const (
	// StatusActive é intervenção em andamento.
	StatusActive Status = "active"
	// StatusDone é intervenção concluída.
	StatusDone Status = "done"
	// StatusCanceled é intervenção cancelada.
	StatusCanceled Status = "canceled"
)

const (
	maxTitle  = 120
	maxNotes  = 2000
	maxSkills = 3
)

// Intervention é o acompanhamento de alunos em dificuldade.
type Intervention struct {
	ID            string
	TenantID      string
	ClassID       string
	Subject       string
	Title         string
	SkillCodes    []string
	StudentIDs    []string
	ActivityIDs   []string
	Notes         string
	ResponsibleID string
	CreatedBy     string
	Status        Status
	ClosedAt      *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// New cria a intervenção em andamento.
func New(id, tenantID, classID, subject, title string, skills, students []string, createdBy string, now time.Time) (*Intervention, error) {
	item := &Intervention{
		ID: id, TenantID: tenantID, ClassID: strings.TrimSpace(classID), Subject: strings.TrimSpace(subject),
		Title: strings.TrimSpace(title), SkillCodes: clean(skills), StudentIDs: clean(students),
		ActivityIDs: []string{}, ResponsibleID: createdBy, CreatedBy: createdBy,
		Status: StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	if item.Title == "" {
		item.Title = "Intervenção"
	}
	if err := item.validate(); err != nil {
		return nil, err
	}
	return item, nil
}

// SetStatus altera a situação.
func (i *Intervention) SetStatus(status Status, now time.Time) error {
	if status != StatusActive && status != StatusDone && status != StatusCanceled {
		return errors.New("situação inválida")
	}
	i.Status = status
	i.UpdatedAt = now
	if status == StatusActive {
		i.ClosedAt = nil
		return nil
	}
	at := now
	i.ClosedAt = &at
	return nil
}

// LinkActivity liga uma avaliação.
func (i *Intervention) LinkActivity(assessmentID string, now time.Time) error {
	assessmentID = strings.TrimSpace(assessmentID)
	if assessmentID == "" {
		return errors.New("informe a atividade")
	}
	for _, id := range i.ActivityIDs {
		if id == assessmentID {
			return nil
		}
	}
	i.ActivityIDs = append(i.ActivityIDs, assessmentID)
	i.UpdatedAt = now
	return nil
}

// UnlinkActivity tira a avaliação.
func (i *Intervention) UnlinkActivity(assessmentID string, now time.Time) {
	out := i.ActivityIDs[:0]
	for _, id := range i.ActivityIDs {
		if id != assessmentID {
			out = append(out, id)
		}
	}
	i.ActivityIDs = out
	i.UpdatedAt = now
}

func (i *Intervention) validate() error {
	if i.ClassID == "" {
		return errors.New("turma da intervenção é obrigatória")
	}
	if utf8.RuneCountInString(i.Title) > maxTitle {
		return errors.New("título da intervenção muito longo")
	}
	if utf8.RuneCountInString(i.Notes) > maxNotes {
		return errors.New("anotações muito longas")
	}
	if len(i.SkillCodes) == 0 || len(i.SkillCodes) > maxSkills {
		return errors.New("informe de uma a três habilidades")
	}
	if len(i.StudentIDs) == 0 {
		return errors.New("informe os alunos")
	}
	return nil
}

func clean(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, value := range in {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}
