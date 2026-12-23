package school

import (
	"context"
	"errors"
)

type modulesCtxKey struct{}

// WithModules guarda no contexto a escola da requisição, para os serviços
// que juntam conteúdo de vários módulos (home, biblioteca, resumo) deixarem
// de fora o que a escola não contratou (SPEC-022 MD-20 a MD-22).
func WithModules(ctx context.Context, s School) context.Context {
	return context.WithValue(ctx, modulesCtxKey{}, s.EnabledModules())
}

// ModuleEnabled diz se o módulo está ligado na escola do contexto. Contexto
// sem escola (testes, tarefas internas) vale "ligado": quem bloqueia de
// verdade é a rota (MD-10).
func ModuleEnabled(ctx context.Context, m Module) bool {
	mods, ok := ctx.Value(modulesCtxKey{}).([]Module)
	if !ok {
		return true
	}
	for _, x := range mods {
		if x == m {
			return true
		}
	}
	return false
}

// AnyModuleEnabled diz se algum dos recursos está ligado na escola do
// contexto. Lista vazia vale "ligado" (núcleo).
func AnyModuleEnabled(ctx context.Context, mods ...Module) bool {
	if len(mods) == 0 {
		return true
	}
	for _, m := range mods {
		if ModuleEnabled(ctx, m) {
			return true
		}
	}
	return false
}

// ModuleDisabledError é o recurso de um módulo fora do plano da escola. A
// API responde 403 module_disabled (MD-11).
type ModuleDisabledError struct{ Module Module }

func (e *ModuleDisabledError) Error() string { return "módulo desligado: " + string(e.Module) }

// ErrModuleDisabled devolve o erro do módulo desligado.
func ErrModuleDisabled(m Module) error { return &ModuleDisabledError{Module: m} }

// DisabledModule diz qual módulo o erro aponta, se for esse o erro.
func DisabledModule(err error) (Module, bool) {
	var e *ModuleDisabledError
	if errors.As(err, &e) {
		return e.Module, true
	}
	return "", false
}
