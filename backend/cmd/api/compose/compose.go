// Package compose monta a API: todos os módulos, o bus e o despachante do
// outbox (SPEC-003 T-12). É a única montagem: o cmd/api/main a usa para subir o
// processo, e os testes de ponta a ponta (cmd/api/e2e) para provar a mesma
// ligação que vai para produção. Fica sob cmd/ porque só o cmd/ monta serviços
// (AR-06).
package compose

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/billing"
	"github.com/tonnarruda/didax/backend/services/curriculum"
	"github.com/tonnarruda/didax/backend/services/identity"
	pedagogicalai "github.com/tonnarruda/didax/backend/services/pedagogical-ai"
	"github.com/tonnarruda/didax/backend/services/school"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Services é a API montada: todos os módulos, o bus e o despachante do outbox.
type Services struct {
	Catalog    *curriculum.Module
	People     *identity.Module
	Schools    *school.Module
	Billing    *billing.Module
	AI         *pedagogicalai.Module
	Bus        *events.MemoryBus
	Dispatcher *events.Dispatcher
}

// New monta os módulos na ordem das dependências (SPEC-003 §3):
//
//  1. bus em memória (sem serviço de terceiros);
//  2. curriculum e identity;
//  3. billing, que assina o SchoolCreated (FR-48);
//  4. escola, que usa os clients dos três e assina o SubscriptionUpdated (FR-56);
//  5. portas do identity ligadas depois, porque identity e escola dependem um do
//     outro (AR-09): vagas pelo BillingClient, escola existente pelo SchoolClient;
//  6. despachante do outbox sobre o outbox da escola (BR-36), também usado pela
//     escola para publicar o SchoolCreated na hora do cadastro;
//  7. pedagogical-ai (SPEC-004), que usa os clients dos quatro e assina o
//     SchoolCreated (carteira) e o SubscriptionUpdated (cota). Sem chave, ou com
//     a API real bloqueada fora de produção, sobe com a IA desligada (503).
//
// outboxInterval ≤ 0 usa events.DefaultOutboxInterval (30 s, NF-10).
func New(db *mongo.Database, clock sys.Clock, idCfg identity.Config, ai config.AI, outboxInterval time.Duration) *Services {
	if outboxInterval <= 0 {
		outboxInterval = events.DefaultOutboxInterval
	}
	s := &Services{Bus: events.NewMemoryBus(clock)}
	s.Catalog = curriculum.New(db, clock)
	s.People = identity.New(db, clock, idCfg)
	s.Billing = billing.New(db, clock, s.Bus)
	s.Schools = school.New(db, clock, school.Deps{
		Curriculum: s.Catalog.Client(), Identity: s.People.Client(), Billing: s.Billing.Client(), Bus: s.Bus,
	})
	s.People.SetPorts(s.Billing.Client(), s.Schools.Client())
	s.Dispatcher = events.NewDispatcher(s.Bus, clock, outboxInterval, s.Schools.Outbox())
	s.Schools.SetFlusher(s.Dispatcher)
	s.AI = pedagogicalai.New(db, clock, ai, pedagogicalai.Deps{
		School: s.Schools.Client(), Billing: s.Billing.Client(), Curriculum: s.Catalog.Client(), Identity: s.People.Client(),
	})
	s.AI.Subscribe(s.Bus)
	return s
}

// EnsureIndexes cria os índices de todos os módulos (BR-15), parando no primeiro erro.
func (s *Services) EnsureIndexes(ctx context.Context) error {
	for _, ensure := range []func(context.Context) error{
		s.Catalog.EnsureIndexes, s.People.EnsureIndexes, s.Billing.EnsureIndexes, s.Schools.EnsureIndexes, s.AI.EnsureIndexes,
	} {
		if err := ensure(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Modules são os módulos montados no gateway.
func (s *Services) Modules() []gateway.Module {
	return []gateway.Module{s.Catalog, s.People, s.Schools, s.Billing, s.AI}
}
