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

// DetailWithSnapshot é a versão do detalhe por questão que traz a cópia da
// questão e das habilidades da BNCC (F0-08). Correção anterior tem versão 0 e
// fica fora do diagnóstico por habilidade (decisão de 2026-12-03: as antigas
// não são preenchidas).
const DetailWithSnapshot = 1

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
	ItemScores []ItemScore
	// DetailVersion é a versão de ItemScores: 0 sem detalhe ou detalhe
	// anterior à cópia das habilidades; DetailWithSnapshot com a cópia.
	DetailVersion        int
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

// ValidateScore recusa nota fora da escala 0–10.
func ValidateScore(score float64) error {
	if score < 0 || score > 10 {
		return lessonplan.Invalid("nota inválida", lessonplan.FieldError{Field: "score", Reason: "between_0_and_10"})
	}
	return nil
}

// Grade registra a nota e o feedback da submissão.
func (s *Submission) Grade(score float64, feedback string, now time.Time) error {
	if err := ValidateScore(score); err != nil {
		return err
	}
	s.Score, s.Feedback, s.Status, s.UpdatedAt = &score, strings.TrimSpace(feedback), StatusGraded, now
	// Nota total digitada não tem divisão por questão: a antiga deixaria de
	// somar a nota. GradeItems grava a divisão depois de chamar Grade.
	s.ItemScores, s.DetailVersion = nil, 0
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
	s.ItemScores, s.DetailVersion = nil, 0
	return nil
}

// HasItemDetail diz se a correção concluída tem a nota de cada questão com a
// cópia das habilidades. Correção só pela nota total, ou anterior à cópia
// (F0-08), fica fora do resultado por habilidade.
func (s *Submission) HasItemDetail() bool {
	return s.Status == StatusGraded && len(s.ItemScores) > 0 && s.DetailVersion >= DetailWithSnapshot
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
