package httpapi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	openapi "github.com/tonnarruda/didax/backend/api"
)

// Testes da documentação. O mais importante deles é o de deriva: garante que
// toda rota descrita no OpenAPI existe de fato no roteador.

func TestSpecIsServedPublicly(t *testing.T) {
	a := newAPI(t)

	// Sem credencial: a especificação descreve o contrato e não contém dado de
	// escola nenhuma.
	rec := a.doAs(http.MethodGet, "/v1/openapi.yaml", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/yaml") {
		t.Errorf("Content-Type = %q", ct)
	}
	if rec.Body.Len() == 0 {
		t.Error("especificação vazia")
	}
}

func TestDocsPageIsServedPublicly(t *testing.T) {
	a := newAPI(t)

	for _, path := range []string{"/docs", "/docs/"} {
		rec := a.doAs(http.MethodGet, path, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, quer 200", path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "/v1/openapi.yaml") {
			t.Errorf("GET %s: a página não aponta para a especificação", path)
		}
		if !strings.Contains(body, "swagger-ui") {
			t.Errorf("GET %s: a página não carrega o Swagger UI", path)
		}
	}
}

func TestSpecParsesAndCoversTheContract(t *testing.T) {
	spec := parseSpec(t)

	if spec.OpenAPI == "" {
		t.Error("campo openapi ausente")
	}
	if spec.Info.Title == "" || spec.Info.Version == "" {
		t.Errorf("info incompleto: %+v", spec.Info)
	}
	if len(spec.Paths) == 0 {
		t.Fatal("nenhum path descrito")
	}

	// Os dez códigos de erro do contrato precisam estar documentados: é por eles
	// que o cliente decide o que fazer.
	schema, ok := spec.Components.Schemas["Error"]
	if !ok {
		t.Fatal("schema Error ausente")
	}
	codes := errorCodeEnum(t, schema)
	for _, want := range []string{
		"validation_failed", "unauthenticated", "forbidden", "not_found",
		"conflict", "version_conflict", "ai_unavailable", "ai_invalid_output",
		"unsupported_export_format", "internal", "rate_limited",
	} {
		if !codes[want] {
			t.Errorf("código de erro %q não documentado", want)
		}
	}

	// As 17 ações de IA do PRD §10.
	actions, ok := spec.Components.Schemas["AIAction"]
	if !ok {
		t.Fatal("schema AIAction ausente")
	}
	if n := len(enumOf(actions)); n != 17 {
		t.Errorf("AIAction documenta %d ações, quer 17", n)
	}
}

// TestSpecMatchesRouter é o teste de deriva: cada operação documentada é
// exercitada contra o roteador real.
//
// Se uma rota descrita no OpenAPI não existir, o ServeMux devolve o seu 404 de
// texto puro ("404 page not found"), diferente do 404 em JSON do domínio — e é
// isso que detectamos. Uma rota documentada que não existe é a falha que mais
// custa a quem está integrando.
func TestSpecMatchesRouter(t *testing.T) {
	spec := parseSpec(t)
	a := newAPI(t)

	// Um plano real, para que os caminhos com {id} cheguem ao handler.
	plan := a.createPlan()
	planID := plan["id"].(string)

	replacements := map[string]string{
		"{id}":      planID,
		"{number}":  "1",
		"{shareId}": "shr_inexistente",
		"{action}":  "simplify",
	}

	for rawPath, item := range spec.Paths {
		path := "/v1" + rawPath
		for placeholder, value := range replacements {
			path = strings.ReplaceAll(path, placeholder, value)
		}

		for method := range item {
			switch method {
			case "get", "post", "patch", "put", "delete":
			default:
				continue // parameters, summary, etc.
			}

			// Rotas fora do prefixo /v1 são registradas à parte.
			if rawPath == "/healthz" {
				path = "/v1/healthz"
			}

			rec := a.do(strings.ToUpper(method), path, nil)
			if isRouterNotFound(rec) {
				t.Errorf("%s %s está no OpenAPI mas não existe no roteador",
					strings.ToUpper(method), path)
			}
		}
	}
}

// TestDocumentedRoutesRespondWithContractShape confere que os caminhos
// documentados devolvem o envelope de erro do contrato quando falham, em vez de
// texto solto.
func TestDocumentedRoutesRespondWithContractShape(t *testing.T) {
	a := newAPI(t)

	const missing = "00000000-0000-4000-8000-000000009999"
	cases := []struct {
		method, path string
		wantStatus   int
		wantCode     string
	}{
		{http.MethodGet, "/v1/lesson-plans/lp_nao_existe", http.StatusUnprocessableEntity, "validation_failed"},
		{http.MethodGet, "/v1/lesson-plans/" + missing, http.StatusNotFound, "not_found"},
		{http.MethodGet, "/v1/lesson-plans/" + missing + "/versions/9", http.StatusNotFound, "not_found"},
		{http.MethodDelete, "/v1/lesson-plans/" + missing + "/shares/shr_y", http.StatusNotFound, "not_found"},
		{http.MethodPost, "/v1/lesson-plans/" + missing + "/ai/telepatia", http.StatusUnprocessableEntity, "validation_failed"},
	}

	for _, c := range cases {
		rec := a.do(c.method, c.path, nil)
		if rec.Code != c.wantStatus {
			t.Errorf("%s %s = %d, quer %d", c.method, c.path, rec.Code, c.wantStatus)
			continue
		}
		if got := errorCode(t, rec); got != c.wantCode {
			t.Errorf("%s %s: code = %q, quer %q", c.method, c.path, got, c.wantCode)
		}
	}
}

// ---------------------------------------------------------------- auxiliares --

type openAPIDoc struct {
	OpenAPI string `yaml:"openapi"`
	Info    struct {
		Title   string `yaml:"title"`
		Version string `yaml:"version"`
	} `yaml:"info"`
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Schemas map[string]map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

func parseSpec(t *testing.T) openAPIDoc {
	t.Helper()
	var doc openAPIDoc
	if err := yaml.Unmarshal(openapi.Spec, &doc); err != nil {
		t.Fatalf("openapi.yaml não é YAML válido: %v", err)
	}
	return doc
}

// isRouterNotFound distingue o 404 do ServeMux (rota inexistente) do 404 do
// domínio (recurso inexistente).
func isRouterNotFound(rec *httptest.ResponseRecorder) bool {
	if rec.Code != http.StatusNotFound {
		return false
	}
	body, _ := io.ReadAll(rec.Body)
	return strings.Contains(string(body), "404 page not found")
}

func enumOf(schema map[string]any) []any {
	values, _ := schema["enum"].([]any)
	return values
}

// errorCodeEnum extrai o enum de códigos de dentro do schema Error, que está
// aninhado em properties.error.properties.code.
func errorCodeEnum(t *testing.T, schema map[string]any) map[string]bool {
	t.Helper()
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema Error sem properties")
	}
	errObj, ok := props["error"].(map[string]any)
	if !ok {
		t.Fatal("schema Error sem properties.error")
	}
	errProps, ok := errObj["properties"].(map[string]any)
	if !ok {
		t.Fatal("properties.error sem properties")
	}
	code, ok := errProps["code"].(map[string]any)
	if !ok {
		t.Fatal("properties.error.properties.code ausente")
	}

	out := map[string]bool{}
	for _, v := range enumOf(code) {
		if s, ok := v.(string); ok {
			out[s] = true
		}
	}
	return out
}
