package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestDiagnoseReadingSendsMarksAndUsesSonnet(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_diagnostico", `{"level":"leitor_fluente","summary":"s","strengths":["a"],"difficulties":[{"text":"d","words":["pato"]}],"next_steps":["n"],"student_message":"m"}`, "tool_use")
	})
	mark, _ := literacy.MarkFor("EF2")
	out, err := testClaude(t, srv.URL, 0).DiagnoseReading(context.Background(), ports.ReadingDiagnosisInput{Grade: "2º ano", Text: "O gato", TextWords: 2, Mark: &mark,
		Metrics: literacy.ReadingMetrics{WCPM: 70, Accuracy: 0.95}, Deviations: []literacy.AlignedWord{{Op: literacy.OpSubstitution, Ref: "gato", Read: "pato", LowRec: true}}})
	if err != nil || out.Level != literacy.LevelFluent || out.Difficulties[0].Words[0] != "pato" || out.PromptHash == "" {
		t.Fatalf("%+v %v", out, err)
	}
	if !strings.HasPrefix(out.Model, "claude-sonnet") {
		t.Fatalf("modelo = %s, quer Sonnet", out.Model)
	}
	body, _ := json.Marshal((*reqs)[0].Messages)
	for _, s := range []string{"velocidade_acima_de", "CAEd", "palavras_corretas_por_minuto", "duvidoso", "desvios"} {
		if !strings.Contains(string(body), s) {
			t.Errorf("pedido sem %q: %.500s", s, body)
		}
	}
}
