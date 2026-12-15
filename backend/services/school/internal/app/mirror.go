package app

import (
	"context"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
)

// MirrorSubscriber é o nome estável do assinante do SubscriptionUpdated.
const MirrorSubscriber = "school.mirror-subscription-status"

// SubscribeMirror registra o espelho de status no bus (FR-56).
func (s *Service) SubscribeMirror(bus events.Bus) {
	events.Subscribe(bus, billingapi.TopicSubscriptionUpdated, MirrorSubscriber, s.HandleSubscriptionUpdated)
}

// HandleSubscriptionUpdated espelha o status da assinatura na escola (FR-56,
// D-21): ACTIVE e PAST_DUE → ACTIVE; SUSPENDED e CANCELED → SUSPENDED. Status
// desconhecido ou escola inexistente não têm o que espelhar: vão para o log e
// o evento é dado como tratado. Sem outbox (BR-38): se falhar, a próxima
// alteração da assinatura refaz o espelho.
func (s *Service) HandleSubscriptionUpdated(ctx context.Context, ev events.Envelope[billingapi.SubscriptionUpdated]) error {
	p := ev.Payload
	status, ok := domain.StatusForSubscription(p.Status)
	if !ok {
		s.logger().WarnContext(ctx, "SubscriptionUpdated com status desconhecido", "school_id", p.SchoolID, "status", p.Status, "event_id", ev.EventID)
		return nil
	}
	err := s.Repo.SetSchoolStatus(ctx, p.SchoolID, status, s.Clock.Now())
	if errs.Is(err, errs.NotFound) {
		s.logger().WarnContext(ctx, "SubscriptionUpdated de escola inexistente", "school_id", p.SchoolID, "event_id", ev.EventID)
		return nil
	}
	if err != nil {
		return err
	}
	s.logger().InfoContext(ctx, "status da escola espelhado", "school_id", p.SchoolID, "subscription_status", p.Status, "school_status", status)
	return nil
}
