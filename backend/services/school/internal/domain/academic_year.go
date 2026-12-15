package domain

import (
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// YearStatus é o status do ano letivo (D-23): DRAFT → ACTIVE → CLOSED.
type YearStatus string

// Status do ano letivo.
const (
	YearDraft  YearStatus = "DRAFT"
	YearActive YearStatus = "ACTIVE"
	YearClosed YearStatus = "CLOSED"
)

// AcademicYear é um ano letivo de sch_academic_years.
type AcademicYear struct {
	ID        string
	SchoolID  string
	Year      int
	Status    YearStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewAcademicYear cria um ano DRAFT (FR-38). O ano inicial do cadastro da
// escola nasce ACTIVE: quem cria chama Activate em seguida.
func NewAcademicYear(id, schoolID string, year int, now time.Time) (AcademicYear, error) {
	if !ValidYear(year) {
		return AcademicYear{}, errs.NewInvalid("year", errs.ReasonOutOfRange)
	}
	return AcademicYear{ID: id, SchoolID: schoolID, Year: year, Status: YearDraft, CreatedAt: now, UpdatedAt: now}, nil
}

// Activate faz DRAFT → ACTIVE (FR-39). otherActive diz se a escola já tem outro
// ano ACTIVE: só pode haver um (D-23). O índice do banco não garante isso
// sozinho; o store confere de novo na escrita.
func (y *AcademicYear) Activate(otherActive bool, now time.Time) error {
	switch {
	case y.Status != YearDraft:
		return errs.NewConflict("só um ano letivo em rascunho pode ser ativado")
	case otherActive:
		return errs.NewConflict("a escola já tem um ano letivo ativo: feche-o antes")
	}
	y.Status, y.UpdatedAt = YearActive, now
	return nil
}

// Close faz ACTIVE → CLOSED (FR-39). CLOSED é final.
func (y *AcademicYear) Close(now time.Time) error {
	if y.Status != YearActive {
		return errs.NewConflict("só o ano letivo ativo pode ser fechado")
	}
	y.Status, y.UpdatedAt = YearClosed, now
	return nil
}

// AllowsClassGroupChanges aplica a FR-40: turma só é criada ou alterada em ano
// DRAFT ou ACTIVE; ano CLOSED é só leitura.
func (y AcademicYear) AllowsClassGroupChanges() error {
	if y.Status == YearClosed {
		return errs.NewConflict("ano letivo fechado: as turmas são só leitura")
	}
	return nil
}
