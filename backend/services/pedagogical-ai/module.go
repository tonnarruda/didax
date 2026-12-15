// Package pedagogicalai é o pedagogical-ai-service montado (SPEC-004): carteira de
// créditos, plano de aula com IA e medição de custo. Só o cmd/ importa este pacote
// (AR-06). Collections com o prefixo ai_ (AR-05).
package pedagogicalai

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Module é o serviço montado. Casos de uso, rotas e índices entram nas tasks
// seguintes da SPEC-004 (T-08 em diante).
type Module struct {
	db    *mongo.Database
	clock sys.Clock
	ai    config.AI
}

// New monta o serviço. Com ai.Enabled() falso, as ações de IA respondem 503 (§4.4).
func New(db *mongo.Database, clock sys.Clock, ai config.AI) *Module {
	return &Module{db: db, clock: clock, ai: ai}
}

var _ gateway.Module = (*Module)(nil)

// Mount registra as rotas HTTP (ainda nenhuma).
func (m *Module) Mount(*gateway.Router) {}

// EnsureIndexes cria os índices das collections ai_* (ainda nenhuma).
func (m *Module) EnsureIndexes(context.Context) error { return nil }

// AIEnabled diz se há chave para chamar a IA.
func (m *Module) AIEnabled() bool { return m.ai.Enabled() }
