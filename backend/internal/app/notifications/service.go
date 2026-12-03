// Package notifications sintetiza notificações do professor.
package notifications

import (
	"context"
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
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
	// credits é opcional: com ele, coordenação e administração recebem o aviso
	// de consumo da franquia de IA (SPEC-018 CR-09).
	credits *appcredits.Service
}

// WithCredits liga o aviso de 80% e 100% da franquia de créditos de IA.
func (s *Service) WithCredits(c *appcredits.Service) *Service {
	s.credits = c
	return s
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
	if item, ok, err := s.creditsAlert(ctx, actor); err != nil {
		return nil, err
	} else if ok {
		items = append(items, item)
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

// creditsAlert sintetiza o aviso de consumo da franquia de IA para coordenação
// e administração (CR-09). O ID leva o período e o limite: cada um aparece uma
// vez por mês, e a leitura do de 80% não apaga o de 100%.
func (s *Service) creditsAlert(ctx context.Context, actor lessonplan.Actor) (Item, bool, error) {
	if s.credits == nil || !access.Allows(actor, access.AICredits, access.Manage) {
		return Item{}, false, nil
	}
	b, err := s.credits.Balance(ctx, actor.TenantID)
	if err != nil {
		return Item{}, false, err
	}
	now := s.clock.Now()
	switch b.Threshold() {
	case appcredits.Threshold80:
		return Item{
			ID:        "ai-credits-80-" + b.Period,
			Title:     "Créditos de IA: 80% da franquia usados",
			Body:      fmt.Sprintf("A escola já usou %d de %d créditos de IA deste mês.", b.Used, b.Allowance),
			CreatedAt: now,
		}, true, nil
	case appcredits.Threshold100:
		body := "A franquia de IA deste mês acabou."
		if b.Blocked {
			body += " Os professores não conseguem usar a IA até a virada do mês ou a liberação de créditos extras."
		} else if len(b.Grants) > 0 {
			body += fmt.Sprintf(" A escola está usando os créditos extras (%d disponíveis).", b.Available)
		}
		return Item{
			ID:        "ai-credits-100-" + b.Period,
			Title:     "Créditos de IA: franquia do mês esgotada",
			Body:      body,
			CreatedAt: now,
		}, true, nil
	}
	return Item{}, false, nil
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
