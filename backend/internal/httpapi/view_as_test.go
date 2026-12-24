package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func viewAsHarness(t *testing.T) (*boHarness, string, string) {
	t.Helper()
	h := newBOHarnessGated(t)
	op := h.login(t)
	if rec := createSchoolFor(t, h, op, "sch_a", "Escola A", 1); rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/usr_c/view-as", nil, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("view-as = %d %s", rec.Code, rec.Body)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("view-as não pode gravar cookie de sessão da escola")
	}
	tok, _ := decodeMap(t, rec)["access_token"].(string)
	return h, op, "Bearer " + tok
}

func auditOf(t *testing.T, h *boHarness, action string) []operator.AuditEntry {
	t.Helper()
	all, err := h.repo.ListAudit(context.Background(), ports.AuditFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	var out []operator.AuditEntry
	for _, e := range all {
		if e.Action == action {
			out = append(out, e)
		}
	}
	return out
}

func TestViewAsActsAsThePersonAndIsAudited(t *testing.T) {
	h, _, as := viewAsHarness(t)
	me := doJSON(h.handler, http.MethodGet, "/v1/auth/me", nil, nil, as)
	if got := decodeMap(t, me); me.Code != http.StatusOK || got["id"] != "usr_c" || got["role"] != "coordenador" || got["tenant_id"] != "sch_a" {
		t.Fatalf("me = %d %v", me.Code, got)
	}
	views := auditOf(t, h, operator.ActionViewAs)
	if len(views) != 1 || views[0].OperatorEmail != "ops@didax.com.br" || views[0].SchoolID != "sch_a" || views[0].Target != "usr_c" {
		t.Fatalf("auditoria da entrada = %+v", views)
	}
	if n := len(auditOf(t, h, operator.ActionActAs)); n != 0 {
		t.Errorf("leitura não é alteração: %d", n)
	}
	doJSON(h.handler, http.MethodPatch, "/v1/notifications/n1/read", nil, nil, as)
	acts := auditOf(t, h, operator.ActionActAs)
	if len(acts) != 1 || acts[0].OperatorEmail != "ops@didax.com.br" || !strings.Contains(acts[0].Detail, "PATCH /v1/notifications/n1/read") {
		t.Fatalf("auditoria da alteração = %+v", acts)
	}
	// A própria pessoa não entra na auditoria do operador.
	doJSON(h.handler, http.MethodPatch, "/v1/notifications/n1/read", nil, nil, "Bearer "+h.appToken)
	if n := len(auditOf(t, h, operator.ActionActAs)); n != 1 {
		t.Errorf("ação da própria pessoa auditada como operador: %d", n)
	}
}

func TestViewAsRequiresAnActiveOperator(t *testing.T) {
	h, _, as := viewAsHarness(t)
	const path = "/v1/backoffice/users/usr_c/view-as"
	// Token da escola e a própria sessão "como" não abrem outra pessoa.
	for _, auth := range []string{"Bearer " + h.appToken, "Bearer " + h.teacherToken, as} {
		if rec := doJSON(h.handler, http.MethodPost, path, nil, nil, auth); rec.Code != http.StatusUnauthorized {
			t.Errorf("sem operador = %d", rec.Code)
		}
	}
	if _, err := h.svc.SetOperatorStatus(context.Background(), "ops@didax.com.br", operator.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/auth/me", nil, nil, as); rec.Code != http.StatusUnauthorized {
		t.Errorf("operador desativado segue dentro: %d", rec.Code)
	}
}

func TestViewAsAnyBackofficeRole(t *testing.T) {
	h, _, _ := viewAsHarness(t)
	for _, role := range operator.Roles {
		email := string(role) + "@didax.com.br"
		_, pass, err := h.svc.CreateOperatorWithRole(context.Background(), email, "Op", role)
		if err != nil {
			t.Fatal(err)
		}
		rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/auth/login", map[string]string{"email": email, "password": pass}, nil)
		tok, _ := decodeMap(t, rec)["access_token"].(string)
		for _, rt := range [][2]string{
			{http.MethodGet, "/v1/backoffice/schools"}, {http.MethodGet, "/v1/backoffice/schools/sch_a/users"},
			{http.MethodPost, "/v1/backoffice/users/usr_c/view-as"},
		} {
			if rec := doJSON(h.handler, rt[0], rt[1], nil, nil, "Bearer "+tok); rec.Code != http.StatusOK {
				t.Errorf("%s %s = %d", role, rt[1], rec.Code)
			}
		}
	}
}

func TestViewAsExpiresAndRefusesDisabledUserAndSuspendedSchool(t *testing.T) {
	h, op, as := viewAsHarness(t)
	const path = "/v1/backoffice/users/usr_c/view-as"
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/nao-existe/view-as", nil, nil, op); rec.Code != http.StatusNotFound {
		t.Errorf("inexistente = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_a/suspend", nil, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("suspender = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, path, nil, nil, op); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "school_suspended") {
		t.Errorf("escola suspensa = %d %s", rec.Code, rec.Body)
	}
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_a/activate", nil, nil, op)
	h.clock.T = h.clock.T.Add(16 * time.Minute)
	if rec := doJSON(h.handler, http.MethodGet, "/v1/auth/me", nil, nil, as); rec.Code != http.StatusUnauthorized {
		t.Errorf("token vencido = %d", rec.Code)
	}
	u, err := h.repo.FindUserByID(context.Background(), "usr_c")
	if err != nil {
		t.Fatal(err)
	}
	u.Status = domainid.StatusDisabled
	if err := h.repo.UpdateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if rec := doJSON(h.handler, http.MethodPost, path, nil, nil, op); rec.Code != http.StatusConflict {
		t.Errorf("desativado = %d %s", rec.Code, rec.Body)
	}
}
