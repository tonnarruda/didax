// Package app contém os casos de uso do billing-service (SPEC-003 §6.5): a
// assinatura criada pelo SchoolCreated, a alteração pelo backoffice e o
// BillingClient.
package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/billing/internal/domain"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// SubscriberName é o nome estável do assinante do SchoolCreated (BR-08 do bus).
const SubscriberName = "billing.create-subscription"

// Repository é o que os casos de uso precisam do store.
type Repository interface {
	CreateIfAbsent(ctx context.Context, s domain.Subscription) (bool, error)
	BySchool(ctx context.Context, schoolID string) (domain.Subscription, error)
	BySchools(ctx context.Context, schoolIDs []string) (map[string]domain.Subscription, error)
	Update(ctx context.Context, s domain.Subscription) error
}

// Service reúne os casos de uso.
type Service struct {
	repo  Repository
	bus   events.Bus
	clock sys.Clock
	ids   sys.IDGen
}

// New cria o serviço. bus pode ser nil (sem publicação de SubscriptionUpdated).
func New(repo Repository, bus events.Bus, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, bus: bus, clock: clock, ids: ids}
}

var _ api.BillingClient = (*Service)(nil)

func (s *Service) logger() *slog.Logger { return slog.Default() }

// Subscribe registra o assinante do SchoolCreated no bus.
func (s *Service) Subscribe(bus events.Bus) {
	events.Subscribe(bus, schoolapi.TopicSchoolCreated, SubscriberName, s.HandleSchoolCreated)
}

// HandleSchoolCreated cria a assinatura ACTIVE com as vagas e o plano do evento
// (FR-48). Idempotente pelo índice único (BR-37): a segunda entrega não cria
// nada nem muda a primeira. Erro devolvido deixa o evento pendente no outbox.
func (s *Service) HandleSchoolCreated(ctx context.Context, ev events.Envelope[schoolapi.SchoolCreated]) error {
	p := ev.Payload
	sub, err := domain.NewSubscription("", domain.SchoolCreatedData{
		SchoolID: p.SchoolID, CreatedByUserID: p.CreatedByUserID, TeacherSeats: p.TeacherSeats, PlanCode: p.PlanCode,
		AIMonthlyCredits: p.AIMonthlyCredits,
	}, s.clock.Now())
	if err != nil {
		// Payload inválido não melhora com nova tentativa, mas também não pode
		// sumir: fica pendente e aparece no log como erro do assinante.
		return err
	}
	created, err := s.repo.CreateIfAbsent(ctx, sub)
	if err != nil {
		return err
	}
	if created {
		s.logger().InfoContext(ctx, "assinatura criada", "school_id", p.SchoolID, "event_id", ev.EventID, "teacher_seats", sub.TeacherSeats)
	} else {
		s.logger().InfoContext(ctx, "SchoolCreated repetido: assinatura já existe", "school_id", p.SchoolID, "event_id", ev.EventID)
	}
	return nil
}

// GetSubscription é o GET /backoffice/schools/{schoolId}/subscription (FR-49).
func (s *Service) GetSubscription(ctx context.Context, schoolID string) (domain.Subscription, error) {
	return s.repo.BySchool(ctx, schoolID)
}

// UpdateSubscription é o PATCH da FR-49 (platform admin). Publica
// SubscriptionUpdated quando algo mudou; direto no bus (BR-38), e falha na
// publicação só vai para o log.
func (s *Service) UpdateSubscription(ctx context.Context, actorUserID, schoolID string, ch domain.SubscriptionChange) (domain.Subscription, error) {
	sub, err := s.repo.BySchool(ctx, schoolID)
	if err != nil {
		return domain.Subscription{}, err
	}
	changed, err := sub.Apply(ch, actorUserID, s.clock.Now())
	if err != nil || !changed {
		return sub, err
	}
	if err := s.repo.Update(ctx, sub); err != nil {
		return domain.Subscription{}, err
	}
	s.logger().InfoContext(ctx, "assinatura alterada", "school_id", schoolID, "status", sub.Status, "teacher_seats", sub.TeacherSeats, "by", actorUserID)
	if s.bus != nil {
		ev := api.SubscriptionUpdated{SchoolID: sub.SchoolID, PlanCode: sub.PlanCode, Status: sub.Status, TeacherSeats: sub.TeacherSeats,
			AIMonthlyCredits: sub.AIMonthlyCredits}
		if err := events.Publish(ctx, s.bus, api.TopicSubscriptionUpdated, s.ids.NewID(), ev); err != nil {
			s.logger().WarnContext(ctx, "SubscriptionUpdated não entregue", "school_id", schoolID, "err", err)
		}
	}
	return sub, nil
}

// --- BillingClient (FR-50) -------------------------------------------------------------

// TeacherSeats devolve vagas e status. Sem assinatura → NotFound.
func (s *Service) TeacherSeats(ctx context.Context, schoolID string) (api.TeacherSeats, error) {
	sub, err := s.repo.BySchool(ctx, schoolID)
	if err != nil {
		return api.TeacherSeats{}, err
	}
	return api.TeacherSeats{Total: sub.TeacherSeats, Status: sub.Status}, nil
}

// GetSubscriptions devolve as assinaturas das escolas (até 500).
func (s *Service) GetSubscriptions(ctx context.Context, schoolIDs []string) (map[string]api.Subscription, error) {
	subs, err := s.repo.BySchools(ctx, schoolIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.Subscription, len(subs))
	for id, sub := range subs {
		out[id] = api.Subscription{SchoolID: sub.SchoolID, PlanCode: sub.PlanCode, Status: sub.Status, TeacherSeats: sub.TeacherSeats,
			AIMonthlyCredits: sub.AIMonthlyCredits}
	}
	return out, nil
}

// CanConsumeAi: só assinatura ACTIVE (FR-50). Sem assinatura → false.
func (s *Service) CanConsumeAi(ctx context.Context, schoolID string) (bool, error) {
	sub, err := s.repo.BySchool(ctx, schoolID)
	if errs.Is(err, errs.NotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return domain.CanConsumeAi(sub.Status), nil
}

var seatEntries = map[string]domain.SeatEntry{
	api.SeatEntryInvite:     domain.EntryInvite,
	api.SeatEntryReactivate: domain.EntryReactivate,
	api.SeatEntryRoleChange: domain.EntryRoleChange,
}

// CheckSeatEntry aplica a FR-52 e a FR-54 com a assinatura atual. Escola sem
// assinatura (o SchoolCreated ainda pendente no outbox) conta como ACTIVE com
// zero vagas: admin e coordenador entram, professor espera a assinatura.
func (s *Service) CheckSeatEntry(ctx context.Context, schoolID string, e api.SeatEntry) error {
	kind, ok := seatEntries[e.Kind]
	if !ok {
		return errs.Wrap(errs.Internal, "", fmt.Errorf("billing: SeatEntry.Kind desconhecido %q", e.Kind))
	}
	status, total := api.StatusActive, 0
	sub, err := s.repo.BySchool(ctx, schoolID)
	switch {
	case err == nil:
		status, total = sub.Status, sub.TeacherSeats
	case !errs.Is(err, errs.NotFound):
		return err
	}
	return domain.CheckSeatEntry(status, total, domain.SeatRequest{
		Entry: kind, AsTeacher: e.AsTeacher, OccupiesNow: e.OccupiesNow, UsedSeats: e.UsedSeats,
	})
}
