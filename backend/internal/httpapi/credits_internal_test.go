package httpapi

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// SPEC-018 CR-01: rota de IA com funcionalidade sem peso não sobe. Montar o
// Handler (feito por todos os testes de contrato) prova que as rotas atuais têm peso.
func TestMustWeightPanicsOnUnweightedFeature(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("funcionalidade sem peso deveria derrubar a montagem das rotas")
		}
	}()
	mustWeight(usage.FeatureUnknown)
}
