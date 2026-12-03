// Package attendance contém os registros de frequência das turmas.
package attendance

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Mark registra a presença de um aluno.
type Mark struct {
	StudentID string
	Present   bool
}

// AttendanceSession representa a frequência de uma turma em uma data.
type AttendanceSession struct {
	ID       string
	TenantID string
	ClassID  string
	// Subject é a disciplina da chamada (F1-02): cada professor faz a chamada
	// da sua disciplina, no mesmo dia, sem sobrescrever a do colega.
	Subject   string
	OwnerID   string
	Date      string
	Marks     []Mark
	CreatedAt time.Time
	UpdatedAt time.Time
}

// New cria e valida uma sessão de frequência.
func New(id, tenantID, classID, subject, ownerID, date string, marks []Mark, now time.Time) (*AttendanceSession, error) {
	date = strings.TrimSpace(date)
	if parsed, err := time.Parse("2006-01-02", date); err != nil || parsed.Format("2006-01-02") != date {
		return nil, lessonplan.Invalid("data inválida",
			lessonplan.FieldError{Field: "date", Reason: "invalid"})
	}
	clean := make([]Mark, len(marks))
	seen := map[string]bool{}
	for i, mark := range marks {
		mark.StudentID = strings.TrimSpace(mark.StudentID)
		if mark.StudentID == "" || seen[mark.StudentID] {
			return nil, lessonplan.Invalid("marcações inválidas",
				lessonplan.FieldError{Field: "marks", Reason: "invalid"})
		}
		seen[mark.StudentID] = true
		clean[i] = mark
	}
	return &AttendanceSession{
		ID: id, TenantID: tenantID, ClassID: classID, Subject: strings.TrimSpace(subject), OwnerID: ownerID,
		Date: date, Marks: clean, CreatedAt: now, UpdatedAt: now,
	}, nil
}
