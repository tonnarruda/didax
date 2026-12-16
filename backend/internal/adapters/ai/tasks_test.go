package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestParseTaskHeader(t *testing.T) {
	t.Parallel()

	got, err := parseTask("x", "---\nmodel: claude-opus-5-5\neffort: HIGH\nmax_tokens: 16000\n---\n# Corpo\n\nTexto")
	if err != nil {
		t.Fatal(err)
	}
	if got.model != "claude-opus-5-5" || got.effort != "high" || got.maxTokens != 16000 {
		t.Fatalf("cabeçalho = %+v", got)
	}
	if !strings.HasPrefix(got.system, "# Corpo") || strings.Contains(got.system, "model:") {
		t.Fatalf("cabeçalho vazou para o system prompt:\n%s", got.system)
	}
	if !strings.HasSuffix(got.system, userContentIsolationRule) {
		t.Fatal("system prompt sem regra de isolamento")
	}
}

func TestParseTaskWithoutHeaderUsesGlobals(t *testing.T) {
	t.Parallel()

	got, err := parseTask("x", "Só o texto")
	if err != nil {
		t.Fatal(err)
	}
	if got.model != "" || got.effort != "" || got.maxTokens != 0 {
		t.Fatalf("esperava campos vazios, veio %+v", got)
	}
}

func TestParseTaskRejectsBadHeader(t *testing.T) {
	t.Parallel()

	for name, raw := range map[string]string{
		"campo desconhecido": "---\nmodle: claude-sonnet-5\n---\ntexto",
		"effort inválido":    "---\neffort: turbo\n---\ntexto",
		"max_tokens baixo":   "---\nmax_tokens: 100\n---\ntexto",
		"sem fechamento":     "---\nmodel: claude-sonnet-5\ntexto",
		"corpo vazio":        "---\nmodel: claude-sonnet-5\n---\n",
	} {
		if _, err := parseTask("x", raw); err == nil {
			t.Errorf("%s: esperava erro", name)
		}
	}
}

func TestEveryTaskFileDeclaresModel(t *testing.T) {
	t.Parallel()

	for _, task := range allTasks() {
		if task.model == "" {
			t.Errorf("prompts/%s.md sem model no cabeçalho", task.name)
		}
	}
}

func TestSettingsForAppliesHeaderOverGlobals(t *testing.T) {
	t.Parallel()

	c := NewClaude(ClaudeOptions{APIKey: "k", Model: "claude-sonnet-5", Effort: "medium", MaxTokens: 8192})
	model, effort, maxTokens := c.settingsFor(taskPrompt{model: "claude-haiku-5-5", effort: "low", maxTokens: 2048})
	if model != "claude-haiku-5-5" || effort != anthropic.OutputConfigEffortLow || maxTokens != 2048 {
		t.Fatalf("cabeçalho não aplicado: %s %s %d", model, effort, maxTokens)
	}
	model, effort, maxTokens = c.settingsFor(taskPrompt{})
	if model != "claude-sonnet-5" || effort != anthropic.OutputConfigEffortMedium || maxTokens != 8192 {
		t.Fatalf("globais não aplicados: %s %s %d", model, effort, maxTokens)
	}
}

func TestRejectsForcedToolChoice(t *testing.T) {
	t.Parallel()

	for model, want := range map[string]bool{
		"claude-opus-5-5":   true,
		"claude-sonnet-5-5": true,
		"claude-fable-5-2":  true,
		"claude-sonnet-5":   false,
		"claude-opus-5":     false,
		"claude-haiku-5-5":  false,
	} {
		if got := rejectsForcedToolChoice(model); got != want {
			t.Errorf("%s: got %v, want %v", model, got, want)
		}
	}
}

func TestCallSendsTaskSettingsAndToolChoice(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		model      string
		wantChoice string
	}{
		{"claude-sonnet-5", "tool"},
		{"claude-opus-5-5", "auto"},
	} {
		var body struct {
			Model        string `json:"model"`
			MaxTokens    int    `json:"max_tokens"`
			OutputConfig struct {
				Effort string `json:"effort"`
			} `json:"output_config"`
			ToolChoice struct {
				Type                   string `json:"type"`
				DisableParallelToolUse bool   `json:"disable_parallel_tool_use"`
			} `json:"tool_choice"`
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("corpo inválido: %v", err)
			}
			streamToolUse(w, "emitir_feedback", `{"feedback":"ok"}`, "tool_use")
		}))
		c := testClaude(t, srv.URL, 0)
		task := taskPrompt{name: "x", system: "s", model: tc.model, effort: "high", maxTokens: 4096}
		if _, err := c.callTool(context.Background(), task, "u", "emitir_feedback", "d", feedbackInputSchema()); err != nil {
			t.Fatalf("%s: %v", tc.model, err)
		}
		srv.Close()
		if body.Model != tc.model || body.MaxTokens != 4096 || body.OutputConfig.Effort != "high" {
			t.Fatalf("%s: corpo = %+v", tc.model, body)
		}
		if body.ToolChoice.Type != tc.wantChoice {
			t.Fatalf("%s: tool_choice = %q, want %q", tc.model, body.ToolChoice.Type, tc.wantChoice)
		}
		// A-42: no auto, uma chamada da ferramenta só (sem paralelo).
		if tc.wantChoice == "auto" && !body.ToolChoice.DisableParallelToolUse {
			t.Fatalf("%s: auto sem disable_parallel_tool_use", tc.model)
		}
	}
}

func TestParseTaskStrictFlag(t *testing.T) {
	t.Parallel()
	off, err := parseTask("x", "---\nmodel: claude-sonnet-5-5\nstrict: false\n---\nTexto")
	if err != nil || !off.loose {
		t.Fatalf("strict: false → loose = %v, err %v; quer true", off.loose, err)
	}
	on, err := parseTask("x", "---\nmodel: claude-sonnet-5-5\n---\nTexto")
	if err != nil || on.loose {
		t.Fatalf("sem strict → loose = %v, err %v; quer false (strict ligado)", on.loose, err)
	}
}

// Prod 2026-11-30: com strict, a geração de questões e de prova devolvia um
// item vazio. As questões vão sem strict; o plano continua com strict.
func TestQuestionsToolGoesWithoutStrictPlanKeepsIt(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	strictByTool := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Tools []struct {
				Name   string `json:"name"`
				Strict *bool  `json:"strict"`
			} `json:"tools"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		for _, tl := range body.Tools {
			strictByTool[tl.Name] = tl.Strict != nil && *tl.Strict
		}
		mu.Unlock()
		if len(body.Tools) > 0 && body.Tools[0].Name == "emitir_questoes" {
			streamToolUse(w, "emitir_questoes", questionsToolInputJSON(), "tool_use")
			return
		}
		streamToolUse(w, toolName, planToolInputJSON(), "tool_use")
	}))
	t.Cleanup(srv.Close)
	c := testClaude(t, srv.URL, 0)
	if _, err := c.GenerateQuestions(context.Background(), ports.QuestionGeneration{
		Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1,
	}); err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	if _, err := c.Generate(context.Background(), lessonplan.WizardInput{
		Subject: "Matemática", Grade: "5º ano", Theme: "Frações", DurationMinutes: 50,
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if strictByTool["emitir_questoes"] {
		t.Fatal("emitir_questoes foi com strict")
	}
	if !strictByTool[toolName] {
		t.Fatal("o plano perdeu o strict")
	}
}

// Calibração de dez/2026: o prompt de sistema vai com cache_control, para o
// prefixo repetido (ferramentas e sistema) ser cobrado a 10% nas chamadas
// seguintes.
func TestCallMarksSystemPromptForCache(t *testing.T) {
	t.Parallel()
	var body struct {
		System []struct {
			CacheControl struct {
				Type string `json:"type"`
			} `json:"cache_control"`
		} `json:"system"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		streamToolUse(w, "emitir_feedback", `{"feedback":"ok"}`, "tool_use")
	}))
	defer srv.Close()
	task := taskPrompt{name: "x", system: "s", model: "claude-haiku-5-5", effort: "low", maxTokens: 1024}
	if _, err := testClaude(t, srv.URL, 0).callTool(context.Background(), task, "u", "emitir_feedback", "d", feedbackInputSchema()); err != nil {
		t.Fatal(err)
	}
	if len(body.System) != 1 || body.System[0].CacheControl.Type != "ephemeral" {
		t.Fatalf("system = %+v, quer cache_control ephemeral", body.System)
	}
}
