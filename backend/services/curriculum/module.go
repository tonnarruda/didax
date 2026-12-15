// Package curriculum monta o curriculum-service (SPEC-001 §3.1): repositório,
// casos de uso, seed e client. Só cmd/api importa este pacote (AR-06); outros
// serviços usam services/curriculum/api.
package curriculum

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/curriculum/api"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/app"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/httpapi"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/seed"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/store"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Module é o serviço montado.
type Module struct {
	repo   *store.Repo
	svc    *app.Service
	client *app.Client
	clock  sys.Clock
}

// New monta o serviço sobre o banco da aplicação (BR-14).
func New(db *mongo.Database, clock sys.Clock) *Module {
	repo := store.New(db)
	svc := app.New(repo, clock)
	return &Module{repo: repo, svc: svc, client: app.NewClient(svc), clock: clock}
}

var _ gateway.Module = (*Module)(nil)

// Mount registra as rotas HTTP do catálogo no gateway (§5.4).
func (m *Module) Mount(r *gateway.Router) { httpapi.New(m.svc).Mount(r) }

// Client devolve o CurriculumClient para outros serviços (RF-CU-06).
func (m *Module) Client() api.CurriculumClient { return m.client }

// EnsureIndexes cria os índices das collections curr_* (BR-15).
func (m *Module) EnsureIndexes(ctx context.Context) error { return m.repo.EnsureIndexes(ctx) }

// SeedResult conta o que o seed inseriu.
type SeedResult = seed.Result

// Seed insere o que falta do catálogo embutido (BR-18, BR-19).
func (m *Module) Seed(ctx context.Context) (SeedResult, error) {
	return seed.Run(ctx, m.repo, m.clock)
}
