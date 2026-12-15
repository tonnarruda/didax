// Package pedagogicalai é o pedagogical-ai-service montado (SPEC-004): carteira de
// créditos, plano de aula com IA e medição de custo. Só o cmd/ importa este pacote
// (AR-06). Collections com o prefixo ai_ (AR-05).
package pedagogicalai

import (
	"context"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/app"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/httpapi"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Deps são os clients dos outros serviços (só as interfaces públicas, AR-01).
type Deps struct {
	School     schoolapi.SchoolClient
	Billing    billingapi.BillingClient
	Curriculum curriculumapi.CurriculumClient
	Identity   identityapi.IdentityClient
}

// Module é o serviço montado.
type Module struct {
	ai      config.AI
	repo    *store.Repo
	svc     *app.Service
	sweeper *app.Sweeper
}

// New monta o serviço. Sem chave, ou com a API real bloqueada fora de produção
// (NF-11), não há gerador: as ações respondem 503 sem reservar nada (§4.4).
func New(db *mongo.Database, clock sys.Clock, ai config.AI, deps Deps) *Module {
	repo := store.New(db)
	var gen llm.Generator
	if ai.Enabled() {
		gen = llm.NewClaude(llm.Config{APIKey: ai.APIKey, Model: ai.Model, Effort: ai.Effort, MaxTokens: ai.MaxTokens,
			Timeout: ai.Timeout, BaseURL: ai.BaseURL})
	}
	svc := app.New(app.Deps{Repo: repo, School: deps.School, Billing: deps.Billing, Curriculum: deps.Curriculum,
		Identity: deps.Identity, Generator: gen, Clock: clock, IDs: sys.ObjectIDGen{}, Timeout: ai.Timeout})
	return &Module{ai: ai, repo: repo, svc: svc, sweeper: app.NewSweeper(svc, 0)}
}

var _ gateway.Module = (*Module)(nil)

// Mount registra as rotas /api/v1/ai/** e as do backoffice da carteira (§6).
func (m *Module) Mount(r *gateway.Router) { httpapi.New(m.svc).Mount(r) }

// EnsureIndexes cria os índices das collections ai_* (§5).
func (m *Module) EnsureIndexes(ctx context.Context) error { return m.repo.EnsureIndexes(ctx) }

// Subscribe assina o SchoolCreated (carteira) e o SubscriptionUpdated (cota).
func (m *Module) Subscribe(bus events.Bus) { m.svc.Subscribe(bus) }

// Start sobe o varredor de reservas esquecidas: no boot e a cada 5 min (BR-44).
func (m *Module) Start(ctx context.Context) { m.sweeper.Start(ctx) }

// Stop para o varredor e espera a rodada em andamento.
func (m *Module) Stop() { m.sweeper.Stop() }

// AIEnabled diz se a IA pode ser chamada.
func (m *Module) AIEnabled() bool { return m.ai.Enabled() }

// LogStatus diz no boot como a IA ficou, sem nunca mostrar a chave.
func (m *Module) LogStatus(log *slog.Logger) {
	switch {
	case m.ai.RealCallsBlocked:
		log.Warn("IA desligada: chamada à API real da Anthropic bloqueada fora de produção (NF-11); "+
			"use o mock (make run-jwt-mock) ou AI_ALLOW_REAL_CALLS=true com autorização", "model", m.ai.Model)
	case !m.ai.Enabled():
		log.Warn("IA desligada: sem ANTHROPIC_API_KEY; as ações de IA respondem 503")
	case !m.ai.RealAPI():
		log.Info("IA ligada no mock local", "base_url", m.ai.BaseURL, "model", m.ai.Model)
	default:
		log.Info("IA ligada na API da Anthropic", "model", m.ai.Model, "allow_real_calls", m.ai.AllowRealCalls)
	}
}
