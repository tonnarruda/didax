// Package guardian é o vínculo entre o responsável e o aluno (F4-02) e o que
// a escola libera no portal. A revisão de LGPD que decide o que entra e o
// que nunca entra está em specs/019-evolucao-prd/lgpd-portal-responsaveis.md.
package guardian

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status é a situação do vínculo.
type Status string

const (
	StatusActive  Status = "active"
	StatusRevoked Status = "revoked"
)

// Parentescos aceitos.
var Relationships = map[string]string{
	"mae":         "Mãe",
	"pai":         "Pai",
	"responsavel": "Responsável legal",
	"outro":       "Outro",
}

// Link liga um responsável a um aluno de uma turma. Revogado não volta: um
// vínculo novo é outro registro (o histórico mostra os dois).
type Link struct {
	ID           string
	TenantID     string
	GuardianID   string
	StudentID    string
	ClassID      string
	Relationship string
	Status       Status
	CreatedBy    string
	CreatedAt    time.Time
	RevokedBy    string
	RevokedAt    *time.Time
}

// NewLink valida e cria o vínculo ativo.
func NewLink(id, tenantID, guardianID, studentID, classID, relationship, by string, now time.Time) (*Link, error) {
	relationship = strings.TrimSpace(relationship)
	if _, ok := Relationships[relationship]; !ok {
		return nil, lessonplan.Invalid("parentesco inválido", lessonplan.FieldError{Field: "relationship", Reason: "enum"})
	}
	if strings.TrimSpace(studentID) == "" {
		return nil, lessonplan.Invalid("escolha o aluno", lessonplan.FieldError{Field: "student_id", Reason: "required"})
	}
	if strings.TrimSpace(classID) == "" {
		return nil, lessonplan.Invalid("escolha a turma", lessonplan.FieldError{Field: "class_id", Reason: "required"})
	}
	return &Link{ID: id, TenantID: tenantID, GuardianID: guardianID, StudentID: studentID, ClassID: classID,
		Relationship: relationship, Status: StatusActive, CreatedBy: by, CreatedAt: now}, nil
}

// Active diz se o vínculo dá acesso.
func (l *Link) Active() bool { return l != nil && l.Status == StatusActive }

// Revoke encerra o vínculo. Revogar de novo é erro: a tela não oferece.
func (l *Link) Revoke(by string, now time.Time) error {
	if !l.Active() {
		return lessonplan.Conflict("vínculo já revogado")
	}
	l.Status, l.RevokedBy, l.RevokedAt = StatusRevoked, by, &now
	return nil
}

// Settings é o que a escola libera no portal. Tudo começa desligado: nenhum
// dado de aluno sai para um responsável sem a escola decidir (revisão LGPD).
type Settings struct {
	TenantID   string
	Enabled    bool
	ReportCard bool
	Activities bool
	Grades     bool
	UpdatedBy  string
	UpdatedAt  time.Time
}

// Default é o portal desligado.
func Default(tenantID string) *Settings { return &Settings{TenantID: tenantID} }

// Section diz se a seção está liberada (o portal ligado e a seção ligada).
func (s *Settings) Section(name string) bool {
	if s == nil || !s.Enabled {
		return false
	}
	switch name {
	case SectionReportCard:
		return s.ReportCard
	case SectionActivities:
		return s.Activities
	case SectionGrades:
		return s.Grades
	}
	return false
}

// Seções do portal.
const (
	SectionReportCard = "report_card"
	SectionActivities = "activities"
	SectionGrades     = "grades"
)
