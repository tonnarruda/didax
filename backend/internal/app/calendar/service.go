// Package calendar orquestra eventos do calendário.
package calendar

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/campus"
	apphistory "github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/history"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é evento inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Store persiste eventos do calendário.
type Store interface {
	InsertCalendarEvent(ctx context.Context, value calevent.Event) error
	UpdateCalendarEvent(ctx context.Context, value calevent.Event) error
	FindCalendarEvent(ctx context.Context, tenantID, id string) (calevent.Event, error)
	ListCalendarEvents(ctx context.Context, tenantID string) ([]calevent.Event, error)
	DeleteCalendarEvent(ctx context.Context, tenantID, id string) error
}

// CreateInput contém os dados para criar um evento.
type CreateInput struct {
	Title    string
	Kind     calevent.Kind
	StartsAt time.Time
	EndsAt   time.Time
	ClassID  string
	RefType  string
	RefID    string
}

// Patch contém os campos alteráveis.
type Patch = calevent.Patch

// Service gerencia eventos do calendário.
type Service struct {
	store   Store
	campus  *campus.Service
	history *apphistory.Service
	clock   sys.Clock
}

// New monta o serviço de calendário.
func New(store Store, campusSvc *campus.Service, hist *apphistory.Service, clock sys.Clock) *Service {
	return &Service{store: store, campus: campusSvc, history: hist, clock: clock}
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
	role := roleOf(actor)
	return canWrite(actor) || role == identity.RoleDirector || role == identity.RoleStudent
}

// Create cria um evento para o ator.
func (s *Service) Create(ctx context.Context, actor campus.Actor, in CreateInput) (calevent.Event, error) {
	if !canWrite(actor) {
		return calevent.Event{}, ErrForbidden
	}
	if in.ClassID != "" {
		if _, err := s.campus.GetClass(ctx, actor, in.ClassID); err != nil {
			return calevent.Event{}, ErrNotFound
		}
	}
	event, err := calevent.New(sys.NewID(), actor.TenantID, actor.UserID, in.Title, in.Kind, in.StartsAt, in.EndsAt, in.ClassID, in.RefType, in.RefID, s.clock.Now())
	if err != nil {
		return calevent.Event{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertCalendarEvent(ctx, *event); err != nil {
		return calevent.Event{}, err
	}
	s.record(ctx, actor, event.Title, event.ClassID)
	return *event, nil
}

// List lista os eventos visíveis que intersectam o intervalo.
func (s *Service) List(ctx context.Context, actor campus.Actor, from, to time.Time) ([]calevent.Event, error) {
	if !canRead(actor) {
		return nil, ErrForbidden
	}
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return nil, ErrValidation
	}
	items, err := s.store.ListCalendarEvents(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []calevent.Event{}
	for _, item := range items {
		if !item.StartsAt.Before(to) || !item.EndsAt.After(from) {
			continue
		}
		ok, err := s.visible(ctx, actor, item)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

// Get devolve um evento visível.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (calevent.Event, error) {
	if !canRead(actor) {
		return calevent.Event{}, ErrForbidden
	}
	event, err := s.store.FindCalendarEvent(ctx, actor.TenantID, id)
	if err != nil {
		return calevent.Event{}, ErrNotFound
	}
	ok, err := s.visible(ctx, actor, event)
	if err != nil {
		return calevent.Event{}, err
	}
	if !ok {
		return calevent.Event{}, ErrNotFound
	}
	return event, nil
}

// Update altera um evento do ator.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, patch Patch) (calevent.Event, error) {
	if !canWrite(actor) {
		return calevent.Event{}, ErrForbidden
	}
	event, err := s.Get(ctx, actor, id)
	if err != nil {
		return calevent.Event{}, err
	}
	if event.OwnerID != actor.UserID && roleOf(actor) != identity.RoleAdmin && roleOf(actor) != identity.RoleCoordinator {
		return calevent.Event{}, ErrForbidden
	}
	if patch.ClassID != nil && *patch.ClassID != "" {
		if _, err := s.campus.GetClass(ctx, actor, *patch.ClassID); err != nil {
			return calevent.Event{}, ErrNotFound
		}
	}
	if err := event.Update(patch, s.clock.Now()); err != nil {
		return calevent.Event{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateCalendarEvent(ctx, event); err != nil {
		return calevent.Event{}, err
	}
	s.record(ctx, actor, event.Title, event.ClassID)
	return event, nil
}

// Delete remove um evento do ator.
func (s *Service) Delete(ctx context.Context, actor campus.Actor, id string) error {
	if !canWrite(actor) {
		return ErrForbidden
	}
	event, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	if event.OwnerID != actor.UserID && roleOf(actor) != identity.RoleAdmin && roleOf(actor) != identity.RoleCoordinator {
		return ErrForbidden
	}
	if err := s.store.DeleteCalendarEvent(ctx, actor.TenantID, id); err != nil {
		return ErrNotFound
	}
	s.record(ctx, actor, event.Title, event.ClassID)
	return nil
}

func (s *Service) visible(ctx context.Context, actor campus.Actor, event calevent.Event) (bool, error) {
	role := roleOf(actor)
	if role == identity.RoleAdmin || role == identity.RoleDirector {
		return true, nil
	}
	if event.OwnerID == actor.UserID {
		return true, nil
	}
	if event.ClassID == "" {
		return role == identity.RoleCoordinator, nil
	}
	_, err := s.campus.GetClass(ctx, actor, event.ClassID)
	if err != nil {
		return false, nil
	}
	return true, nil
}

func (s *Service) record(ctx context.Context, actor campus.Actor, title, classID string) {
	if s.history == nil {
		return
	}
	ids := []string{}
	if classID != "" {
		ids = []string{classID}
	}
	_ = s.history.Record(ctx, actor, history.CalendarChange, title, ids, nil)
}
