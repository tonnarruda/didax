package archtest

import (
	"path/filepath"
	"strings"
	"testing"
)

func rules(vs []Violation) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.Rule + "@" + v.Package
	}
	return out
}

func assertViolations(t *testing.T, got []Violation, want ...string) {
	t.Helper()
	g := rules(got)
	if strings.Join(g, ",") != strings.Join(want, ",") {
		t.Fatalf("violações:\n  obtidas: %v\n  quero:   %v\n  detalhe: %v", g, want, got)
	}
}

// AC-17: services/school/x importa a raiz de curriculum e shared/y importa gateway
// → exatamente 2 violações (AR-01 e AR-02).
func TestAC17SyntheticViolations(t *testing.T) {
	graph := Graph{
		"services/school/x": {"services/curriculum", "context"},
		"shared/y":          {"gateway"},
	}
	assertViolations(t, Check(graph, nil), "AR-01@services/school/x", "AR-02@shared/y")
}

func TestImportRules(t *testing.T) {
	cases := []struct {
		name string
		pkg  string
		imp  string
		want string // "" = permitido
	}{
		// AR-01
		{"serviço importa api de outro", "services/school/internal/app", "services/curriculum/api", ""},
		{"serviço importa subpacote de api de outro", "services/school/internal/app", "services/curriculum/api/dto", ""},
		{"serviço importa raiz de outro", "services/school/internal/app", "services/curriculum", "AR-01"},
		{"serviço importa internal de outro", "services/school/internal/app", "services/curriculum/internal/store", "AR-01"},
		{"serviço importa pacote parecido com api", "services/school/x", "services/curriculum/apiv2", "AR-01"},
		{"serviço importa o próprio internal", "services/school/internal/httpapi", "services/school/internal/app", ""},
		{"serviço importa shared", "services/school/internal/app", "shared/errs", ""},
		// AR-02
		{"shared importa serviço", "shared/events", "services/billing/api", "AR-02"},
		{"shared importa gateway", "shared/httpx", "gateway", "AR-02"},
		{"shared importa subpacote de gateway", "shared/httpx", "gateway/auth", "AR-02"},
		{"shared importa shared", "shared/httpx", "shared/errs", ""},
		{"pacote com prefixo parecido com shared", "sharedx", "services/billing/api", ""},
		// AR-03
		{"gateway importa api de serviço", "gateway", "services/curriculum/api", "AR-03"},
		{"gateway importa raiz de serviço", "gateway/router", "services/curriculum", "AR-03"},
		{"gateway importa shared", "gateway", "shared/reqctx", ""},
		// AR-04
		{"api importa stdlib", "services/curriculum/api", "context", ""},
		{"api importa shared", "services/curriculum/api", "shared/errs", ""},
		{"api importa terceiro", "services/curriculum/api", "go.mongodb.org/mongo-driver/v2/bson", "AR-04"},
		{"api importa o próprio internal", "services/curriculum/api", "services/curriculum/internal/domain", "AR-04"},
		{"api importa a própria raiz", "services/curriculum/api", "services/curriculum", "AR-04"},
		{"api importa api de outro serviço", "services/school/api", "services/curriculum/api", "AR-04"},
		{"subpacote de api importa terceiro", "services/curriculum/api/dto", "github.com/x/y", "AR-04"},
		{"api importa config do módulo", "services/curriculum/api", "config", "AR-04"},
		// AR-06
		{"cmd importa raiz de serviço", "cmd/api", "services/curriculum", ""},
		{"teste do próprio serviço importa a raiz", "services/curriculum/internal/httpapi", "services/curriculum", ""},
		{"archtest importa raiz de serviço", "archtest", "services/curriculum", "AR-06"},
		{"outro pacote importa raiz de serviço", "tools/x", "services/school", "AR-06"},
		// AR-11 (SPEC-004)
		{"adaptador llm importa o SDK", "services/pedagogical-ai/internal/llm", "github.com/anthropics/anthropic-sdk-go/v2", ""},
		{"subpacote do SDK no adaptador", "services/pedagogical-ai/internal/llm", "github.com/anthropics/anthropic-sdk-go/v2/option", ""},
		{"caso de uso importa o SDK", "services/pedagogical-ai/internal/app", "github.com/anthropics/anthropic-sdk-go/v2", "AR-11"},
		{"raiz do serviço importa o SDK", "services/pedagogical-ai", "github.com/anthropics/anthropic-sdk-go/v2/option", "AR-11"},
		{"cmd importa o SDK", "cmd/mock-anthropic", "github.com/anthropics/anthropic-sdk-go", "AR-11"},
		{"outro serviço importa o SDK", "services/school/internal/app", "github.com/anthropics/anthropic-sdk-go/v3", "AR-11"},
		{"módulo de nome parecido", "services/school/internal/app", "github.com/anthropics/anthropic-sdk-go-extra", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Check(Graph{c.pkg: {c.imp}}, nil)
			if c.want == "" {
				assertViolations(t, got)
				return
			}
			assertViolations(t, got, c.want+"@"+c.pkg)
		})
	}
}

func TestLiteralRules(t *testing.T) {
	lits := Literals{
		"services/school/internal/store": {
			{Value: "sch_class_groups", Pos: "a.go:1"},       // próprio
			{Value: "curr_bncc_skills", Pos: "a.go:2"},       // outro serviço
			{Value: "id_users", Pos: "a.go:3"},               // outro serviço
			{Value: "bncc_skills", Pos: "a.go:4"},            // sem prefixo de serviço: fora da regra
			{Value: "curr_Subjects", Pos: "a.go:5"},          // maiúscula: não casa o padrão
			{Value: "o código curr_subjects", Pos: "a.go:6"}, // frase: não casa o padrão
		},
		"shared/mongox": {{Value: "curr_subjects", Pos: "b.go:1"}}, // fora de services: regra não se aplica
	}
	got := Check(nil, lits)
	assertViolations(t, got, "AR-05@services/school/internal/store", "AR-05@services/school/internal/store")
	if !strings.Contains(got[0].Detail+got[1].Detail, "curr_bncc_skills") || !strings.Contains(got[0].Detail+got[1].Detail, "id_users") {
		t.Fatalf("detalhes sem os literais: %v", got)
	}
}

// Pasta nova do módulo, fora de knownRoots, não passa por biblioteca padrão.
func TestNewModuleRootIsNotStdlib(t *testing.T) {
	graph := Graph{
		"services/curriculum/api": {"tools/clock", "time"},
		"tools/clock":             {"time"},
	}
	assertViolations(t, Check(graph, nil), "AR-04@services/curriculum/api")
}

func TestUnknownServiceNeedsPrefix(t *testing.T) {
	got := Check(nil, Literals{"services/notifications/x": {{Value: "qualquer", Pos: "a.go:1"}}})
	assertViolations(t, got, "AR-05@services/notifications/x")
}

func TestServicePrefixesCoverPRD(t *testing.T) {
	for svc, prefix := range map[string]string{"identity": "id_", "curriculum": "curr_", "school": "sch_", "billing": "bill_", "pedagogical-ai": "ai_"} {
		if ServicePrefixes[svc] != prefix {
			t.Errorf("ServicePrefixes[%q] = %q, quero %q", svc, ServicePrefixes[svc], prefix)
		}
	}
}

// O carregador enxerga violações em código Go real (módulo de mentira em testdata).
func TestLoaderFindsViolationsInFixtureModule(t *testing.T) {
	dir := filepath.Join("testdata", "badmodule")
	graph, err := LoadGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	lits, err := LoadLiterals(dir)
	if err != nil {
		t.Fatal(err)
	}
	assertViolations(t, Check(graph, lits),
		"AR-03@gateway",
		"AR-04@services/curriculum/api",
		"AR-01@services/school/x",
		"AR-05@services/school/x",
		"AR-02@shared/y",
	)
}

// AC-14: o código real respeita todas as regras.
func TestAC14RealCodebase(t *testing.T) {
	graph, err := LoadGraph("..")
	if err != nil {
		t.Fatal(err)
	}
	// Guarda contra passar no vazio: o carregador precisa ter visto o módulo.
	for _, must := range []string{"shared/errs", "shared/events", "shared/httpx", "archtest"} {
		if _, ok := graph[must]; !ok {
			t.Fatalf("pacote %s ausente do grafo: o carregador não leu o módulo (%d pacotes)", must, len(graph))
		}
	}
	if got := graph["shared/httpx"]; !contains(got, "shared/errs") {
		t.Fatalf("imports de shared/httpx = %v, quero shared/errs relativo", got)
	}
	lits, err := LoadLiterals("..")
	if err != nil {
		t.Fatal(err)
	}
	if vs := Check(graph, lits); len(vs) > 0 {
		for _, v := range vs {
			t.Error(v)
		}
	}
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
