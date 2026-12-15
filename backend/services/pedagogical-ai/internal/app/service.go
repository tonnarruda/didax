// Package app contém os casos de uso do pedagogical-ai (SPEC-004 §6): carteira,
// esclarecimento, geração, ações de IA, adaptações e planos.
package app

import (
	"context"
	"log/slog"
	"time"

	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Repository é o que os casos de uso precisam do store.
type Repository interface {
	CreateWallet(ctx context.Context, w domain.Wallet) (bool, error)
	WalletBySchool(ctx context.Context, schoolID string) (domain.Wallet, error)
	SaveWallet(ctx context.Context, w domain.Wallet, expected int64) (domain.Wallet, error)
	WalletsWithReservationsBefore(ctx context.Context, t time.Time) ([]domain.Wallet, error)
	InsertLedger(ctx context.Context, e domain.LedgerEntry) (bool, error)
	LedgerExists(ctx context.Context, id string) (bool, error)
	LedgerOfSchool(ctx context.Context, schoolID string, limit int) ([]domain.LedgerEntry, error)
	InsertCall(ctx context.Context, c store.CallRecord) error
	CostBetween(ctx context.Context, schoolID string, from, to time.Time) (int64, int, error)
	InsertPlan(ctx context.Context, p domain.Plan) (domain.Plan, error)
	PlanByID(ctx context.Context, schoolID, id string) (domain.Plan, error)
	PlanByIdempotencyKey(ctx context.Context, schoolID, authorUserID, key string) (domain.Plan, error)
	AdaptationOf(ctx context.Context, schoolID, sourcePlanID, action, authorUserID string) (domain.Plan, error)
	UpdatePlan(ctx context.Context, p domain.Plan, expected int) error
	DeletePlan(ctx context.Context, schoolID, id string) error
	ListPlans(ctx context.Context, f store.PlanFilter) ([]domain.Plan, string, error)
}

// Billing é a parte do BillingClient que a IA usa.
type Billing interface {
	CanConsumeAi(ctx context.Context, schoolID string) (bool, error)
}

// Identity é a parte do IdentityClient que a IA usa (nome do autor).
type Identity interface {
	GetUsersByIDs(ctx context.Context, userIDs []string) (map[string]identityapi.User, error)
}

// Deps são as dependências do serviço. Generator nil = IA desligada (sem chave):
// as ações respondem 503 sem reservar nada (§4.4).
type Deps struct {
	Repo       Repository
	School     schoolapi.SchoolClient
	Billing    Billing
	Curriculum curriculumapi.CurriculumClient
	Identity   Identity
	Generator  llm.Generator
	Clock      sys.Clock
	IDs        sys.IDGen
	// Timeout é o prazo de uma chamada ao modelo (AI_TIMEOUT); define o prazo de
	// uma ação e a idade a partir da qual o varredor trata uma reserva (BR-44).
	Timeout time.Duration
	Limits  *RateLimiter
}

// Service reúne os casos de uso.
type Service struct {
	Deps
}

// New cria o serviço.
func New(d Deps) *Service {
	if d.Limits == nil {
		d.Limits = NewRateLimiter()
	}
	return &Service{Deps: d}
}

func (s *Service) logger() *slog.Logger { return slog.Default() }

// ActionDeadline é o prazo máximo de uma ação: até MaxTransformAttempts chamadas.
func (s *Service) ActionDeadline() time.Duration {
	return time.Duration(domain.MaxTransformAttempts) * s.Timeout
}

// StaleAfter é a idade a partir da qual o varredor trata uma reserva (BR-44):
// o dobro do prazo da ação mais longa.
func (s *Service) StaleAfter() time.Duration { return 2 * s.ActionDeadline() }
