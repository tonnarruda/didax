package main

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/billing"
	"github.com/tonnarruda/didax/backend/services/curriculum"
	"github.com/tonnarruda/didax/backend/services/identity"
	"github.com/tonnarruda/didax/backend/services/school"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// services é a API montada: todos os módulos, o bus e o despachante do outbox.
// É a única montagem do processo; os testes de ponta a ponta usam a mesma, para
// provar a ligação que vai para produção (SPEC-003 T-12).
type services struct {
	catalog    *curriculum.Module
	people     *identity.Module
	schools    *school.Module
	billing    *billing.Module
	bus        *events.MemoryBus
	dispatcher *events.Dispatcher
}

// compose monta os módulos na ordem das dependências (SPEC-003 §3):
//
//  1. bus em memória (sem serviço de terceiros);
//  2. curriculum e identity;
//  3. billing, que assina o SchoolCreated (FR-48);
//  4. escola, que usa os clients dos três e assina o SubscriptionUpdated (FR-56);
//  5. portas do identity ligadas depois, porque identity e escola dependem um do
//     outro (AR-09): vagas pelo BillingClient, escola existente pelo SchoolClient;
//  6. despachante do outbox sobre o outbox da escola (BR-36), também usado pela
//     escola para publicar o SchoolCreated na hora do cadastro.
//
// outboxInterval ≤ 0 usa events.DefaultOutboxInterval (30 s, NF-10).
func compose(db *mongo.Database, clock sys.Clock, idCfg identity.Config, outboxInterval time.Duration) *services {
	if outboxInterval <= 0 {
		outboxInterval = events.DefaultOutboxInterval
	}
	s := &services{bus: events.NewMemoryBus(clock)}
	s.catalog = curriculum.New(db, clock)
	s.people = identity.New(db, clock, idCfg)
	s.billing = billing.New(db, clock, s.bus)
	s.schools = school.New(db, clock, school.Deps{
		Curriculum: s.catalog.Client(), Identity: s.people.Client(), Billing: s.billing.Client(), Bus: s.bus,
	})
	s.people.SetPorts(s.billing.Client(), s.schools.Client())
	s.dispatcher = events.NewDispatcher(s.bus, clock, outboxInterval, s.schools.Outbox())
	s.schools.SetFlusher(s.dispatcher)
	return s
}

// ensureIndexes cria os índices de todos os módulos (BR-15), parando no primeiro erro.
func (s *services) ensureIndexes(ctx context.Context) error {
	for _, ensure := range []func(context.Context) error{
		s.catalog.EnsureIndexes, s.people.EnsureIndexes, s.billing.EnsureIndexes, s.schools.EnsureIndexes,
	} {
		if err := ensure(ctx); err != nil {
			return err
		}
	}
	return nil
}

// modules são os módulos montados no gateway.
func (s *services) modules() []gateway.Module {
	return []gateway.Module{s.catalog, s.people, s.schools, s.billing}
}
