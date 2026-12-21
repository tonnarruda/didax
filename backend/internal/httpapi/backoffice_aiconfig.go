package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Configuração de IA multi-provedor (DIDAX-RF-001): preços dos modelos e
// provedor/modelo de cada funcionalidade, editáveis no backoffice.

type ratesJSON struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cache_read"`
	CacheWrite float64 `json:"cache_write"`
}

type modelPriceJSON struct {
	ID              string     `json:"id"`
	Provider        string     `json:"provider"`
	Model           string     `json:"model"`
	Unit            string     `json:"unit"`
	Currency        string     `json:"currency"`
	Rates           ratesJSON  `json:"rates"`
	LongPromptAbove int64      `json:"long_prompt_above,omitempty"`
	LongPrompt      *ratesJSON `json:"long_prompt,omitempty"`
	ValidFrom       string     `json:"valid_from"`
	Note            string     `json:"note,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	CreatedBy       string     `json:"created_by"`
}

type modelPriceRequest struct {
	Provider        string     `json:"provider"`
	Model           string     `json:"model"`
	Rates           ratesJSON  `json:"rates"`
	LongPromptAbove int64      `json:"long_prompt_above"`
	LongPrompt      *ratesJSON `json:"long_prompt"`
	ValidFrom       string     `json:"valid_from"`
	Note            string     `json:"note"`
}

type routeJSON struct {
	Task     string `json:"task"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

type routeTableJSON struct {
	Version int         `json:"version"`
	At      *time.Time  `json:"at,omitempty"`
	By      string      `json:"by,omitempty"`
	Note    string      `json:"note,omitempty"`
	Routes  []routeJSON `json:"routes"`
}

type routesRequest struct {
	BaseVersion int         `json:"base_version"`
	Routes      []routeJSON `json:"routes"`
	Note        string      `json:"note"`
}

func (s *Server) registerBackofficeAIConfig(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/ai/prices", s.operatorCan(operator.PermAIProvidersRead, s.boModelPrices))
	mux.HandleFunc("POST /v1/backoffice/ai/prices", s.operatorCan(operator.PermAIProvidersWrite, s.boAddModelPrice))
	mux.HandleFunc("GET /v1/backoffice/ai/routes", s.operatorCan(operator.PermAIProvidersRead, s.boAIRoutes))
	mux.HandleFunc("PUT /v1/backoffice/ai/routes", s.operatorCan(operator.PermAIProvidersWrite, s.boSaveAIRoutes))
}

func toRatesJSON(r usage.Rates) ratesJSON {
	return ratesJSON{Input: r.Input, Output: r.Output, CacheRead: r.CacheRead, CacheWrite: r.CacheWrite}
}

func (r ratesJSON) domain() usage.Rates {
	return usage.Rates{Input: r.Input, Output: r.Output, CacheRead: r.CacheRead, CacheWrite: r.CacheWrite}
}

func toModelPriceJSON(p modelprice.Price) modelPriceJSON {
	j := modelPriceJSON{ID: p.ID, Provider: p.Provider, Model: p.Model, Unit: "1M tokens", Currency: "USD",
		Rates: toRatesJSON(p.Rates), LongPromptAbove: p.LongPromptAbove, ValidFrom: p.ValidFrom, Note: p.Note,
		CreatedAt: p.CreatedAt.UTC(), CreatedBy: p.CreatedBy}
	if p.LongPrompt != nil {
		lp := toRatesJSON(*p.LongPrompt)
		j.LongPrompt = &lp
	}
	return j
}

func toRouteTableJSON(t airoute.Table) routeTableJSON {
	j := routeTableJSON{Version: t.Version, By: t.By, Note: t.Note, Routes: []routeJSON{}}
	if !t.At.IsZero() {
		at := t.At.UTC()
		j.At = &at
	}
	for _, task := range airoute.SortedTasks(t.Routes) {
		a := t.Routes[task]
		j.Routes = append(j.Routes, routeJSON{Task: task, Provider: a.Provider, Model: a.Model})
	}
	return j
}

func (s *Server) boModelPrices(w http.ResponseWriter, r *http.Request) {
	book, err := s.backoffice.PriceBook(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	today := usage.Day(time.Now())
	current, history := []modelPriceJSON{}, []modelPriceJSON{}
	for _, p := range book.Current(today) {
		current = append(current, toModelPriceJSON(p))
	}
	for _, p := range book.History() {
		history = append(history, toModelPriceJSON(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"current": current, "history": history, "providers": s.backoffice.AIProviders(),
		"note": "O custo de cada chamada é gravado na hora, pelo preço em vigor: um preço novo só vale da vigência em diante.",
	})
}

func (s *Server) boAddModelPrice(w http.ResponseWriter, r *http.Request) {
	var req modelPriceRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p := modelprice.Price{Provider: req.Provider, Model: req.Model, Rates: req.Rates.domain(),
		LongPromptAbove: req.LongPromptAbove, ValidFrom: req.ValidFrom, Note: req.Note}
	if req.LongPrompt != nil {
		lp := req.LongPrompt.domain()
		p.LongPrompt = &lp
	}
	saved, err := s.backoffice.AddModelPrice(r.Context(), p)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toModelPriceJSON(*saved))
}

func (s *Server) boAIRoutes(w http.ResponseWriter, r *http.Request) {
	cur, hist, err := s.backoffice.AIRoutes(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	book, err := s.backoffice.PriceBook(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	history := make([]routeTableJSON, 0, len(hist))
	for _, t := range hist {
		history = append(history, toRouteTableJSON(t))
	}
	// Modelos que podem ser escolhidos: os com preço vigente, por provedor configurado.
	configured := map[string]bool{}
	for _, p := range s.backoffice.AIProviders() {
		configured[p] = true
	}
	models := map[string][]string{}
	for _, p := range book.Current(usage.Day(time.Now())) {
		if configured[p.Provider] {
			models[p.Provider] = append(models[p.Provider], p.Model)
		}
	}
	tasks := make([]map[string]any, 0, len(s.aiCatalog.Tasks))
	for _, t := range s.aiCatalog.Tasks {
		tasks = append(tasks, map[string]any{"task": t.Task, "default_provider": s.aiCatalog.DefaultProvider, "default_model": t.Model, "default_from_env": t.Default})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"current": toRouteTableJSON(cur), "history": history, "tasks": tasks,
		"providers": s.backoffice.AIProviders(), "models": models,
	})
}

func (s *Server) boSaveAIRoutes(w http.ResponseWriter, r *http.Request) {
	var req routesRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	routes := make(map[string]airoute.Assignment, len(req.Routes))
	for _, rt := range req.Routes {
		routes[rt.Task] = airoute.Assignment{Provider: rt.Provider, Model: rt.Model}
	}
	t, err := s.backoffice.SaveAIRoutes(r.Context(), req.BaseVersion, routes, req.Note)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRouteTableJSON(t))
}
