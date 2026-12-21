package httpapi

import (
	"net/http"
	"strconv"
	"time"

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
	Providers       []AIProviderInfo
	DefaultProvider string
	DefaultModel    string
	Tasks           []AITaskModelInfo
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
	// Routed: o modelo vem da configuração do backoffice.
	Routed bool `json:"routed"`
}

// SetAICatalog registra o que a API sabe da IA, para o backoffice.
func (s *Server) SetAICatalog(info AICatalogInfo) *Server {
	s.aiCatalog = info
	return s
}

func (s *Server) registerBackofficeAICatalog(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/ai/catalog", s.operatorCan(operator.PermAIProvidersRead, s.boAICatalog))
}

func (s *Server) boAICatalog(w http.ResponseWriter, r *http.Request) {
	providers := make([]aiProviderJSON, 0, len(s.aiCatalog.Providers))
	for _, p := range s.aiCatalog.Providers {
		providers = append(providers, aiProviderJSON{
			ID: p.ID, Name: p.Name, Integrated: p.Integrated, Active: p.Active,
			CredentialEnv: p.CredentialEnv, CredentialConfigured: p.CredentialConfigured,
		})
	}
	// Preços e rotas vêm do cadastro do backoffice; a tarefa mostra o modelo
	// efetivo (rota, se houver; senão o padrão do código).
	book, err := s.backoffice.PriceBook(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	prices := make([]aiModelPriceJSON, 0)
	for _, p := range book.Current(usage.Day(time.Now())) {
		prices = append(prices, aiModelPriceJSON{
			Provider: p.Provider, Model: p.Model, Unit: "1M tokens", Currency: "USD",
			Input: p.Input, Output: p.Output, CacheRead: p.CacheRead, CacheWrite: p.CacheWrite,
		})
		if p.LongPrompt != nil {
			prices = append(prices, aiModelPriceJSON{
				Provider: p.Provider, Model: p.Model, Tier: "prompt>" + strconv.FormatInt(p.LongPromptAbove/1000, 10) + "k", Unit: "1M tokens", Currency: "USD",
				Input: p.LongPrompt.Input, Output: p.LongPrompt.Output, CacheRead: p.LongPrompt.CacheRead, CacheWrite: p.LongPrompt.CacheWrite,
			})
		}
	}
	cur, _, err := s.backoffice.AIRoutes(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	tasks := make([]aiTaskJSON, 0, len(s.aiCatalog.Tasks))
	for _, t := range s.aiCatalog.Tasks {
		j := aiTaskJSON{Task: t.Task, Provider: s.aiCatalog.DefaultProvider, Model: t.Model, Default: t.Default}
		if rt, ok := cur.Routes[t.Task]; ok {
			j.Provider, j.Model, j.Default, j.Routed = rt.Provider, rt.Model, false, true
		}
		tasks = append(tasks, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"providers":     providers,
		"default_model": s.aiCatalog.DefaultModel,
		"prices":        prices,
		"prices_source": "Cadastro de preços do backoffice (IA › Preços dos modelos). O custo de cada chamada é gravado na hora, pelo preço em vigor; um preço novo não recalcula o histórico.",
		"tasks":         tasks,
	})
}
