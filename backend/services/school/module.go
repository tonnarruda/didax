// Package school é o school-service montado (SPEC-003): escola, anos letivos,
// turmas e disciplinas. Só o cmd/ importa este pacote (AR-06); outros serviços
// usam services/school/api.
package school

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/gateway"
	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/app"
	"github.com/tonnarruda/didax/backend/services/school/internal/httpapi"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Deps são os clients dos outros serviços (§3). Billing pode ser nil: a
// listagem do backoffice sai sem assinatura e as vagas contratadas ficam zero.
// Com Bus, o módulo assina o SubscriptionUpdated (espelho de status, FR-56).
type Deps struct {
	Curriculum curriculumapi.CurriculumClient
	Identity   identityapi.IdentityClient
	Billing    billingapi.SubscriptionReader
	Bus        events.Bus
}

// Module é o serviço montado.
type Module struct {
	repo *store.Repo
	svc  *app.Service
}

// New monta o serviço sobre o banco da aplicação.
func New(db *mongo.Database, clock sys.Clock, d Deps) *Module {
	repo := store.New(db)
	svc := app.New(app.Deps{
		Repo: repo, Curriculum: d.Curriculum, Identity: d.Identity, Seats: d.Identity, Bus: d.Bus,
		Clock: clock, IDs: sys.ObjectIDGen{},
	})
	if d.Billing != nil {
		svc.Billing = d.Billing
	}
	if d.Bus != nil {
		svc.SubscribeMirror(d.Bus) // FR-56
	}
	return &Module{repo: repo, svc: svc}
}

var _ gateway.Module = (*Module)(nil)

// Mount registra as rotas HTTP (§6.1..§6.3, §6.6).
func (m *Module) Mount(r *gateway.Router) { httpapi.New(m.svc).Mount(r) }

// EnsureIndexes cria os índices das collections sch_* (§5).
func (m *Module) EnsureIndexes(ctx context.Context) error { return m.repo.EnsureIndexes(ctx) }

// Client devolve o SchoolClient para outros serviços (§6.4).
func (m *Module) Client() api.SchoolClient { return m.svc }

// Outbox devolve o outbox da escola para o despachante (BR-36).
func (m *Module) Outbox() events.OutboxStore { return m.repo }

// SetFlusher liga o despachante, para o SchoolCreated sair na hora do cadastro
// em vez de esperar a próxima rodada. O despachante depende do Outbox deste
// módulo, por isso a ligação é feita depois de montar os dois.
func (m *Module) SetFlusher(f app.OutboxFlusher) { m.svc.Flusher = f }
