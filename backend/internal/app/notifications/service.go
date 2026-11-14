// Package notifications sintetiza notificações do professor.
package notifications

import (
	"context"
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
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

// Service reúne avisos de calendário, correções e devolutivas.
type Service struct {
	calendar    *calendar.Service
	corrections ports.CorrectionRepository
	plans       ports.Repository
	reads       ports.NotificationRepository
	clock       sys.Clock
	// prefs é opcional: com ele, as preferências "Notificar sobre eventos" e
	// "Notificar sobre notas" passam a valer (B6). Ligado em main.go.
	prefs *appsettings.Service
}

// WithPreferences liga as preferências de notificação do usuário.
func (s *Service) WithPreferences(prefs *appsettings.Service) *Service {
	s.prefs = prefs
	return s
}

// New monta o serviço de notificações.
func New(calendar *calendar.Service, corrections ports.CorrectionRepository, plans ports.Repository, clock sys.Clock) *Service {
	s := &Service{calendar: calendar, corrections: corrections, plans: plans, clock: clock}
	if r, ok := corrections.(ports.NotificationRepository); ok {
		s.reads = r
	}
	return s
}

// List sintetiza eventos das próximas 48 horas, correções pendentes e devolutivas.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor) ([]Item, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	items := make([]Item, 0)
	notifyEvents, notifyGrades := true, true
	if s.prefs != nil {
		prefs, err := s.prefs.Get(ctx, actor)
		if err != nil {
			return nil, err
		}
		notifyEvents, notifyGrades = prefs.NotifyEvents, prefs.NotifyGrades
	}
	if s.calendar != nil && notifyEvents {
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
	if len(pending) > 0 && notifyGrades {
		// O ID muda a cada envio novo: marcar como lida vale para os envios
		// que já existiam, e o próximo acende o sino de novo. Com ID fixo, a
		// primeira leitura apagava o aviso para sempre (M5).
		latest := pending[0].CreatedAt
		for _, sub := range pending[1:] {
			if sub.CreatedAt.After(latest) {
				latest = sub.CreatedAt
			}
		}
		items = append(items, Item{
			ID:        fmt.Sprintf("pending-corrections-%d", latest.UnixNano()),
			Title:     "Correções pendentes",
			Body:      fmt.Sprintf("%d atividade(s) aguardando correção.", len(pending)),
			CreatedAt: latest, Read: false,
		})
	}
	if s.plans != nil {
		page, err := s.plans.List(ctx, actor, lessonplan.Query{
			Statuses: []lessonplan.Status{lessonplan.StatusDraft},
			Limit:    lessonplan.MaxLimit,
		}.Normalize())
		if err != nil {
			return nil, err
		}
		for _, p := range page.Items {
			// Reenviado: a devolutiva já foi tratada e não deve continuar no sino.
			if p == nil || p.OwnerID != actor.UserID || p.AwaitingReview || p.ReviewComment == "" || p.ReviewedAt.IsZero() {
				continue
			}
			items = append(items, Item{
				// Uma devolutiva nova do mesmo plano tem outro ID e chega como
				// não lida (M5).
				ID:        fmt.Sprintf("plan-returned-%s-%d", p.ID, p.ReviewedAt.UnixNano()),
				Title:     "Plano devolvido para revisão",
				Body:      p.ReviewComment,
				CreatedAt: p.ReviewedAt,
				Read:      false,
			})
		}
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
