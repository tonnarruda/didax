// Package interventions executa o ciclo da intervenção pedagógica.
package interventions

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel ou módulo desligado.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é intervenção inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Store persiste intervenções e lê a escola.
type Store interface {
	InsertIntervention(ctx context.Context, value intervention.Intervention) error
	UpdateIntervention(ctx context.Context, value intervention.Intervention) error
	FindIntervention(ctx context.Context, tenantID, id string) (intervention.Intervention, error)
	ListInterventions(ctx context.Context, tenantID string) ([]intervention.Intervention, error)
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
}

// CreateInput é o pedido de criação.
type CreateInput struct {
	ClassID    string
	Subject    string
	Title      string
	Notes      string
	SkillCodes []string
	StudentIDs []string
}

// Filter recorta a lista.
type Filter struct {
	Status  intervention.Status
	ClassID string
}

// Patch altera título, notas ou situação.
type Patch struct {
	Title  *string
	Notes  *string
	Status *intervention.Status
}

// Service executa as regras da Fase 10.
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

func canWrite(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func canRead(actor campus.Actor) bool {
	return canWrite(actor) || roleOf(actor) == identity.RoleDirector
}

func (s *Service) ready(ctx context.Context, actor campus.Actor) error {
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	if !sch.HasModule(school.ModuleGestao) {
		return ErrForbidden
	}
	return nil
}

// Create registra a intervenção.
func (s *Service) Create(ctx context.Context, actor campus.Actor, in CreateInput) (intervention.Intervention, error) {
	if err := s.ready(ctx, actor); err != nil {
		return intervention.Intervention{}, err
	}
	if !canWrite(actor) {
		return intervention.Intervention{}, ErrForbidden
	}
	if _, err := s.campus.GetClass(ctx, actor, in.ClassID); err != nil {
		return intervention.Intervention{}, ErrNotFound
	}
	item, err := intervention.New(sys.NewID(), actor.TenantID, in.ClassID, in.Subject, in.Title, in.SkillCodes, in.StudentIDs, actor.UserID, s.clock.Now())
	if err != nil {
		return intervention.Intervention{}, errors.Join(ErrValidation, err)
	}
	item.Notes = strings.TrimSpace(in.Notes)
	if err := s.store.InsertIntervention(ctx, *item); err != nil {
		return intervention.Intervention{}, err
	}
	return *item, nil
}

// List lista as intervenções visíveis.
func (s *Service) List(ctx context.Context, actor campus.Actor, filter Filter) ([]intervention.Intervention, error) {
	if err := s.ready(ctx, actor); err != nil {
		return nil, err
	}
	if !canRead(actor) {
		return nil, ErrForbidden
	}
	if filter.Status != "" && filter.Status != intervention.StatusActive && filter.Status != intervention.StatusDone && filter.Status != intervention.StatusCanceled {
		return nil, ErrValidation
	}
	items, err := s.store.ListInterventions(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []intervention.Intervention{}
	for _, item := range items {
		ok, err := s.visible(ctx, actor, item)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if filter.Status != "" && item.Status != filter.Status {
			continue
		}
		if filter.ClassID != "" && item.ClassID != filter.ClassID {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Get devolve a intervenção visível.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (intervention.Intervention, error) {
	if err := s.ready(ctx, actor); err != nil {
		return intervention.Intervention{}, err
	}
	if !canRead(actor) {
		return intervention.Intervention{}, ErrForbidden
	}
	item, err := s.store.FindIntervention(ctx, actor.TenantID, id)
	if err != nil {
		return intervention.Intervention{}, ErrNotFound
	}
	ok, err := s.visible(ctx, actor, item)
	if err != nil {
		return intervention.Intervention{}, err
	}
	if !ok {
		return intervention.Intervention{}, ErrNotFound
	}
	return item, nil
}

// Update altera a intervenção.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, patch Patch) (intervention.Intervention, error) {
	if !canWrite(actor) {
		return intervention.Intervention{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return intervention.Intervention{}, err
	}
	if patch.Title != nil {
		item.Title = strings.TrimSpace(*patch.Title)
	}
	if patch.Notes != nil {
		item.Notes = strings.TrimSpace(*patch.Notes)
	}
	if patch.Status != nil {
		if err := item.SetStatus(*patch.Status, s.clock.Now()); err != nil {
			return intervention.Intervention{}, errors.Join(ErrValidation, err)
		}
	}
	item.UpdatedAt = s.clock.Now()
	if err := s.store.UpdateIntervention(ctx, item); err != nil {
		return intervention.Intervention{}, err
	}
	return item, nil
}

// LinkActivity liga uma avaliação.
func (s *Service) LinkActivity(ctx context.Context, actor campus.Actor, id, assessmentID string) error {
	if !canWrite(actor) {
		return ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := item.LinkActivity(assessmentID, s.clock.Now()); err != nil {
		return errors.Join(ErrValidation, err)
	}
	return s.store.UpdateIntervention(ctx, item)
}

// UnlinkActivity tira a avaliação.
func (s *Service) UnlinkActivity(ctx context.Context, actor campus.Actor, id, assessmentID string) error {
	if !canWrite(actor) {
		return ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	item.UnlinkActivity(assessmentID, s.clock.Now())
	return s.store.UpdateIntervention(ctx, item)
}

func (s *Service) visible(ctx context.Context, actor campus.Actor, item intervention.Intervention) (bool, error) {
	_, err := s.campus.GetClass(ctx, actor, item.ClassID)
	if err != nil {
		return false, nil
	}
	return true, nil
}
