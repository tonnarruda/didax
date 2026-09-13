// Package notifications sintetiza notificações do professor.
package notifications

import (
	"context"
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Item representa uma notificação sintetizada.
type Item struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Read      bool      `json:"read"`
}

// Service reúne avisos de calendário e correções.
type Service struct {
	calendar    *calendar.Service
	corrections ports.CorrectionRepository
	reads       ports.NotificationRepository
	clock       sys.Clock
}

// New monta o serviço de notificações.
func New(calendar *calendar.Service, corrections ports.CorrectionRepository, clock sys.Clock) *Service {
	s := &Service{calendar: calendar, corrections: corrections, clock: clock}
	if r, ok := corrections.(ports.NotificationRepository); ok {
		s.reads = r
	}
	return s
}

// List sintetiza eventos das próximas 48 horas e correções pendentes.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor) ([]Item, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	items := make([]Item, 0)
	if s.calendar != nil {
		events, err := s.calendar.List(ctx, actor, now, now.Add(48*time.Hour))
		if err != nil {
			return nil, err
		}
		for _, event := range events {
			items = append(items, Item{ID: "event-" + event.ID, Title: event.Title, Body: "Evento próximo no calendário.", CreatedAt: event.StartsAt, Read: false})
		}
	}
	pending, err := s.corrections.ListSubmissions(ctx, actor.TenantID, actor.UserID, ports.CorrectionFilter{Status: correction.StatusPending})
	if err != nil {
		return nil, err
	}
	if len(pending) > 0 {
		items = append(items, Item{ID: "pending-corrections", Title: "Correções pendentes", Body: fmt.Sprintf("%d atividade(s) aguardando correção.", len(pending)), CreatedAt: now, Read: false})
	}
	if s.reads != nil {
		readIDs, err := s.reads.NotificationReadIDs(ctx, actor.TenantID, actor.UserID)
		if err != nil {
			return nil, err
		}
		for i := range items {
			items[i].Read = readIDs[items[i].ID]
		}
	}
	return items, nil
}

// MarkRead marca uma notificação sintetizada como lida.
func (s *Service) MarkRead(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if s.reads == nil {
		return lessonplan.Internal("persistência de notificações indisponível", nil)
	}
	return s.reads.MarkNotificationRead(ctx, actor.TenantID, actor.UserID, id)
}
