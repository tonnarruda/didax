package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// F2-10: só o operador lê os indicadores de qualidade da IA.
func TestBackofficeAIQuality(t *testing.T) {
	h := newBOHarness(t)
	a, err := assessment.New("asm_ai", "sch_a", "u", assessment.Input{Title: "P", Subject: "C", Grade: "7",
		Items: []assessment.AssessmentItem{{Prompt: "q", Type: question.TypeOpen, Points: 1}}, Kind: assessment.KindExam},
		assessment.OriginAI, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Publish(time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.InsertAssessment(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	op := h.login(t)
	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai-quality?days=7", nil, nil, op)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("operador = %d %s", rec.Code, rec.Body)
	}
	got := decodeMap(t, rec)
	total := got["total"].(map[string]any)
	if got["days"] != 7.0 || len(got["rows"].([]any)) != 3 || total["generated"] != 1.0 || total["approval"] != 1.0 || total["edit_rate"] != 0.0 {
		t.Fatalf("painel = %v", got)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai-quality?days=15", nil, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("período inválido = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai-quality", nil, nil, "Bearer " + h.appToken); rec.Code != http.StatusUnauthorized && rec.Code != http.StatusForbidden {
		t.Fatalf("token de escola = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai-quality", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token = %d", rec.Code)
	}
}
