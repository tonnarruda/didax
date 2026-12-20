// Package credits executa a franquia de IA da escola.
package credits

import (
	"context"
	"errors"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	domain "github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é escola inexistente.
	ErrNotFound = errors.New("não encontrado")
	// ErrBlocked é consumo recusado no modo ativo.
	ErrBlocked = errors.New("créditos esgotados")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Store persiste a franquia na escola.
type Store interface {
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
	UpdateSchool(ctx context.Context, value school.School) error
}

// View é o consumo visível para gestão.
type View struct {
	Quota    int            `json:"quota"`
	Used     int            `json:"used"`
	Mode     string         `json:"mode"`
	Teachers map[string]int `json:"teachers"`
	Caps     map[string]int `json:"caps"`
}

// Service executa as regras da Fase 13.
type Service struct {
	store  Store
	campus *campus.Service
	clock  sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, clock sys.Clock) *Service {
	return &Service{store: store, campus: campusSvc, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canSee(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleCoordinator || role == identity.RoleDirector || role == identity.RoleAdmin
}

func canManage(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func maps(sch school.School) (map[string]int, map[string]int) {
	caps := sch.CreditCaps
	used := sch.CreditTeacherUsed
	if caps == nil {
		caps = map[string]int{}
	}
	if used == nil {
		used = map[string]int{}
	}
	return caps, used
}

// View devolve o consumo. Professor não vê saldo.
func (s *Service) View(ctx context.Context, actor campus.Actor) (View, error) {
	if !canSee(actor) {
		return View{}, ErrForbidden
	}
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return View{}, ErrNotFound
	}
	caps, used := maps(sch)
	mode := sch.CreditMode
	if mode == "" {
		mode = domain.ModeShadow
	}
	return View{Quota: sch.CreditQuota, Used: sch.CreditUsed, Mode: mode, Teachers: used, Caps: caps}, nil
}

// SetCap define o teto do professor.
func (s *Service) SetCap(ctx context.Context, actor campus.Actor, teacherID string, cap int) error {
	if !canManage(actor) {
		return ErrForbidden
	}
	if teacherID == "" || cap < 0 {
		return ErrValidation
	}
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return ErrNotFound
	}
	caps, used := maps(sch)
	caps[teacherID] = cap
	sch.CreditCaps = caps
	sch.CreditTeacherUsed = used
	return s.store.UpdateSchool(ctx, sch)
}

// Transfer move teto entre professores.
func (s *Service) Transfer(ctx context.Context, actor campus.Actor, from, to string, amount int) error {
	if !canManage(actor) {
		return ErrForbidden
	}
	if from == "" || to == "" || amount <= 0 {
		return ErrValidation
	}
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return ErrNotFound
	}
	caps, used := maps(sch)
	if caps[from] < amount {
		return ErrValidation
	}
	caps[from] -= amount
	caps[to] += amount
	sch.CreditCaps = caps
	sch.CreditTeacherUsed = used
	return s.store.UpdateSchool(ctx, sch)
}

// Consume registra o uso da IA e bloqueia no modo ativo.
func (s *Service) Consume(ctx context.Context, actor campus.Actor, cost int) error {
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return ErrNotFound
	}
	caps, used := maps(sch)
	wallet := domain.Wallet{Quota: sch.CreditQuota, Used: sch.CreditUsed, Mode: sch.CreditMode}
	if wallet.Mode == "" {
		wallet.Mode = domain.ModeShadow
	}
	if err := wallet.CanSpend(cost, caps[actor.UserID], used[actor.UserID]); err != nil {
		return errors.Join(ErrBlocked, err)
	}
	wallet.Spend(cost)
	used[actor.UserID] += cost
	sch.CreditUsed = wallet.Used
	sch.CreditCaps = caps
	sch.CreditTeacherUsed = used
	return s.store.UpdateSchool(ctx, sch)
}
