package school

import (
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Module é um módulo pago que a escola contrata (SPEC-022 MD-01). O Core não
// é módulo: é o que sobra com a lista vazia.
type Module string

const (
	// ModuleEngajamento: materiais, quizzes e partidas ao vivo.
	ModuleEngajamento Module = "engajamento"
	// ModuleFamilia: portal e cadastro de responsáveis.
	ModuleFamilia Module = "familia"
	// ModuleVidaEscolar: frequência e boletim.
	ModuleVidaEscolar Module = "vida_escolar"
	// ModuleFluencia: Letramento (hoje, a fluência leitora; leitura e escrita a caminho).
	ModuleFluencia Module = "fluencia"
)

var allModules = []Module{ModuleEngajamento, ModuleFamilia, ModuleVidaEscolar, ModuleFluencia}

// AllModules devolve os módulos em ordem fixa. A lista é nova a cada chamada.
func AllModules() []Module {
	return append([]Module(nil), allModules...)
}

// Valid indica se o módulo é conhecido.
func (m Module) Valid() bool {
	for _, x := range allModules {
		if m == x {
			return true
		}
	}
	return false
}

// Níveis vendidos (MD-03, apresentação comercial de dez/2026): o Core, produto
// principal, e o Gestão, que traz tudo do Core mais Engajamento, portal dos
// responsáveis e Vida escolar. O Letramento (ModuleFluencia) fica fora da
// escada: é vendido à parte e se soma a qualquer nível (WithFluency). A escola
// guarda a lista de módulos, nunca o nome do nível.
const (
	PackageCore   = "core"
	PackageGestao = "gestao"
)

// PackageNames devolve os níveis do menor para o maior.
func PackageNames() []string {
	return []string{PackageCore, PackageGestao}
}

// PackageModules devolve os módulos de um nível, sem o Letramento. ok é
// falso para nível desconhecido. Core devolve lista vazia, nunca nil.
func PackageModules(name string) (mods []Module, ok bool) {
	switch name {
	case PackageCore:
		return []Module{}, true
	case PackageGestao:
		return []Module{ModuleEngajamento, ModuleFamilia, ModuleVidaEscolar}, true
	}
	return nil, false
}

// LegacyPackage traduz o nome de um nível da escada antiga (Essencial,
// Engajamento, Vida escolar) para o atual. ok falso: nome atual, ou nível
// antigo sem equivalente (Engajamento sozinho não é mais vendido).
func LegacyPackage(name string) (current string, ok bool) {
	switch name {
	case "essencial":
		return PackageCore, true
	case "vida_escolar":
		return PackageGestao, true
	}
	return "", false
}

// WithFluency soma o Letramento (módulo fluencia), vendido à parte, aos módulos de um
// nível. A lista volta nova e na ordem de AllModules.
func WithFluency(mods []Module) []Module {
	out := append(append([]Module{}, mods...), ModuleFluencia)
	norm, _ := NormalizeModules(out)
	return norm
}

// NormalizeModules confere e ordena a lista na ordem de AllModules, sem
// repetição. nil continua nil (escola anterior à SPEC-022); qualquer outra
// lista, inclusive vazia, volta não nil.
func NormalizeModules(mods []Module) ([]Module, error) {
	if mods == nil {
		return nil, nil
	}
	seen := make(map[Module]bool, len(mods))
	out := make([]Module, 0, len(mods))
	for _, m := range mods {
		if !m.Valid() {
			return nil, lessonplan.Invalid("módulo desconhecido: "+string(m),
				lessonplan.FieldError{Field: "modules", Reason: "invalid"})
		}
		if seen[m] {
			continue
		}
		seen[m] = true
		out = append(out, m)
	}
	sort.SliceStable(out, func(i, j int) bool { return moduleRank(out[i]) < moduleRank(out[j]) })
	return out, nil
}

func moduleRank(m Module) int {
	for i, x := range allModules {
		if m == x {
			return i
		}
	}
	return len(allModules)
}

// HasModule diz se o módulo está ligado (MD-02). Lista nil = escola gravada
// antes da SPEC-022 = todos ligados; lista vazia = só o Essencial.
func (s School) HasModule(m Module) bool {
	if s.Modules == nil {
		return m.Valid()
	}
	for _, x := range s.Modules {
		if x == m {
			return true
		}
	}
	return false
}

// EnabledModules devolve a lista explícita dos módulos ligados: nil vira
// AllModules. Para a sessão e para o backoffice, que nunca mostram "ausente".
func (s School) EnabledModules() []Module {
	if s.Modules == nil {
		return AllModules()
	}
	return append([]Module{}, s.Modules...)
}

// SetModules troca a lista de módulos. nil não é aceito: quem grava decide.
func (s *School) SetModules(mods []Module) error {
	if mods == nil {
		mods = []Module{}
	}
	norm, err := NormalizeModules(mods)
	if err != nil {
		return err
	}
	s.Modules = norm
	return nil
}
