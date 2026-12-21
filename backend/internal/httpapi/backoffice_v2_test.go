package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// RF-009: chamado nasce aberto, guarda histórico de status, prioridade e
// observação interna; fechado só reabre; Financeiro só consulta.
func TestTicketsLifecycle(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_s1", "Escola S", 40), nil, op)
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/tickets", map[string]any{"title": "Professora sem acesso", "category": "acesso", "school_id": "sch_s1", "priority": "high"}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	tk := decodeMap(t, rec)
	id := tk["id"].(string)
	if tk["number"].(float64) != 1 || tk["status"] != "open" || tk["organization_id"] == "" {
		t.Fatalf("chamado = %v", tk)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/tickets", map[string]any{"title": "X", "category": "inexistente"}, nil, op); rec.Code == http.StatusCreated {
		t.Fatal("categoria inválida aceita")
	}
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/tickets/"+id, map[string]any{"status": "in_progress", "priority": "critical", "note": "liguei para a escola", "assignee": "ops@didax.com.br"}, nil, op)
	m := decodeMap(t, rec)
	if rec.Code != http.StatusOK || m["status"] != "in_progress" || m["priority"] != "critical" || len(m["events"].([]any)) != 5 {
		t.Fatalf("alterar = %d %v", rec.Code, m)
	}
	doJSON(h.handler, http.MethodPatch, "/v1/backoffice/tickets/"+id, map[string]any{"status": "closed"}, nil, op)
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/tickets/"+id, map[string]any{"status": "in_progress"}, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("fechado para em andamento = %d", rec.Code)
	}
	if m := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/tickets/"+id, nil, nil, op)); m["resolved_at"] == nil {
		t.Fatal("fechado sem data de resolução")
	}
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/tickets", nil, nil, fin); rec.Code != http.StatusOK {
		t.Fatalf("financeiro consultando = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/tickets/"+id, map[string]any{"status": "open"}, nil, fin); rec.Code != http.StatusForbidden {
		t.Fatalf("financeiro alterando = %d", rec.Code)
	}
}

// RF-012, D-04: Técnico altera só as configurações técnicas; pesos somam
// 100; tudo auditado com antes → depois; flag por organização exige lista.
func TestSettingsAndFlags(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	tec := h.loginAs(t, "tec@didax.com.br", operator.RoleTechnical)
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/settings/"+backoffice.SettingAIGrowthPercent, map[string]any{"value": 150}, nil, tec); rec.Code != http.StatusOK {
		t.Fatalf("técnico em ia.* = %d %s", rec.Code, rec.Body)
	}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/settings/geral.email_suporte", map[string]any{"value": "x@didax.com.br"}, nil, tec); rec.Code != http.StatusForbidden {
		t.Fatalf("técnico em geral.* = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/settings/"+backoffice.SettingHealthWeights, map[string]any{"value": map[string]int{"professores": 50, "frequencia": 30, "diversidade": 20, "evolucao": 15}}, nil, op); rec.Code == http.StatusOK {
		t.Fatal("pesos somando 115 aceitos")
	}
	rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/settings/"+backoffice.SettingHealthWeights, map[string]any{"value": map[string]int{"professores": 40, "frequencia": 30, "diversidade": 20, "evolucao": 10}}, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["version"].(float64) != 1 {
		t.Fatalf("pesos = %d %s", rec.Code, rec.Body)
	}
	if w := h.svc.HealthWeightsSetting(context.Background()); w.Teachers != 40 || w.Growth != 10 {
		t.Fatalf("pesos relidos = %+v", w)
	}
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Action: backoffice.ActionSetting})
	if len(list) != 2 || !strings.Contains(list[0].Detail, `"professores":35`) || !strings.Contains(list[0].Detail, `"professores":40`) {
		t.Fatalf("auditoria = %+v", list)
	}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/feature-flags/novo_painel", map[string]any{"name": "Novo painel", "mode": "organizacoes"}, nil, op); rec.Code == http.StatusOK {
		t.Fatal("flag por organização sem organizações aceita")
	}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/feature-flags/novo_painel", map[string]any{"name": "Novo painel", "mode": "todos"}, nil, tec); rec.Code != http.StatusForbidden {
		t.Fatalf("técnico em flag = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/feature-flags/novo_painel", map[string]any{"name": "Novo painel", "mode": "todos"}, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("flag = %d %s", rec.Code, rec.Body)
	}
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/settings", nil, nil, fin); rec.Code != http.StatusForbidden {
		t.Fatalf("financeiro nas configurações = %d", rec.Code)
	}
}

func seedTeacher(t *testing.T, h *boHarness, id, school string) {
	t.Helper()
	u := &domainid.User{ID: id, Email: id + "@escola.com", Name: "Prof " + id, Role: lessonplan.RoleProfessor, TenantID: school, Status: domainid.StatusActive, CreatedAt: h.clock.Now()}
	if err := h.repo.InsertUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
}

func seedCall(t *testing.T, h *boHarness, school, user string, f usage.Feature, at time.Time, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := h.repo.RecordAICall(context.Background(), ports.AICall{TenantID: school, UserID: user, Feature: f, Model: "claude-haiku-5-5", OK: true, At: at, CostMicroUSD: 10_000, Priced: true}); err != nil {
			t.Fatal(err)
		}
	}
}

// RF-007, RF-008, D-15, D-16: consumo por organização/professor, limite que
// alerta, Health Score com fatores e escola recém-implantada sem nota.
func TestConsumptionPoliciesAndHealth(t *testing.T) {
	backoffice.ResetOverviewCache()
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_h1", "Escola Saúde", 50), nil, op)
	seedTeacher(t, h, "usr_p1", "sch_h1")
	seedTeacher(t, h, "usr_p2", "sch_h1")
	now := h.clock.Now()
	for d := 0; d < 12; d++ {
		seedCall(t, h, "sch_h1", "usr_p1", usage.FeaturePlanGenerate, now.AddDate(0, 0, -d), 2)
	}
	seedCall(t, h, "sch_h1", "usr_p1", usage.FeatureQuestions, now, 3)

	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/consumption", nil, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("consumo = %d %s", rec.Code, rec.Body)
	}
	c := decodeMap(t, rec)
	total := c["total"].(map[string]any)
	byTeacher := c["by_teacher"].([]any)
	byOrg := c["by_organization"].([]any)
	if total["operations"].(float64) < 24 || len(byTeacher) != 1 || byTeacher[0].(map[string]any)["label"] != "Prof usr_p1" || byOrg[0].(map[string]any)["label"] != "Escola Saúde" {
		t.Fatalf("consumo = %v", c)
	}

	org := orgByName(t, h, op, "Escola Saúde")["id"].(string)
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/ai/policies", map[string]any{"name": "Teto da rede", "scope": "organizacao", "organization_id": org, "monthly_ops": 10, "active": true}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("limite = %d %s", rec.Code, rec.Body)
	}
	st := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/policies", nil, nil, op))["status"].([]any)
	if len(st) != 1 || st[0].(map[string]any)["level"] != "excedido" {
		t.Fatalf("situação do limite = %v", st)
	}
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/ai/policies", map[string]any{"name": "x", "scope": "global", "monthly_ops": 1}, nil, fin); rec.Code != http.StatusForbidden {
		t.Fatalf("financeiro criando limite = %d", rec.Code)
	}

	// Escola recém-cadastrada: em implantação, sem nota.
	a := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/analytics", nil, nil, op))
	school := a["schools"].([]any)[0].(map[string]any)
	if school["class"] != backoffice.HealthOnboarding || school["score"].(float64) != -1 || school["teachers_active"].(float64) != 1 {
		t.Fatalf("saúde da escola nova = %v", school)
	}
	// Sem a carência: 1 de 2 professores (50), 12 dias de 20 (60), 2 de 6
	// funcionalidades (33), evolução sem período anterior (100).
	doJSON(h.handler, http.MethodPut, "/v1/backoffice/settings/"+backoffice.SettingNewSchoolDays, map[string]any{"value": 0}, nil, op)
	a = decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/analytics", nil, nil, op))
	school = a["schools"].([]any)[0].(map[string]any)
	// 50×35 + 60×30 + 33×20 + 100×15 = 5710 → 57.
	if school["score"].(float64) != 57 || school["class"] != backoffice.HealthAttention || len(school["factors"].([]any)) != 4 {
		t.Fatalf("health score = %v", school)
	}

	ov := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/overview", nil, nil, op))
	if ov["schools_total"].(float64) != 1 || ov["teachers_active"].(float64) != 1 || ov["ai_operations"].(float64) < 24 {
		t.Fatalf("dashboard = %v", ov)
	}
	found := false
	for _, x := range ov["alerts"].([]any) {
		found = found || x.(map[string]any)["kind"] == "limite_ia"
	}
	if !found {
		t.Fatalf("dashboard sem o alerta de limite: %v", ov["alerts"])
	}
}

// RF-011: filtro da auditoria por recurso (prefixo) e período.
func TestAuditFilters(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations", map[string]any{"name": "Rede Filtro"}, nil, op)
	day := h.clock.Now().In(time.FixedZone("BRT", -3*3600)).Format(time.DateOnly)
	items := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit?resource=organizacao.&from="+day+"&to="+day, nil, nil, op))["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["action"] != backoffice.ActionOrgCreate {
		t.Fatalf("filtro por recurso = %v", items)
	}
	items = decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit?resource=organizacao.&to=2000-01-01", nil, nil, op))["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("filtro por período = %v", items)
	}
}
