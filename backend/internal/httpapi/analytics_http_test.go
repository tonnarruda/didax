package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F1-08: GET /v1/analytics responde com o estado vazio explícito, recusa o
// aluno e valida o período.
func TestAnalyticsEndpoint(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/analytics", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("professor = %d: %s", rec.Code, rec.Body)
	}
	var body struct {
		Empty     bool   `json:"empty"`
		UpdatedAt string `json:"updated_at"`
		Period    struct{ ID string }
		Periods   []struct{ ID string }
		MinGrade  float64 `json:"min_grade"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Empty || body.UpdatedAt == "" || body.Period.ID != "2026-2" || len(body.Periods) != 5 || body.MinGrade != 6 {
		t.Fatalf("corpo = %+v", body)
	}
	if rec := a.do(http.MethodGet, "/v1/analytics?period=2026-9", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("período inexistente = %d", rec.Code)
	}
	student := map[string]string{httpapi.HeaderUser: "usr_stu", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	if rec := a.doAs(http.MethodGet, "/v1/analytics", nil, student); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno = %d", rec.Code)
	}
}

// F1-12/F1-13: relatório em tabela e o mesmo em PDF; tipo desconhecido é 404.
func TestAnalyticsReportEndpoints(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/analytics/reports/turma?period=2026", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("relatório = %d: %s", rec.Code, rec.Body)
	}
	var rep struct {
		Kind    string
		Columns []struct{ Label string }
		Empty   bool
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil || rep.Kind != "turma" || len(rep.Columns) != 7 || !rep.Empty {
		t.Fatalf("relatório = %+v, %v", rep, err)
	}
	pdf := a.do(http.MethodGet, "/v1/analytics/reports/avaliacao/pdf", nil)
	if pdf.Code != http.StatusOK || pdf.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(pdf.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf = %d %s", pdf.Code, pdf.Header())
	}
	if rec := a.do(http.MethodGet, "/v1/analytics/reports/nada", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("tipo desconhecido = %d", rec.Code)
	}

	// F4-04: o comparativo lê o segundo período de ?compare=, e recusa
	// período com ano.
	cmp := a.do(http.MethodGet, "/v1/analytics/reports/comparativo?period=2026-2&compare=2026-1", nil)
	var c struct {
		Kind     string
		Compare  struct{ ID string }
		SameYear bool `json:"same_year"`
	}
	if err := json.Unmarshal(cmp.Body.Bytes(), &c); err != nil || cmp.Code != http.StatusOK || c.Kind != "comparativo" || c.Compare.ID != "2026-1" || !c.SameYear {
		t.Fatalf("comparativo = %d %+v %v", cmp.Code, c, err)
	}
	if rec := a.do(http.MethodGet, "/v1/analytics/reports/comparativo?period=2026-2&compare=2025", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("período com ano = %d", rec.Code)
	}
	if pdf := a.do(http.MethodGet, "/v1/analytics/reports/comparativo/pdf?period=2026&compare=2025", nil); pdf.Code != http.StatusOK || !bytes.HasPrefix(pdf.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf do comparativo = %d", pdf.Code)
	}
}

// F4-05: a inteligência de gestão é da gestão. Professor e aluno recebem
// 403; o ano todo é 422; o relatório executivo sai em PDF.
func TestManagementEndpoints(t *testing.T) {
	a := newAPI(t)
	if rec := a.do(http.MethodGet, "/v1/analytics/management", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professor = %d", rec.Code)
	}
	student := map[string]string{httpapi.HeaderUser: "usr_stu", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	if rec := a.doAs(http.MethodGet, "/v1/analytics/management/pdf", nil, student); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno = %d", rec.Code)
	}
	dir := map[string]string{httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Direção", httpapi.HeaderRole: "diretor", httpapi.HeaderTenant: "sch_a"}
	rec := a.doAs(http.MethodGet, "/v1/analytics/management", nil, dir)
	var body struct {
		Period   struct{ ID string }
		Previous struct{ ID string }
		Note     string
		Trends   []json.RawMessage
		Risks    []json.RawMessage
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK || body.Period.ID != "2026-2" || body.Previous.ID != "2026-1" ||
		body.Note == "" || body.Trends == nil || body.Risks == nil {
		t.Fatalf("direção = %d %+v %v", rec.Code, body, err)
	}
	if rec := a.doAs(http.MethodGet, "/v1/analytics/management?period=2026", nil, dir); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ano todo = %d", rec.Code)
	}
	pdf := a.doAs(http.MethodGet, "/v1/analytics/management/pdf", nil, dir)
	if pdf.Code != http.StatusOK || pdf.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(pdf.Body.Bytes(), []byte("%PDF")) ||
		pdf.Header().Get("Content-Disposition") != `attachment; filename="relatorio-executivo-2026-2.pdf"` {
		t.Fatalf("pdf = %d %s", pdf.Code, pdf.Header())
	}
}
