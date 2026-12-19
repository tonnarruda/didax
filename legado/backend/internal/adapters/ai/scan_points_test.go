package ai

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

func scanInput() ports.ScanGradeInput {
	return ports.ScanGradeInput{
		Filename: "p.png", ContentType: "image/png", Data: []byte{0x89, 'P', 'N', 'G'},
		Items: []ports.ScanGradeItem{
			{Prompt: "Q1", Type: "mcq", Choices: []string{"3", "4"}, Answer: "4", Points: 0.5},
			{Prompt: "Q2", Type: "open", Answer: "x", Points: 0.5},
		},
	}
}

// A IA devolve leitura + pontos das abertas; não devolve mais nota.
func TestGradeFromScanReadsOpenPointsNotScore(t *testing.T) {
	srv, _ := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_correcao_scan",
			`{"answers":[{"item_index":0,"text":"4"},{"item_index":1,"text":"metade"}],"open_points":[{"item_index":1,"points":0.25}],"feedback":"Q2 incompleta."}`,
			"tool_use")
	})
	got, err := testClaude(t, srv.URL, 0).GradeFromScan(context.Background(), scanInput())
	if err != nil {
		t.Fatalf("GradeFromScan: %v", err)
	}
	if len(got.Answers) != 2 || got.Answers[1].Text != "metade" || got.OpenPoints[1] != 0.25 || len(got.OpenPoints) != 1 || got.Feedback != "Q2 incompleta." {
		t.Fatalf("resultado = %+v", got)
	}
}

func TestGradeFromScanRejectsNegativeOpenPoints(t *testing.T) {
	srv, _ := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_correcao_scan",
			`{"answers":[],"open_points":[{"item_index":1,"points":-1}],"feedback":""}`, "tool_use")
	})
	if _, err := testClaude(t, srv.URL, 0).GradeFromScan(context.Background(), scanInput()); err == nil {
		t.Fatal("quer erro para pontuação negativa")
	}
}

// Calibração de dez/2026: a leitura só lê. Sem pontos nem nota no esquema; as
// discursivas são corrigidas por texto.
func TestScanSchemaOnlyReads(t *testing.T) {
	s := scanGradeInputSchema()
	req := strings.Join(s.Required, ",")
	if req != "answers,feedback" {
		t.Fatalf("required = %s", req)
	}
	if _, ok := s.Properties.(map[string]any)["open_points"]; ok {
		t.Fatal("esquema da leitura ainda pede pontos")
	}
	if _, ok := s.Properties.(map[string]any)["score"]; ok {
		t.Fatal("esquema ainda pede score à IA")
	}
}

// O briefing da leitura não leva gabarito nem pesos: não induz a leitura e não
// paga tokens que ela não usa.
func TestGradeFromScanBriefingHasNoAnswerKey(t *testing.T) {
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_correcao_scan", `{"answers":[],"feedback":""}`, "tool_use")
	})
	if _, err := testClaude(t, srv.URL, 0).GradeFromScan(context.Background(), scanInput()); err != nil {
		t.Fatal(err)
	}
	body := string((*reqs)[0].Messages[0].Content[0])
	if strings.Contains(body, `\"Answer\"`) || strings.Contains(body, `\"Points\"`) || !strings.Contains(body, `\"Choices\"`) {
		t.Fatalf("briefing da leitura = %s", body)
	}
}
