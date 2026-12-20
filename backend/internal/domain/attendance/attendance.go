// Package attendance registra a frequência da turma.
package attendance

import (
	"errors"
	"strings"
	"time"
)

// Mark é a presença de um aluno.
type Mark struct {
	StudentID string `json:"student_id"`
	Present   bool   `json:"present"`
}

// Session é a chamada de uma disciplina numa data.
type Session struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"-"`
	ClassID   string    `json:"class_id"`
	Subject   string    `json:"subject"`
	OwnerID   string    `json:"owner_id"`
	Date      string    `json:"date"`
	Marks     []Mark    `json:"marks"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// New cria a chamada validada.
func New(id, tenantID, classID, subject, ownerID, date string, marks []Mark, now time.Time) (*Session, error) {
	date = strings.TrimSpace(date)
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil || parsed.Format("2006-01-02") != date {
		return nil, errors.New("data inválida")
	}
	clean := make([]Mark, len(marks))
	seen := map[string]bool{}
	for i, mark := range marks {
		mark.StudentID = strings.TrimSpace(mark.StudentID)
		if mark.StudentID == "" || seen[mark.StudentID] {
			return nil, errors.New("marcações inválidas")
		}
		seen[mark.StudentID] = true
		clean[i] = mark
	}
	return &Session{
		ID: id, TenantID: tenantID, ClassID: classID, Subject: strings.TrimSpace(subject),
		OwnerID: ownerID, Date: date, Marks: clean, CreatedAt: now, UpdatedAt: now,
	}, nil
}
