package httpapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
)

// Embaralhar a ordem das questões (17/12/2026): o PATCH liga e o GET devolve
// shuffle_items; a aluna recebe item_order (a ordem dela, estável) com items
// na ordem original; a professora não recebe item_order.
func TestShuffleItemsHTTP(t *testing.T) {
	f := newStudentFlow(t)
	prof, _ := f.login("ana@escola.didax")
	stuToken, stuID := f.login("ana.beatriz@aluno.didax")
	cls := f.class("9º C")
	f.enrollDemo(cls)

	items := make([]map[string]any, 0, 8)
	for i := 0; i < 8; i++ {
		items = append(items, map[string]any{"prompt": fmt.Sprintf("Questão %d", i+1), "type": "open", "points": 1})
	}
	asm := f.call(prof, http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova embaralhada", "subject": "História", "grade": "9º ano", "class_ids": []string{cls}, "items": items,
	})
	asmID := asm["id"].(string)
	if asm["shuffle_items"] != false {
		t.Fatalf("criação sem o campo: shuffle_items = %v", asm["shuffle_items"])
	}
	f.call(prof, http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)

	// Sem embaralhar, a aluna não recebe item_order.
	if got := f.call(stuToken, http.MethodGet, "/v1/assessments/"+asmID, nil); got["item_order"] != nil {
		t.Fatalf("sem embaralhar: item_order = %v", got["item_order"])
	}

	// Publicada: o PATCH liga mesmo assim e o valor volta no GET.
	if got := f.call(prof, http.MethodPatch, "/v1/assessments/"+asmID, map[string]any{"shuffle_items": true}); got["shuffle_items"] != true {
		t.Fatalf("PATCH: shuffle_items = %v", got["shuffle_items"])
	}
	teacher := f.call(prof, http.MethodGet, "/v1/assessments/"+asmID, nil)
	if teacher["shuffle_items"] != true {
		t.Fatalf("GET da professora: shuffle_items = %v", teacher["shuffle_items"])
	}
	if _, ok := teacher["item_order"]; ok {
		t.Fatalf("professora não recebe item_order: %v", teacher["item_order"])
	}
	// PATCH de outro campo não desliga.
	if got := f.call(prof, http.MethodPatch, "/v1/assessments/"+asmID, map[string]any{"title": "Prova embaralhada 2"}); got["shuffle_items"] != true {
		t.Fatalf("PATCH sem o campo desligou: %v", got["shuffle_items"])
	}

	got := f.call(stuToken, http.MethodGet, "/v1/assessments/"+asmID, nil)
	raw, ok := got["item_order"].([]any)
	if !ok {
		t.Fatalf("aluna sem item_order: %v", got)
	}
	order := make([]int, len(raw))
	for i, v := range raw {
		order[i] = int(v.(float64))
	}
	want := (&assessment.Assessment{ID: asmID, ShuffleItems: true, Items: make([]assessment.AssessmentItem, 8)}).ItemOrder(stuID)
	if !slices.Equal(order, want) || assessment.IsIdentity(order) {
		t.Fatalf("item_order = %v, quer %v (embaralhada)", order, want)
	}
	// items continua na ordem original.
	if first := got["items"].([]any)[0].(map[string]any)["prompt"]; first != "Questão 1" {
		t.Fatalf("items[0] = %v, quer a ordem original", first)
	}
	// Estável: reabrir dá a mesma ordem.
	again := f.call(stuToken, http.MethodGet, "/v1/assessments/"+asmID, nil)["item_order"].([]any)
	for i := range raw {
		if again[i] != raw[i] {
			t.Fatalf("reabrir mudou a ordem: %v → %v", raw, again)
		}
	}
}
