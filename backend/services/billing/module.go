// Package billing é o billing-service montado (SPEC-003 §6.5, §6.6):
// assinatura e vagas de professor. Só o cmd/ importa este pacote (AR-06);
// outros serviços usam services/billing/api.
package billing

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/billing/internal/app"
	"github.com/tonnarruda/didax/backend/services/billing/internal/httpapi"
	"github.com/tonnarruda/didax/backend/services/billing/internal/store"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Module é o serviço montado.
type Module struct {
	repo *store.Repo
	svc  *app.Service
}

// New monta o serviço e assina o SchoolCreated no bus (FR-48). bus pode ser
// nil: sem assinatura nem publicação de SubscriptionUpdated.
func New(db *mongo.Database, clock sys.Clock, bus events.Bus) *Module {
	repo := store.New(db)
	svc := app.New(repo, bus, clock, sys.ObjectIDGen{})
	if bus != nil {
		svc.Subscribe(bus)
	}
	return &Module{repo: repo, svc: svc}
}

var _ gateway.Module = (*Module)(nil)

// Mount registra as rotas HTTP do backoffice (FR-49).
func (m *Module) Mount(r *gateway.Router) { httpapi.New(m.svc).Mount(r) }

// EnsureIndexes cria os índices de bill_subscriptions (§5).
func (m *Module) EnsureIndexes(ctx context.Context) error { return m.repo.EnsureIndexes(ctx) }

// Client devolve o BillingClient para outros serviços (FR-50).
func (m *Module) Client() api.BillingClient { return m.svc }
