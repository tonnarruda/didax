package ai

import "context"

// Route é o provedor e o modelo escolhidos para uma tarefa (DIDAX-RF-001).
// Campo vazio cai no padrão: provedor do motor, modelo do prompt ou AI_MODEL.
type Route struct {
	Provider string
	Model    string
}

// RouteSource dá a rota de cada tarefa, configurada no backoffice. A troca vale
// sem deploy; a fonte decide quanto tempo guarda em memória.
type RouteSource interface {
	RouteFor(ctx context.Context, task string) (Route, bool)
}

// SetRoutes liga a configuração por tarefa. nil usa só os padrões.
func (c *Engine) SetRoutes(r RouteSource) *Engine {
	c.routes = r
	return c
}

func (c *Engine) route(task string) (Route, bool) {
	if c.routes == nil {
		return Route{}, false
	}
	return c.routes.RouteFor(context.Background(), task)
}

// ProviderIDs lista os provedores configurados no motor.
func (c *Engine) ProviderIDs() []string { return c.providers.IDs() }
