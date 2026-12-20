// Package guardian descreve o vínculo do responsável com o aluno.
package guardian

import (
	"errors"
	"strings"
	"time"
)

// Status é a situação do vínculo.
type Status string

const (
	// StatusActive é o vínculo vigente.
	StatusActive Status = "active"
	// StatusRevoked é o vínculo encerrado.
	StatusRevoked Status = "revoked"
)

// Link liga um responsável a um aluno da escola.
type Link struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	GuardianID string    `json:"guardian_id"`
	StudentID  string    `json:"student_id"`
	Status     Status    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	RevokedAt  time.Time `json:"revoked_at,omitempty"`
}

// NewLink cria o vínculo ativo.
func NewLink(id, tenantID, guardianID, studentID string, now time.Time) (*Link, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(tenantID) == "" {
		return nil, errors.New("vínculo inválido")
	}
	if strings.TrimSpace(guardianID) == "" {
		return nil, errors.New("responsável é obrigatório")
	}
	if strings.TrimSpace(studentID) == "" {
		return nil, errors.New("aluno é obrigatório")
	}
	return &Link{
		ID: id, TenantID: tenantID, GuardianID: guardianID, StudentID: studentID,
		Status: StatusActive, CreatedAt: now,
	}, nil
}

// Revoke encerra o vínculo.
func (l *Link) Revoke(now time.Time) {
	l.Status = StatusRevoked
	l.RevokedAt = now
}

// Active diz se o vínculo ainda vale.
func (l Link) Active() bool { return l.Status == StatusActive }
