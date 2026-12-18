package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Catálogo de IA do backoffice (DIDAX-BACKOFFICE-001 §3.5), só leitura. A
// fonte é a configuração e o código que a API já usa: não há segunda tabela.
// Cadastro de provedores, preços versionados no banco e associação editável
// dependem da refatoração multi-provedor (DIDAX-RF-001).

// AIProviderInfo descreve um provedor do catálogo. A credencial nunca sai
// daqui: só o nome da variável de ambiente e se ela está preenchida.
type AIProviderInfo struct {
	ID                   string
	Name                 string
	Integrated           bool
	Active               bool
	CredentialEnv        string
	CredentialConfigured bool
}

// AITaskModelInfo é o modelo que uma funcionalidade de IA usa.
type AITaskModelInfo struct {
	Task    string
	Model   string
	Default bool
}

// AICatalogInfo é o que a API sabe da IA ao subir.
type AICatalogInfo struct {
	Providers    []AIProviderInfo
	DefaultModel string
	Tasks        []AITaskModelInfo
}

type aiProviderJSON struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Integrated           bool   `json:"integrated"`
	Active               bool   `json:"active"`
	CredentialEnv        string `json:"credential_env,omitempty"`
	CredentialConfigured bool   `json:"credential_configured"`
}

type aiModelPriceJSON struct {
	Provider   string  `json:"provider"`
	Model      string  `json:"model"`
	Tier       string  `json:"tier,omitempty"`
	Unit       string  `json:"unit"`
	Currency   string  `json:"currency"`
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cache_read"`
	CacheWrite float64 `json:"cache_write"`
}

type aiTaskJSON struct {
	Task     string `json:"task"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Default  bool   `json:"default"`
}

// SetAICatalog registra o que a API sabe da IA, para o backoffice.
func (s *Server) SetAICatalog(info AICatalogInfo) *Server {
	s.aiCatalog = info
	return s
}

func (s *Server) registerBackofficeAICatalog(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/ai/catalog", s.operatorCan(operator.PermAIConfig, s.boAICatalog))
}

func (s *Server) boAICatalog(w http.ResponseWriter, _ *http.Request) {
	providers := make([]aiProviderJSON, 0, len(s.aiCatalog.Providers))
	for _, p := range s.aiCatalog.Providers {
		providers = append(providers, aiProviderJSON{
			ID: p.ID, Name: p.Name, Integrated: p.Integrated, Active: p.Active,
			CredentialEnv: p.CredentialEnv, CredentialConfigured: p.CredentialConfigured,
		})
	}
	prices := make([]aiModelPriceJSON, 0)
	for _, p := range usage.PriceList() {
		prices = append(prices, aiModelPriceJSON{
			Provider: "anthropic", Model: p.Model, Tier: p.Tier, Unit: "1M tokens", Currency: "USD",
			Input: p.Input, Output: p.Output, CacheRead: p.CacheRead, CacheWrite: p.CacheWrite,
		})
	}
	tasks := make([]aiTaskJSON, 0, len(s.aiCatalog.Tasks))
	for _, t := range s.aiCatalog.Tasks {
		tasks = append(tasks, aiTaskJSON{Task: t.Task, Provider: "anthropic", Model: t.Model, Default: t.Default})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"providers":     providers,
		"default_model": s.aiCatalog.DefaultModel,
		"prices":        prices,
		"prices_source": "Tabela de preços de lista da Anthropic no código da API (consulta de " + usage.PriceListDate + "). O custo de cada chamada é gravado na hora; mudar a tabela não recalcula o histórico.",
		"tasks":         tasks,
	})
}
