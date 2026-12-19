package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

func promptJSON(codes ...string) string {
	b, _ := json.Marshal(map[string]any{
		"title": "Carta ao prefeito", "theme": "praça", "description": "d", "goal": "g", "instructions": "i",
		"min_words": 100, "max_words": 200, "skill_codes": codes,
		"motivating_texts": []map[string]string{{"title": "t", "body": "b"}},
	})
	return string(b)
}

func writingInput() ports.PromptGenerationInput {
	return ports.PromptGenerationInput{Grade: "7º ano", Stage: "ef_finais", Genre: "Bilhete ou carta", Theme: "praça",
		AllowedSkills: []ports.SkillOption{
			{Code: "EF67LP17", Description: "Analisar a forma de organização das cartas de solicitação e de reclamação"},
			{Code: "EF67LP28", Description: "Ler romances infantojuvenis"},
		}}
}

// QA IA-PROFESSOR A-38: a proposta manda a lista oficial e só aceita códigos
// dela; de memória, a IA sugeria EF69LP04 (publicidade) para uma carta.
func TestWritingPromptKeepsOnlyListedSkills(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_proposta", promptJSON("EF69LP04", "ef67lp17"), "tool_use")
	})
	got, err := testClaude(t, srv.URL, 0).GenerateWritingPrompt(context.Background(), writingInput())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.SkillCodes, ",") != "EF67LP17" {
		t.Fatalf("códigos = %v, quer só EF67LP17", got.SkillCodes)
	}
	body, _ := json.Marshal((*reqs)[0].Messages)
	if !strings.Contains(string(body), "habilidades_permitidas") || !strings.Contains(string(body), "EF67LP17") {
		t.Fatalf("pedido sem a lista oficial: %.300s", body)
	}
	if len(*reqs) != 1 {
		t.Fatalf("chamadas = %d, quer 1", len(*reqs))
	}
}

func TestWritingPromptRetriesWhenNoListedSkill(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, "emitir_proposta", promptJSON("EF69LP04"), "tool_use") },
		func(w http.ResponseWriter) { streamToolUse(w, "emitir_proposta", promptJSON("EF67LP17"), "tool_use") },
	)
	got, err := testClaude(t, srv.URL, 0).GenerateWritingPrompt(context.Background(), writingInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 2 || strings.Join(got.SkillCodes, ",") != "EF67LP17" {
		t.Fatalf("chamadas = %d, códigos = %v", len(*reqs), got.SkillCodes)
	}
}

// QA IA-PROFESSOR A-42: com "Emite a correção por critério", o Sonnet 5.5
// emitia um critério por chamada e parava no primeiro (6 de 6 com esforço
// high). A descrição pede todos os critérios numa chamada só.
func TestWritingEvaluationAsksAllCriteriaInOneCall(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_correcao", `{"criteria":[],"strengths":[],"difficulties":[],"next_steps":[],"rewrite_guidance":"","off_topic":false,"off_genre":false}`, "tool_use")
	})
	_, _ = testClaude(t, srv.URL, 0).EvaluateWriting(context.Background(), ports.EvaluationInput{Text: "t"})
	tools, _ := json.Marshal((*reqs)[0].Tools)
	if !strings.Contains(string(tools), "única chamada") {
		t.Fatalf("descrição da ferramenta sem a regra de chamada única: %s", tools)
	}
}
