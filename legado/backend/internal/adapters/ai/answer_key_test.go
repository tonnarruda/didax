package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

const worksheetBody = "FOLHA DE ATIVIDADES\n\nAtividade 3.1 – Complete a tabela. Quantidade de pães: 1 | 2 | 5 | 10. Preço (R$): 2,50 | ___ | ___ | ___\n\n" +
	"---------------------------------------------------------------\nGABARITO DO PROFESSOR (não entregar aos alunos)\n" +
	"---------------------------------------------------------------\n3.1) 5 pães: 6,25 ; 10 pães: 12,50 ; 20 pães: 25,00\n   Observação: a tabela pede 2 e 5 e 10 pães; use 2 → R$ 5,00; 5 → R$ 12,50; 10 → R$ 25,00."

// QA IA-PROFESSOR A-23: a folha passa por uma 2ª chamada que confere o
// gabarito; o gabarito revisado substitui o original e as atividades ficam.
func TestGenerateMaterialsReviewsAnswerKey(t *testing.T) {
	t.Parallel()
	material, _ := json.Marshal(map[string]any{"title": "Razão e proporção", "type": "worksheet", "subject": "Matemática", "grade": "7º ano",
		"outline": []string{"Proporção"}, "body": worksheetBody, "slides": []any{}})
	review := `{"gabarito":"3.1) 2 pães: R$ 5,00; 5 pães: R$ 12,50; 10 pães: R$ 25,00","correcoes":["3.1: valores e quantidades corrigidos"]}`
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, "emitir_material", string(material), "tool_use") },
		func(w http.ResponseWriter) { streamToolUse(w, "revisar_gabarito", review, "tool_use") },
	)
	c := testClaude(t, srv.URL, 0)
	got, err := c.GenerateMaterials(context.Background(), ports.MaterialGeneration{Title: "Razão e proporção", Type: "worksheet", Subject: "Matemática", Grade: "7º ano"})
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 2 {
		t.Fatalf("chamadas = %d, quer 2 (geração + revisão)", len(*reqs))
	}
	if strings.Contains(got.Body, "Observação") || strings.Contains(got.Body, "6,25") {
		t.Fatalf("gabarito errado continuou: %s", got.Body)
	}
	if !strings.Contains(got.Body, "Atividade 3.1") || !strings.Contains(got.Body, "GABARITO DO PROFESSOR\n3.1) 2 pães: R$ 5,00") {
		t.Fatalf("body revisado = %q", got.Body)
	}
	sent, _ := json.Marshal((*reqs)[1].Messages)
	if !strings.Contains(string(sent), "Atividade 3.1") || strings.Contains(string(sent), "não entregar aos alunos") {
		t.Errorf("revisão sem as atividades ou com a sobra da linha do marcador: %.300s", sent)
	}
}

// Sem gabarito no body (slides, "outro"), não há 2ª chamada.
func TestGenerateMaterialsWithoutAnswerKeySkipsReview(t *testing.T) {
	t.Parallel()
	material, _ := json.Marshal(map[string]any{"title": "Texto", "type": "other", "subject": "Matemática", "grade": "7º ano",
		"outline": []string{"Tópico"}, "body": "Seção 1\nTexto de apoio sem atividades.", "slides": []any{}})
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) { streamToolUse(w, "emitir_material", string(material), "tool_use") })
	c := testClaude(t, srv.URL, 0)
	if _, err := c.GenerateMaterials(context.Background(), ports.MaterialGeneration{Title: "Texto", Type: "other"}); err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 1 {
		t.Fatalf("chamadas = %d, quer 1", len(*reqs))
	}
}
