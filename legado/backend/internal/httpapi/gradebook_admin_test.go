package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F0-05: administração fecha o período de qualquer turma da escola (mesma
// regra de turma: administração gerencia todas). Coordenação continua sem
// fechar, e outro professor também.
func TestGradebookCloseByAdmin(t *testing.T) {
	a := newAPI(t)
	classID := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "6º B", "grade": "6º ano", "subject": "Geografia"}))["id"].(string)
	closeAs := func(h map[string]string) int {
		return a.doAs(http.MethodPost, "/v1/classes/"+classID+"/gradebook/close", map[string]any{"period_id": "2026-2"}, h).Code
	}
	adminH := map[string]string{httpapi.HeaderUser: "usr_adm", httpapi.HeaderName: "Admin", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a"}
	otherProf := map[string]string{httpapi.HeaderUser: "usr_bia", httpapi.HeaderName: "Bia", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a"}

	if code := closeAs(coordHeaders()); code != http.StatusForbidden {
		t.Fatalf("coordenação fechando = %d, quer 403", code)
	}
	if code := closeAs(otherProf); code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("outro professor fechando = %d, quer 404/403", code)
	}
	if code := closeAs(adminH); code != http.StatusOK {
		t.Fatalf("administração fechando turma de outro professor = %d, quer 200", code)
	}
}
