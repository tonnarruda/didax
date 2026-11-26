package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

// P3.4: com plan_id, o Tuco responde sabendo do plano aberto; sem permissão
// para ver o plano, a mensagem é recusada e nada vaza.
func TestTucoWithOpenPlan(t *testing.T) {
	a := newAPI(t)
	plan := a.createPlan()
	id := plan["id"].(string)

	rec := a.do(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "Como melhoro a abertura?", "plan_id": id})
	if rec.Code != http.StatusOK {
		t.Fatalf("chat com plano: %d %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Sobre o plano aberto") || !strings.Contains(body, "Revolução Francesa") {
		t.Fatalf("resposta não usou o plano: %s", body)
	}

	// Sem plan_id, conversa normal (o Fake não cita plano).
	rec = a.do(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "oi"})
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Sobre o plano aberto — Título: Revolução Francesa\"}]") {
		t.Fatalf("chat sem plano: %d", rec.Code)
	}

	// Falsificação: outro professor não usa o plano da Ana como contexto.
	rec = a.doAs(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "resuma", "plan_id": id},
		map[string]string{"X-Didax-User": "usr_bruno", "X-Didax-Role": "professor", "X-Didax-Tenant": "sch_a"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("plano alheio: %d %s", rec.Code, rec.Body)
	}
}
