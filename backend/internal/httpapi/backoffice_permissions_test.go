package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// loginAs cria um operador com o perfil e devolve o header de autorização.
func (h *boHarness) loginAs(t *testing.T, email string, role operator.Role) string {
	t.Helper()
	_, password, err := h.svc.CreateOperatorWithRole(context.Background(), email, "Pessoa "+string(role), role)
	if err != nil {
		t.Fatal(err)
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": email, "password": password}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s = %d %s", email, rec.Code, rec.Body)
	}
	tok, _ := decodeMap(t, rec)["access_token"].(string)
	return "Bearer " + tok
}

// DIDAX-BACKOFFICE2.0 §3.2: perfis aplicados no backend, rota a rota.
func TestBackofficeRolePermissions(t *testing.T) {
	h := newBOHarness(t)
	ops := h.loginAs(t, "op@didax.com.br", operator.RoleOperations)
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	tec := h.loginAs(t, "tec@didax.com.br", operator.RoleTechnical)
	super := h.login(t)

	cases := []struct {
		method, path         string
		super, ops, fin, tec bool
	}{
		{http.MethodGet, "/v1/backoffice/dashboard", true, true, true, true},
		{http.MethodGet, "/v1/backoffice/schools", true, true, true, true},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/suspend", true, true, false, false},
		{http.MethodGet, "/v1/backoffice/schools/sch_a/users", true, true, true, true},
		{http.MethodGet, "/v1/backoffice/users", true, true, true, true},
		{http.MethodGet, "/v1/backoffice/proposals", true, true, true, true},
		{http.MethodPost, "/v1/backoffice/proposals", true, false, true, false},
		{http.MethodGet, "/v1/backoffice/billing", true, true, true, true},
		{http.MethodGet, "/v1/backoffice/fair-use", true, true, true, true},
		{http.MethodPut, "/v1/backoffice/fair-use/threshold", true, false, false, true},
		{http.MethodPut, "/v1/backoffice/ai/routes", true, false, false, true},
		{http.MethodPost, "/v1/backoffice/fx-rates", true, false, true, false},
		{http.MethodGet, "/v1/backoffice/ops/summary", true, true, false, true},
		{http.MethodGet, "/v1/backoffice/audit", true, true, true, true},
		{http.MethodGet, "/v1/backoffice/operators", true, false, false, false},
	}
	for _, c := range cases {
		for _, who := range []struct {
			name, auth string
			want       bool
		}{{"super", super, c.super}, {"ops", ops, c.ops}, {"fin", fin, c.fin}, {"tec", tec, c.tec}} {
			rec := doJSON(h.handler, c.method, c.path, map[string]any{}, nil, who.auth)
			denied := rec.Code == http.StatusForbidden
			if who.want && denied {
				t.Errorf("%s %s como %s: 403, queria acesso", c.method, c.path, who.name)
			}
			if !who.want && !denied {
				t.Errorf("%s %s como %s: %d, queria 403", c.method, c.path, who.name, rec.Code)
			}
		}
	}
}

// §6, §9 fluxo 9: acesso negado é auditado com resultado "negado" e origem.
func TestBackofficeDeniedAccessIsAudited(t *testing.T) {
	h := newBOHarness(t)
	ops := h.loginAs(t, "op@didax.com.br", operator.RoleOperations)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/operators", nil, nil, ops); rec.Code != http.StatusForbidden {
		t.Fatalf("operadores como operacional = %d", rec.Code)
	}
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Action: operator.ActionAccessDenied})
	if len(list) != 1 || list[0].Result != operator.ResultDenied || list[0].Target != "GET /v1/backoffice/operators" || list[0].OperatorEmail != "op@didax.com.br" {
		t.Fatalf("auditoria de negação = %+v", list)
	}
	if list[0].Origin == "" {
		t.Error("auditoria sem origem")
	}
}

// §6: token de escola nunca entra nas rotas novas.
func TestBackofficeNewRoutesRejectSchoolToken(t *testing.T) {
	h := newBOHarness(t)
	for _, p := range []string{"/v1/backoffice/operators", "/v1/backoffice/users"} {
		if rec := doJSON(h.handler, http.MethodGet, p, nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s com token de escola = %d, queria 401", p, rec.Code)
		}
	}
}

// /auth/me diz o perfil e as permissões, para a tela montar o menu.
func TestBackofficeMeReturnsRole(t *testing.T) {
	h := newBOHarness(t)
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	m := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/auth/me", nil, nil, fin))
	if m["role"] != "financeiro" {
		t.Fatalf("role = %v", m["role"])
	}
	perms, _ := m["permissions"].([]any)
	if len(perms) != len(operator.RoleFinance.Permissions()) {
		t.Fatalf("permissions = %v", perms)
	}
	for _, p := range perms {
		if p == string(operator.PermAdmins) || p == string(operator.PermSettingsWrite) {
			t.Fatalf("financeiro recebeu %v", p)
		}
	}
}

// §3.7 Administradores: criar, trocar perfil, desativar; o último Super Admin
// e a própria conta ficam protegidos.
func TestBackofficeOperatorManagement(t *testing.T) {
	h := newBOHarness(t)
	super := h.login(t)

	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/operators", map[string]string{"email": "nova@didax.com.br", "name": "Nova", "role": "financeiro"}, nil, super)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	if pw, _ := body["temporary_password"].(string); len(pw) < 16 {
		t.Fatal("sem senha temporária")
	}
	id := body["operator"].(map[string]any)["id"].(string)

	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/operators", map[string]string{"email": "x@didax.com.br", "name": "X", "role": "diretor"}, nil, super); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("perfil inválido = %d", rec.Code)
	}

	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/operators/"+id+"/role", map[string]string{"role": "operacional"}, nil, super)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["role"] != "operacional" {
		t.Fatalf("trocar perfil = %d %s", rec.Code, rec.Body)
	}

	me := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/auth/me", nil, nil, super))["id"].(string)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/operators/"+me+"/disable", nil, nil, super); rec.Code != http.StatusConflict {
		t.Errorf("desativar a própria conta = %d, queria 409", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/operators/"+me+"/role", map[string]string{"role": "financeiro"}, nil, super); rec.Code != http.StatusConflict {
		t.Errorf("rebaixar o último Super Admin = %d, queria 409", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/operators/"+id+"/disable", nil, nil, super); rec.Code != http.StatusOK {
		t.Errorf("desativar = %d %s", rec.Code, rec.Body)
	}

	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{})
	seen := map[string]bool{}
	for _, e := range list {
		seen[e.Action] = true
		if e.Action == operator.ActionOperatorCreate && e.Detail != "perfil=financeiro" {
			t.Errorf("detalhe da criação = %q", e.Detail)
		}
	}
	for _, a := range []string{operator.ActionOperatorCreate, operator.ActionOperatorRole, operator.ActionOperatorDisable} {
		if !seen[a] {
			t.Errorf("auditoria sem %s", a)
		}
	}
}

// Falsificação: perfil trocado vale na hora, sem novo login.
func TestBackofficeRoleChangeAppliesImmediately(t *testing.T) {
	h := newBOHarness(t)
	super := h.login(t)
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_x/suspend", nil, nil, fin); rec.Code != http.StatusForbidden {
		t.Fatalf("antes = %d", rec.Code)
	}
	o, _ := h.repo.FindOperatorByEmail(context.Background(), "fin@didax.com.br")
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/operators/"+o.ID+"/role", map[string]string{"role": "operacional"}, nil, super); rec.Code != http.StatusOK {
		t.Fatalf("trocar = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_x/suspend", nil, nil, fin); rec.Code == http.StatusForbidden {
		t.Fatalf("depois = %d %s", rec.Code, rec.Body)
	}
}

// §3.3: busca global paginada, sem hash de senha.
func TestBackofficeUserSearch(t *testing.T) {
	h := newBOHarness(t)
	super := h.login(t)
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/users?q=escola.com&page_size=10", nil, nil, super)
	if rec.Code != http.StatusOK {
		t.Fatalf("busca = %d %s", rec.Code, rec.Body)
	}
	m := decodeMap(t, rec)
	items, _ := m["items"].([]any)
	if m["total"].(float64) != 1 || len(items) != 1 {
		t.Fatalf("busca = %v", m)
	}
	u := items[0].(map[string]any)
	if u["id"] != "usr_c" || u["school_id"] != "sch_a" {
		t.Fatalf("item = %v", u)
	}
	if _, has := u["password_hash"]; has {
		t.Fatal("hash de senha exposto")
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/users?q=ninguem", nil, nil, super); decodeMap(t, rec)["total"].(float64) != 0 {
		t.Fatal("busca sem resultado deveria dar 0")
	}
}

// §3.5: catálogo de IA só para quem configura IA, sem expor a credencial.
func TestBackofficeAICatalog(t *testing.T) {
	h := newBOHarness(t)
	if err := h.svc.EnsureModelPriceSeed(context.Background()); err != nil {
		t.Fatal(err)
	}
	h.server.SetAICatalog(httpapi.AICatalogInfo{
		DefaultModel: "claude-sonnet-5-5",
		Tasks:        []httpapi.AITaskModelInfo{{Task: "plano", Model: "claude-sonnet-5-5", Default: true}},
		Providers: []httpapi.AIProviderInfo{
			{ID: "anthropic", Name: "Anthropic", Integrated: true, Active: true, CredentialEnv: "ANTHROPIC_API_KEY", CredentialConfigured: true},
			{ID: "openai", Name: "OpenAI"},
		},
	})
	super := h.login(t)
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/catalog", nil, nil, super)
	if rec.Code != http.StatusOK {
		t.Fatalf("catálogo = %d %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	for _, want := range []string{`"credential_configured":true`, `"integrated":false`, `"claude-haiku-5-5"`, `"task":"plano"`} {
		if !strings.Contains(body, want) {
			t.Errorf("catálogo sem %s", want)
		}
	}
	if strings.Contains(body, "sk-") || strings.Contains(strings.ToLower(body), `"api_key"`) {
		t.Fatal("catálogo expôs credencial")
	}
	// §3.2: Financeiro consulta o catálogo de provedores (sem credencial).
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/catalog", nil, nil, fin); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "sk-") {
		t.Fatalf("financeiro no catálogo = %d", rec.Code)
	}
}

// §3.6: câmbio editável, com histórico e vigência; nunca no passado; auditado.
func TestBackofficeFXRates(t *testing.T) {
	h := newBOHarness(t)
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	today := h.clock.T.In(time.FixedZone("BRT", -3*3600)).Format("2006-01-02")
	yesterday := h.clock.T.In(time.FixedZone("BRT", -3*3600)).AddDate(0, 0, -1).Format("2006-01-02")

	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/fx-rates", map[string]any{"brl_per_usd_cents": 540, "valid_from": yesterday}, nil, fin); rec.Code == http.StatusCreated {
		t.Fatal("aceitou vigência no passado")
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/fx-rates", map[string]any{"brl_per_usd_cents": 543, "valid_from": today, "note": "PTAX"}, nil, fin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("cadastrar = %d %s", rec.Code, rec.Body)
	}
	m := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/fx-rates", nil, nil, fin))
	cur, _ := m["current"].(map[string]any)
	if cur == nil || cur["brl_per_usd_cents"].(float64) != 543 {
		t.Fatalf("cotação atual = %v", m["current"])
	}
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Action: operator.ActionFXRate})
	if len(list) != 1 || list[0].OperatorEmail != "fin@didax.com.br" {
		t.Fatalf("auditoria do câmbio = %+v", list)
	}
	ops := h.loginAs(t, "op@didax.com.br", operator.RoleOperations)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/fx-rates", map[string]any{"brl_per_usd_cents": 1, "valid_from": today}, nil, ops); rec.Code != http.StatusForbidden {
		t.Fatalf("operacional alterou câmbio: %d", rec.Code)
	}
}

// §3.7: o painel não manda custo nem mensalidade a quem não tem financeiro.
func TestBackofficeDashboardRedactsFinance(t *testing.T) {
	h := newBOHarness(t)
	ops := h.loginAs(t, "op@didax.com.br", operator.RoleOperations)
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/dashboard", nil, nil, ops)
	if rec.Code != http.StatusOK {
		t.Fatalf("painel = %d", rec.Code)
	}
	body := decodeMap(t, rec)
	billing, _ := body["billing"].(map[string]any)
	if body["cost_month_micro_usd"].(float64) != 0 || billing["due_month_cents"].(float64) != 0 {
		t.Fatalf("operacional recebeu dado financeiro: %v", body)
	}
	for _, s := range body["per_school"].([]any) {
		if m := s.(map[string]any); m["margin_month_cents"] != nil {
			t.Fatalf("margem vazou: %v", m)
		}
	}
}

// Achado do QA RF-001 (TC-08): o login era auditado sem origem.
func TestBackofficeLoginAuditHasOrigin(t *testing.T) {
	h := newBOHarness(t)
	h.login(t)
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Action: operator.ActionLogin})
	if len(list) == 0 || list[0].Origin == "" {
		t.Fatalf("login sem origem na auditoria: %+v", list)
	}
}
