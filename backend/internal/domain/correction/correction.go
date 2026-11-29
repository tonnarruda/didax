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

// Origin identifica como a submissão chegou.
type Origin string

const (
	// OriginOnline indica envio digital (JSON).
	OriginOnline Origin = "online"
	// OriginImport indica importação de scan (foto/PDF).
	OriginImport Origin = "import"
)

// Answer representa uma resposta do estudante.
type Answer struct {
	ItemIndex int
	Text      string
}

// Attachment é um arquivo anexado à submissão importada.
type Attachment struct {
	Name        string
	ContentType string
	StorageKey  string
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
	Origin                           Origin
	Attachments                      []Attachment
	// ItemScores é a nota de cada questão (vazia em correção antiga ou feita
	// só pela nota total). O aluno só vê depois de concluída.
	ItemScores           []ItemScore
	CreatedAt, UpdatedAt time.Time
}

// Input contém os dados para criar uma submissão.
type Input struct {
	AssessmentID, ClassID, StudentID, StudentName string
	Answers                                       []Answer
	Origin                                        Origin
	Attachments                                   []Attachment
}

// New cria uma submissão validada.
func New(id, tenantID, ownerID string, in Input, now time.Time) (*Submission, error) {
	in.AssessmentID, in.ClassID = strings.TrimSpace(in.AssessmentID), strings.TrimSpace(in.ClassID)
	in.StudentID, in.StudentName = strings.TrimSpace(in.StudentID), strings.TrimSpace(in.StudentName)
	answers := make([]Answer, len(in.Answers))
	copy(answers, in.Answers)
	atts := make([]Attachment, 0, len(in.Attachments))
	for _, a := range in.Attachments {
		a.Name = strings.TrimSpace(a.Name)
		a.ContentType = strings.TrimSpace(a.ContentType)
		a.StorageKey = strings.TrimSpace(a.StorageKey)
		if a.Name == "" || a.StorageKey == "" {
			continue
		}
		atts = append(atts, a)
	}
	origin := in.Origin
	if origin == "" {
		origin = OriginOnline
	}
	var fields []lessonplan.FieldError
	for field, value := range map[string]string{"assessment_id": in.AssessmentID, "class_id": in.ClassID, "student_id": in.StudentID, "student_name": in.StudentName} {
		if value == "" {
			fields = append(fields, lessonplan.FieldError{Field: field, Reason: "required"})
		}
	}
	if origin != OriginOnline && origin != OriginImport {
		fields = append(fields, lessonplan.FieldError{Field: "origin", Reason: "invalid"})
	}
	if origin == OriginImport && len(atts) == 0 {
		fields = append(fields, lessonplan.FieldError{Field: "attachments", Reason: "required"})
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
		Status: StatusPending, Origin: origin, Attachments: atts, CreatedAt: now, UpdatedAt: now}, nil
}

// Grade registra a nota e o feedback da submissão.
func (s *Submission) Grade(score float64, feedback string, now time.Time) error {
	if score < 0 || score > 10 {
		return lessonplan.Invalid("nota inválida", lessonplan.FieldError{Field: "score", Reason: "between_0_and_10"})
	}
	s.Score, s.Feedback, s.Status, s.UpdatedAt = &score, strings.TrimSpace(feedback), StatusGraded, now
	// Nota total digitada não tem divisão por questão: a antiga deixaria de
	// somar a nota. GradeItems grava a divisão depois de chamar Grade.
	s.ItemScores = nil
	return nil
}

// Prefill registra uma nota parcial sem concluir a correção: a submissão fica
// pendente, o aluno não vê nota nem gabarito, e o professor termina à mão.
// Usado pela correção pelo gabarito em prova com questão discursiva.
func (s *Submission) Prefill(score float64, feedback string, now time.Time) error {
	if score < 0 || score > 10 {
		return lessonplan.Invalid("nota inválida", lessonplan.FieldError{Field: "score", Reason: "between_0_and_10"})
	}
	s.Score, s.Feedback, s.Status, s.UpdatedAt = &score, strings.TrimSpace(feedback), StatusPending, now
	s.ItemScores = nil
	return nil
}

// HideUngraded devolve uma cópia sem nota nem feedback enquanto a correção não
// foi concluída. É o que o aluno pode ver de uma submissão pendente.
func (s *Submission) HideUngraded() *Submission {
	if s.Status == StatusGraded {
		return s
	}
	cp := *s
	cp.Score, cp.Feedback, cp.ItemScores = nil, "", nil
	return &cp
}
