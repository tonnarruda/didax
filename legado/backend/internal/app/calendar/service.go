// Package calendar orquestra eventos do calendário.
package calendar

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia eventos do calendário.
type Service struct {
	repo  ports.CalendarRepository
	clock sys.Clock
	ids   sys.IDGen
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

// New monta o serviço de calendário.
func New(repo ports.CalendarRepository, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, clock: clock, ids: ids}
}

// Create cria um evento para o ator.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*calevent.Event, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Calendar, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar eventos")
	}
	event, err := calevent.New(
		s.ids.NewID("evt"), actor.TenantID, actor.UserID, in.Title, in.Kind,
		in.StartsAt, in.EndsAt, in.ClassID, in.RefType, in.RefID, s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertCalendarEvent(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

// List lista os eventos do ator que intersectam o intervalo.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, from, to time.Time) ([]*calevent.Event, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return nil, lessonplan.Invalid("intervalo inválido",
			lessonplan.FieldError{Field: "from", Reason: "invalid"},
			lessonplan.FieldError{Field: "to", Reason: "invalid"})
	}
	// Aluno não cria eventos: vê os das turmas em que está matriculado. Antes
	// a busca era pelo dono do evento, e o aluno nunca via a prova marcada
	// para a turma dele (M3).
	if lessonplan.IsStudent(actor) {
		return s.repo.ListClassCalendarEvents(ctx, actor.TenantID, actor.ClassIDs, from, to)
	}
	return s.repo.ListCalendarEvents(ctx, actor.TenantID, access.ListOwner(actor, access.Calendar), from, to)
}

// Get devolve um evento pertencente ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*calevent.Event, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	event, err := s.repo.FindCalendarEventByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Calendar, access.View, event.OwnerID) {
		return nil, lessonplan.NotFound("evento não encontrado")
	}
	return event, nil
}

// Update altera um evento pertencente ao ator.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, patch calevent.Patch) (*calevent.Event, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Calendar, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar eventos")
	}
	event, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := event.Update(patch, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateCalendarEvent(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

// Delete remove um evento pertencente ao ator.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Calendar, access.Manage) {
		return lessonplan.Forbidden("apenas professores podem remover eventos")
	}
	if _, err := s.Get(ctx, actor, id); err != nil {
		return err
	}
	return s.repo.DeleteCalendarEvent(ctx, actor.TenantID, id)
}
