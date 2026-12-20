// Package campus monta a estrutura da escola: turmas, alunos, professores e diário.
package campus

import (
	"errors"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel ou do recorte.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é registro inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
	// ErrConflict é regra de negócio impedindo a ação.
	ErrConflict = errors.New("conflito")
)

// Actor é quem age na escola.
type Actor struct {
	TenantID string
	UserID   string
	Role     identity.Role
	Name     string
	Support  bool
}

// InviteLink é o convite recém-emitido. O token cru só existe aqui.
type InviteLink struct {
	UserID    string
	Name      string
	Login     string
	Token     string
	ExpiresAt time.Time
}

// AttendanceMark é a presença enviada pela tela.
type AttendanceMark struct {
	StudentID string `json:"student_id"`
	Present   bool   `json:"present"`
}

// GradebookView é o diário de uma disciplina no período.
type GradebookView struct {
	ClassID  string             `json:"class_id"`
	Subject  string             `json:"subject"`
	PeriodID string             `json:"period_id"`
	Status   string             `json:"status"`
	Students []GradebookStudent `json:"students"`
}

// GradebookStudent é a linha do aluno no diário.
type GradebookStudent struct {
	StudentID  string   `json:"student_id"`
	Name       string   `json:"name"`
	Present    int      `json:"present"`
	Sessions   int      `json:"sessions"`
	Attendance *float64 `json:"attendance"`
}

// RolloverPreview é a prévia da virada de ano.
type RolloverPreview struct {
	FromYear int             `json:"from_year"`
	ToYear   int             `json:"to_year"`
	Classes  []RolloverClass `json:"classes"`
}

// RolloverClass é a turma sugerida para o ano seguinte.
type RolloverClass struct {
	ClassID string `json:"class_id"`
	Name    string `json:"name"`
	Grade   string `json:"grade"`
}

// Service executa as regras da Fase 2.
type Service struct {
	store Store
	auth  *auth.Service
	clock sys.Clock
}

// New monta o serviço.
func New(store Store, authSvc *auth.Service, clock sys.Clock) *Service {
	return &Service{store: store, auth: authSvc, clock: clock}
}

func (a Actor) role() identity.Role {
	if a.Support {
		return identity.RoleAdmin
	}
	return a.Role
}

func (s *Service) allow(actor Actor, resource access.Resource, action access.Action) error {
	if actor.TenantID == "" {
		return ErrForbidden
	}
	if !access.Can(actor.role(), resource, action) {
		return ErrForbidden
	}
	return nil
}

func wrap(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "não encontrad") || strings.Contains(msg, "nao encontrad") {
		return ErrNotFound
	}
	if strings.Contains(msg, "já") || strings.Contains(msg, "encerrada") {
		return ErrConflict
	}
	return errors.Join(ErrValidation, err)
}
