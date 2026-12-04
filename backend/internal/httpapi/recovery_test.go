package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F2-07: a rota passa pela mesma porta das gerações com IA (papel antes da
// cota) e recusa recuperação sem aluno sinalizado, sem gerar nada.
func TestRecoveryRoute(t *testing.T) {
	a := newAPI(t)
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "7º A", "grade": "7º ano", "subject": "Ciências"}))["id"].(string)
	body := map[string]any{"class_id": classID, "skill_codes": []string{"EF07CI02"}}

	student := map[string]string{httpapi.HeaderUser: "stu_1", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a"}
	for name, h := range map[string]map[string]string{"coordenação": coordHeaders(), "aluno": student} {
		if rec := a.doAs(http.MethodPost, "/v1/diagnosis/recovery", body, h); rec.Code != http.StatusForbidden {
			t.Fatalf("%s gerando recuperação = %d, quer 403", name, rec.Code)
		}
	}
	// Turma sem correção: ninguém sinalizado, 422 com o campo.
	rec := a.do(http.MethodPost, "/v1/diagnosis/recovery", body)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "not_flagged") {
		t.Fatalf("sem alunos sinalizados = %d %s", rec.Code, rec.Body)
	}
	list := decode(t, a.do(http.MethodGet, "/v1/assessments", nil))["items"].([]any)
	if len(list) != 0 {
		t.Fatalf("avaliações depois da recusa = %d", len(list))
	}
}
