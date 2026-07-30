// Package correction contém as regras de correções de atividades.
package correction

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status identifica o estado da submissão.
type Status string

const (
	StatusPending Status = "pending"
	StatusGraded  Status = "graded"
)

// Answer representa uma resposta do estudante.
type Answer struct {
	ItemIndex int
	Text      string
}

// Submission representa uma atividade submetida para correção.
type Submission struct {
	ID, TenantID, OwnerID            string
	AssessmentID, ClassID, StudentID string
	StudentName                      string
	Answers                          []Answer
	Score                            *float64
	Feedback                         string
	Status                           Status
	CreatedAt, UpdatedAt             time.Time
}

// Input contém os dados para criar uma submissão.
type Input struct {
	AssessmentID, ClassID, StudentID, StudentName string
	Answers                                       []Answer
}

// New cria uma submissão validada.
func New(id, tenantID, ownerID string, in Input, now time.Time) (*Submission, error) {
	in.AssessmentID, in.ClassID = strings.TrimSpace(in.AssessmentID), strings.TrimSpace(in.ClassID)
	in.StudentID, in.StudentName = strings.TrimSpace(in.StudentID), strings.TrimSpace(in.StudentName)
	answers := make([]Answer, len(in.Answers))
	copy(answers, in.Answers)
	var fields []lessonplan.FieldError
	for field, value := range map[string]string{"assessment_id": in.AssessmentID, "class_id": in.ClassID, "student_id": in.StudentID, "student_name": in.StudentName} {
		if value == "" {
			fields = append(fields, lessonplan.FieldError{Field: field, Reason: "required"})
		}
	}
	for i := range answers {
		answers[i].Text = strings.TrimSpace(answers[i].Text)
		if answers[i].ItemIndex < 0 {
			fields = append(fields, lessonplan.FieldError{Field: "answers", Reason: "invalid_item_index"})
		}
	}
	if len(fields) > 0 {
		return nil, lessonplan.Invalid("submissão inválida", fields...)
	}
	return &Submission{ID: id, TenantID: tenantID, OwnerID: ownerID, AssessmentID: in.AssessmentID,
		ClassID: in.ClassID, StudentID: in.StudentID, StudentName: in.StudentName, Answers: answers,
		Status: StatusPending, CreatedAt: now, UpdatedAt: now}, nil
}

// Grade registra a nota e o feedback da submissão.
func (s *Submission) Grade(score float64, feedback string, now time.Time) error {
	if score < 0 || score > 10 {
		return lessonplan.Invalid("nota inválida", lessonplan.FieldError{Field: "score", Reason: "between_0_and_10"})
	}
	s.Score, s.Feedback, s.Status, s.UpdatedAt = &score, strings.TrimSpace(feedback), StatusGraded, now
	return nil
}
