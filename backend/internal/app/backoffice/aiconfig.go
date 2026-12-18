package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Configuração de IA pelo backoffice (DIDAX-RF-001): preço de cada modelo por
// provedor e provedor/modelo de cada funcionalidade. Tudo versionado e auditado.

// DefaultAIProvider é o provedor dos preços migrados do código e dos
// registros de uso anteriores ao campo provider.
const DefaultAIProvider = "anthropic"

// SetAIOptions informa as tarefas de IA existentes e os provedores com
// credencial configurada neste servidor (só eles podem ser escolhidos).
func (s *Service) SetAIOptions(tasks, providers []string) *Service {
	s.aiTasks = map[string]bool{}
	for _, t := range tasks {
		s.aiTasks[t] = true
	}
	s.aiProviders = map[string]bool{}
	for _, p := range providers {
		s.aiProviders[p] = true
	}
	return s
}

// AIProviders lista os provedores configurados, em ordem.
func (s *Service) AIProviders() []string {
	out := make([]string, 0, len(s.aiProviders))
	for p := range s.aiProviders {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// EnsureModelPriceSeed cria o cadastro a partir da tabela do código, uma vez,
// quando ele está vazio.
func (s *Service) EnsureModelPriceSeed(ctx context.Context) error {
	if s.prices == nil {
		return nil
	}
	list, err := s.prices.ListModelPrices(ctx)
	if err != nil || len(list) > 0 {
		return err
	}
	seed := modelprice.Seed(DefaultAIProvider, s.clock.Now())
	for i := range seed {
		seed[i].ID = s.ids.NewID("mpr")
	}
	return s.prices.AppendModelPrices(ctx, seed)
}

// PriceBook é o cadastro de preços inteiro.
func (s *Service) PriceBook(ctx context.Context) (modelprice.Book, error) {
	if s.prices == nil {
		return modelprice.Book{}, nil
	}
	list, err := s.prices.ListModelPrices(ctx)
	if err != nil {
		return modelprice.Book{}, err
	}
	return modelprice.NewBook(list), nil
}

// AddModelPrice cadastra um preço que vale de validFrom em diante (hoje ou depois).
func (s *Service) AddModelPrice(ctx context.Context, p modelprice.Price) (*modelprice.Price, error) {
	if s.prices == nil {
		return nil, lessonplan.Internal("cadastro de preços indisponível", nil)
	}
	p.Provider, p.Model, p.Note = strings.TrimSpace(p.Provider), strings.TrimSpace(p.Model), strings.TrimSpace(p.Note)
	if p.ValidFrom == "" {
		p.ValidFrom = s.today()
	}
	if err := p.Validate(s.today()); err != nil {
		return nil, err
	}
	if !s.aiProviders[p.Provider] {
		return nil, lessonplan.Invalid("provedor não configurado neste servidor: "+p.Provider,
			lessonplan.FieldError{Field: "provider", Reason: "unknown_provider"})
	}
	book, err := s.PriceBook(ctx)
	if err != nil {
		return nil, err
	}
	p.ID, p.CreatedAt, p.CreatedBy = s.ids.NewID("mpr"), s.clock.Now(), OperatorFrom(ctx).Email
	if err := s.prices.AppendModelPrices(ctx, []modelprice.Price{p}); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("%s/%s: entrada %.4g, saída %.4g, cache lido %.4g, cache gravado %.4g US$/MTok a partir de %s",
		p.Provider, p.Model, p.Input, p.Output, p.CacheRead, p.CacheWrite, p.ValidFrom)
	if before, ok := book.On(p.Provider, p.Model, p.ValidFrom); ok {
		detail = fmt.Sprintf("%s (antes: entrada %.4g, saída %.4g)", detail, before.Input, before.Output)
	}
	return &p, s.record(ctx, operator.ActionModelPrice, "", p.Provider+"/"+p.Model, detail)
}

// AIRoutes devolve a configuração vigente (versão 0, vazia, quando nunca houve) e o histórico.
func (s *Service) AIRoutes(ctx context.Context) (airoute.Table, []airoute.Table, error) {
	if s.routes == nil {
		return airoute.Table{Routes: map[string]airoute.Assignment{}}, nil, nil
	}
	cur, err := s.routes.LatestAIRoutes(ctx)
	if err != nil {
		return airoute.Table{}, nil, err
	}
	if cur == nil {
		cur = &airoute.Table{Routes: map[string]airoute.Assignment{}}
	}
	hist, err := s.routes.ListAIRoutes(ctx, 50)
	if err != nil {
		return airoute.Table{}, nil, err
	}
	return *cur, hist, nil
}

// SaveAIRoutes grava uma versão nova da configuração. base é a versão que a
// tela leu: se outra foi gravada depois, 409. Só provedores configurados e
// modelos com preço vigente.
func (s *Service) SaveAIRoutes(ctx context.Context, base int, routes map[string]airoute.Assignment, note string) (airoute.Table, error) {
	if s.routes == nil {
		return airoute.Table{}, lessonplan.Internal("configuração de IA indisponível", nil)
	}
	routes = airoute.Normalize(routes)
	book, err := s.PriceBook(ctx)
	if err != nil {
		return airoute.Table{}, err
	}
	today := s.today()
	if err := airoute.Validate(routes, note, airoute.Options{
		Tasks: s.aiTasks, Providers: s.aiProviders,
		Priced: func(provider, model string) bool { _, ok := book.On(provider, model, today); return ok },
	}); err != nil {
		return airoute.Table{}, err
	}
	cur, _, err := s.AIRoutes(ctx)
	if err != nil {
		return airoute.Table{}, err
	}
	if base != cur.Version {
		return airoute.Table{}, lessonplan.Conflict(fmt.Sprintf(
			"a configuração mudou desde que você abriu a tela (agora está na versão %d): recarregue e confira antes de salvar", cur.Version))
	}
	if airoute.Same(routes, cur.Routes) {
		return airoute.Table{}, lessonplan.Invalid("nada mudou", lessonplan.FieldError{Field: "routes", Reason: "unchanged"})
	}
	t := airoute.Table{Version: cur.Version + 1, Routes: routes, At: s.clock.Now(), By: OperatorFrom(ctx).Email, Note: strings.TrimSpace(note)}
	if err := s.routes.InsertAIRoutes(ctx, t); err != nil {
		return airoute.Table{}, err
	}
	return t, s.record(ctx, operator.ActionAIRoutes, "", fmt.Sprintf("versão %d", t.Version), airoute.Diff(cur.Routes, routes))
}
