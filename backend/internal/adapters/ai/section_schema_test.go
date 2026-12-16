package ai

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// QA IA-PROFESSOR A-16: revisão de uma seção manda à IA só o campo dela, com
// limite de saída pequeno; o plano inteiro continua com o esquema completo.
func TestTransformSectionSendsOnlyThatField(t *testing.T) {
	t.Parallel()
	srv, body := captureServer(t, toolName, `{"summary":"Gerei a rubrica.","assessment":["Critério: Insuficiente — x; Básico — y; Adequado — z; Avançado — w"]}`)
	c := testClaude(t, srv.URL, 0)
	out, err := c.Transform(context.Background(), lessonplan.TransformInput{
		Action: lessonplan.ActionGenerateRubric, Section: lessonplan.SectionAssessment,
		Info: lessonplan.Info{Title: "Frações", DurationMinutes: 50}, Content: lessonplan.Content{Objectives: []string{"o"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Content.Assessment) != 1 || out.Summary != "Gerei a rubrica." {
		t.Fatalf("saída = %+v", out)
	}
	req := body()
	if mt, _ := req["max_tokens"].(float64); mt != 4096 {
		t.Errorf("max_tokens = %v, quer 4096 para uma seção", req["max_tokens"])
	}
	tools, _ := req["tools"].([]any)
	schema := tools[0].(map[string]any)["input_schema"].(map[string]any)
	props := schema["properties"].(map[string]any)
	if len(props) != 2 || props["assessment"] == nil || props["summary"] == nil {
		t.Errorf("esquema da seção = %v, quer só summary e assessment", props)
	}
}

func TestSectionMaxTokens(t *testing.T) {
	t.Parallel()
	if sectionMaxTokens(lessonplan.SectionStages) != 8192 || sectionMaxTokens(lessonplan.SectionHomework) != 4096 {
		t.Fatal("limites por seção mudaram")
	}
	if _, ok := sectionJSONField(lessonplan.SectionAll); ok {
		t.Fatal("plano inteiro não tem esquema de seção")
	}
}
