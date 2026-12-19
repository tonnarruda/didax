package httpapi_test

import (
	"net/http"
	"testing"
)

// SPEC-024 T-12 e SPEC-026 T-24: as rotas de contrato, mensalidade, pagamento,
// ajuste, extrato CSV e financeiro são
// só de operador. Sem token, com token inválido ou com token válido de usuário
// da escola (mesma chave, outra audiência), a resposta é 401.
func TestContractRoutesOperatorOnly(t *testing.T) {
	h := newBOHarness(t)
	routes := []struct{ method, path string }{
		{http.MethodGet, "/v1/backoffice/schools/sch_a/contract"},
		{http.MethodPut, "/v1/backoffice/schools/sch_a/contract"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/contract"},
		{http.MethodPost, "/v1/backoffice/proposals/prp_x/apply"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/contract/end"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/contract/renew"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/payments/preview"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/payments"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/payments/pay_x/reverse"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/charges/chg_x/adjustments"},
		{http.MethodPost, "/v1/backoffice/schools/sch_a/adjustments/adj_x/reverse"},
		{http.MethodGet, "/v1/backoffice/schools/sch_a/credits/statement.csv"},
		{http.MethodGet, "/v1/backoffice/billing"},
		{http.MethodGet, "/v1/backoffice/ai/spend"},
	}
	auths := map[string][]string{
		"sem token":       nil,
		"token inválido":  {"Bearer x.y.z"},
		"token de escola": {"Bearer " + h.appToken},
	}
	for _, rt := range routes {
		for name, auth := range auths {
			rec := doJSON(h.handler, rt.method, rt.path, map[string]any{}, nil, auth...)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s %s = %d, quer 401", rt.method, rt.path, name, rec.Code)
			}
		}
	}
}
