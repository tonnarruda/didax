// Package archtest verifica as regras de fronteira entre serviços
// (SPEC-001 §3.2, AR-01..AR-06, DO-01) e o isolamento do SDK da Anthropic
// (SPEC-004 AR-11).
//
// Check é uma função pura sobre o grafo de imports e os literais string, para
// que as regras sejam testadas com grafos sintéticos (AC-17). O carregamento do
// código real fica em load.go e roda em archtest_test.go (AC-14).
package archtest

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Graph mapeia cada pacote do módulo (caminho relativo, ex. "services/school/internal/app")
// para tudo o que ele importa, inclusive nos testes. Imports do próprio módulo
// também em caminho relativo; os de fora (stdlib e terceiros) como estão.
type Graph map[string][]string

// Literal é um literal string encontrado no código de um pacote.
type Literal struct {
	Value string
	Pos   string // arquivo:linha
}

// Literals mapeia pacote relativo → literais string do pacote (inclusive testes).
type Literals map[string][]Literal

// Violation é uma quebra de regra.
type Violation struct {
	Rule    string
	Package string
	Detail  string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s em %s: %s", v.Rule, v.Package, v.Detail)
}

// ServicePrefixes liga a pasta do serviço ao prefixo das suas collections (PRD §3).
// Serviço novo precisa entrar aqui, senão AR-05 acusa.
var ServicePrefixes = map[string]string{
	"identity":       "id_",
	"curriculum":     "curr_",
	"school":         "sch_",
	"billing":        "bill_",
	"pedagogical-ai": "ai_",
}

// collectionLiteral casa um literal que parece nome de collection de algum serviço.
var collectionLiteral = regexp.MustCompile(`^(id|curr|sch|bill|ai)_[a-z_]+$`)

// Check aplica AR-01..AR-06 e AR-11. Cada import proibido gera uma violação só, da
// primeira regra que casar na ordem AR-02, AR-03, AR-01, AR-04, AR-06, AR-11. O resultado sai
// ordenado por pacote, regra e detalhe.
func Check(graph Graph, literals Literals) []Violation {
	roots := moduleRoots(graph)
	var out []Violation
	for pkg, imports := range graph {
		for _, imp := range imports {
			if v, bad := checkImport(pkg, imp, roots); bad {
				out = append(out, v)
			}
		}
	}
	for pkg, lits := range literals {
		out = append(out, checkLiterals(pkg, lits)...)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Detail < b.Detail
	})
	return out
}

func checkImport(pkg, imp string, roots map[string]bool) (Violation, bool) {
	impService, impRest, impIsService := splitService(imp)
	pkgService, pkgRest, pkgIsService := splitService(pkg)

	// AR-02: shared não importa services nem gateway.
	if under(pkg, "shared") && (impIsService || under(imp, "gateway")) {
		return Violation{"AR-02", pkg, "shared importa " + imp}, true
	}
	// AR-03: gateway não importa services.
	if under(pkg, "gateway") && impIsService {
		return Violation{"AR-03", pkg, "gateway importa " + imp}, true
	}
	// AR-01: entre serviços, só o pacote api (e subpacotes) do outro.
	if pkgIsService && impIsService && pkgService != impService && !isAPI(impRest) {
		return Violation{"AR-01", pkg, fmt.Sprintf("serviço %s importa %s (só %s/api é permitido)", pkgService, imp, "services/"+impService)}, true
	}
	// AR-04: o api de um serviço importa só stdlib e shared.
	if pkgIsService && isAPI(pkgRest) && !isStdlib(imp, roots) && !under(imp, "shared") {
		return Violation{"AR-04", pkg, "api importa " + imp + " (só stdlib e shared)"}, true
	}
	// AR-06: o pacote raiz de um serviço só é importado por cmd/ ou pelo próprio serviço.
	if impIsService && impRest == "" && !under(pkg, "cmd") && !(pkgIsService && pkgService == impService) {
		return Violation{"AR-06", pkg, "importa o módulo " + imp + " (só cmd/ monta serviços)"}, true
	}
	// AR-11 (SPEC-004): só o adaptador llm conhece o SDK da Anthropic; o resto usa a porta Generator.
	if under(imp, AnthropicSDK) && pkg != AnthropicAdapter {
		return Violation{"AR-11", pkg, "importa o SDK da Anthropic " + imp + " (só " + AnthropicAdapter + ")"}, true
	}
	return Violation{}, false
}

// AnthropicSDK é o módulo do SDK (todas as versões: /v2, /v3...); AnthropicAdapter,
// o único pacote que pode importá-lo (SPEC-004 AR-11).
const (
	AnthropicSDK     = "github.com/anthropics/anthropic-sdk-go"
	AnthropicAdapter = "services/pedagogical-ai/internal/llm"
)

func checkLiterals(pkg string, lits []Literal) []Violation {
	service, _, ok := splitService(pkg)
	if !ok {
		return nil
	}
	own, known := ServicePrefixes[service]
	if !known {
		return []Violation{{"AR-05", pkg, fmt.Sprintf("serviço %q sem prefixo de collection em ServicePrefixes", service)}}
	}
	var out []Violation
	for _, l := range lits {
		if collectionLiteral.MatchString(l.Value) && !strings.HasPrefix(l.Value, own) {
			out = append(out, Violation{"AR-05", pkg, fmt.Sprintf("%s cita a collection %q de outro serviço", l.Pos, l.Value)})
		}
	}
	return out
}

// splitService separa "services/<nome>/<resto>" em (nome, resto, true).
func splitService(p string) (name, rest string, ok bool) {
	after, found := strings.CutPrefix(p, "services/")
	if !found || after == "" {
		return "", "", false
	}
	name, rest, _ = strings.Cut(after, "/")
	return name, rest, true
}

func isAPI(rest string) bool { return rest == "api" || strings.HasPrefix(rest, "api/") }

func under(p, root string) bool { return p == root || strings.HasPrefix(p, root+"/") }

// knownRoots são as pastas de primeiro nível do módulo. Valem mesmo quando o grafo
// não tem pacote nelas (grafos sintéticos).
var knownRoots = []string{"services", "shared", "gateway", "cmd", "archtest", "config"}

// moduleRoots junta knownRoots às pastas de primeiro nível dos pacotes do grafo,
// para que pacote novo do módulo nunca passe por biblioteca padrão.
func moduleRoots(graph Graph) map[string]bool {
	roots := map[string]bool{}
	for _, r := range knownRoots {
		roots[r] = true
	}
	for pkg := range graph {
		first, _, _ := strings.Cut(pkg, "/")
		roots[first] = true
	}
	return roots
}

// isStdlib: a biblioteca padrão não tem ponto no primeiro elemento do caminho e
// não é pasta do módulo (pacotes do módulo chegam aqui em caminho relativo).
func isStdlib(p string, roots map[string]bool) bool {
	first, _, _ := strings.Cut(p, "/")
	return !strings.Contains(first, ".") && !roots[first]
}
