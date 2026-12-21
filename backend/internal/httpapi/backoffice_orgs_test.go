package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func orgByName(t *testing.T, h *boHarness, auth, name string) map[string]any {
	t.Helper()
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/organizations", nil, nil, auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("listar = %d %s", rec.Code, rec.Body)
	}
	for _, x := range decodeMap(t, rec)["items"].([]any) {
		o := x.(map[string]any)
		if o["name"] == name {
			return o
		}
	}
	return nil
}

// RF-003: escola criada sem organização ganha uma com o nome dela; com
// organization_id, vincula; a lista de escolas mostra a organização.
func TestOrganizationsSchoolCreationLinks(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_a1", "Escola A", 1), nil, op); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	oa := orgByName(t, h, op, "Escola A")
	if oa == nil || oa["status"] != "onboarding" || len(oa["schools"].([]any)) != 1 {
		t.Fatalf("organização automática = %v", oa)
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations", map[string]any{"name": "Rede Beta", "status": "active"}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar org = %d %s", rec.Code, rec.Body)
	}
	beta := decodeMap(t, rec)["id"].(string)
	p := schoolPayload("sch_b1", "Escola B", 2)
	p["organization_id"] = beta
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", p, nil, op); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola na rede = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_b1", nil, nil, op)
	if m := decodeMap(t, rec); m["organization_id"] != beta || m["organization_name"] != "Rede Beta" {
		t.Fatalf("escola sem organização: %v", m)
	}
}

// D-07: escola antiga, sem vínculo, ganha organização no backfill (idempotente).
func TestOrganizationsBackfill(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	sc, err := school.New("sch_old", "Escola Antiga", h.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.InsertSchool(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	n, err := h.svc.EnsureOrganizations(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("backfill = %d %v", n, err)
	}
	if n, _ := h.svc.EnsureOrganizations(context.Background()); n != 0 {
		t.Fatalf("backfill repetido criou %d", n)
	}
	if o := orgByName(t, h, op, "Escola Antiga"); o == nil || o["status"] != "active" {
		t.Fatalf("org do backfill = %v", o)
	}
}

// RF-002 regras 3 e 4, D-09: suspender a organização suspende as escolas;
// reativar devolve só as que ela suspendeu; nada é apagado; tudo auditado.
func TestOrganizationSuspendCascade(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations", map[string]any{"name": "Rede Gama", "status": "active"}, nil, op)
	gama := decodeMap(t, rec)["id"].(string)
	for i, id := range []string{"sch_g1", "sch_g2"} {
		p := schoolPayload(id, "Escola "+id, 10+i)
		p["organization_id"] = gama
		if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", p, nil, op); rec.Code != http.StatusCreated {
			t.Fatalf("criar = %d %s", rec.Code, rec.Body)
		}
	}
	// g2 já estava suspensa por outro motivo: não volta na reativação.
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_g2/suspend", nil, nil, op)

	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations/"+gama+"/status", map[string]any{"status": "suspended"}, nil, op); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("suspender sem motivo = %d", rec.Code)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations/"+gama+"/status", map[string]any{"status": "suspended", "reason": "inadimplência"}, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["schools_suspended"].(float64) != 2 {
		t.Fatalf("suspender = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations/"+gama+"/status", map[string]any{"status": "active"}, nil, op)
	m := decodeMap(t, rec)
	if rec.Code != http.StatusOK || m["schools_active"].(float64) != 1 || m["schools_suspended"].(float64) != 1 {
		t.Fatalf("reativar = %d %s", rec.Code, rec.Body)
	}
	// Transição inválida.
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations/"+gama+"/status", map[string]any{"status": "prospect"}, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("voltar a prospect = %d", rec.Code)
	}
	hist := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/organizations/"+gama+"/history", nil, nil, op))["items"].([]any)
	found := false
	for _, x := range hist {
		d, _ := x.(map[string]any)["detail"].(string)
		if strings.Contains(d, "active → suspended") && strings.Contains(d, "inadimplência") {
			found = true
		}
	}
	if !found {
		t.Fatalf("histórico sem a suspensão: %v", hist)
	}
}

// RF-003, D-08: transferência preserva o histórico e exige motivo.
func TestSchoolTransferKeepsHistory(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_t1", "Escola T", 20), nil, op)
	dest := decodeMap(t, doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations", map[string]any{"name": "Rede Delta"}, nil, op))["id"].(string)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_t1/transfer", map[string]any{"organization_id": dest}, nil, op); rec.Code == http.StatusOK {
		t.Fatal("transferiu sem motivo")
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_t1/transfer", map[string]any{"organization_id": dest, "reason": "aquisição pela rede"}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("transferir = %d %s", rec.Code, rec.Body)
	}
	items := decodeMap(t, rec)["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["organization_name"] != "Rede Delta" || items[1].(map[string]any)["ended_at"] == nil {
		t.Fatalf("histórico de vínculos = %v", items)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_t1/transfer", map[string]any{"organization_id": dest, "reason": "de novo"}, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("transferir para a mesma = %d", rec.Code)
	}
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{ActionPrefix: "escola.transferir"})
	if len(list) != 1 || !strings.Contains(list[0].Detail, "aquisição") {
		t.Fatalf("auditoria = %+v", list)
	}
}

// RF-002 regra 6: organização com histórico não é apagada; sem histórico, é.
// Edição grava antes → depois. Financeiro não edita (403).
func TestOrganizationDeleteEditAndPermissions(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_d1", "Escola D", 30), nil, op)
	withHistory := orgByName(t, h, op, "Escola D")["id"].(string)
	if rec := doJSON(h.handler, http.MethodDelete, "/v1/backoffice/organizations/"+withHistory, nil, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("apagar com histórico = %d", rec.Code)
	}
	empty := decodeMap(t, doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations", map[string]any{"name": "Lead"}, nil, op))["id"].(string)
	rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/organizations/"+empty, map[string]any{"name": "Lead Novo", "cnpj": "11222333000181"}, nil, op)
	if rec.Code != http.StatusOK || decodeMap(t, rec)["name"] != "Lead Novo" {
		t.Fatalf("editar = %d %s", rec.Code, rec.Body)
	}
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Target: empty, Action: "organizacao.editar"})
	if len(list) != 1 || !strings.Contains(list[0].Detail, `nome: "Lead" → "Lead Novo"`) {
		t.Fatalf("auditoria da edição = %+v", list)
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/organizations/"+empty, map[string]any{"name": "X", "cnpj": "11222333000100"}, nil, op); rec.Code == http.StatusOK {
		t.Fatal("aceitou CNPJ inválido")
	}
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/organizations", map[string]any{"name": "Y"}, nil, fin); rec.Code != http.StatusForbidden {
		t.Fatalf("financeiro criando = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/organizations", nil, nil, fin); rec.Code != http.StatusOK {
		t.Fatalf("financeiro consultando = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodDelete, "/v1/backoffice/organizations/"+empty, nil, nil, op); rec.Code != http.StatusNoContent {
		t.Fatalf("apagar sem histórico = %d %s", rec.Code, rec.Body)
	}
}
