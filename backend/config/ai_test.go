package config

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// SPEC-004 §4.4: padrões da main e faixas.
func TestAIDefaults(t *testing.T) {
	cfg, err := load(minimal())
	if err != nil {
		t.Fatal(err)
	}
	want := AI{Model: "claude-sonnet-5", Effort: "medium", MaxTokens: 8192, Timeout: 120 * time.Second}
	if cfg.AI != want || cfg.AI.Enabled() {
		t.Fatalf("= %+v", cfg.AI)
	}
}

func TestAIValues(t *testing.T) {
	cfg, err := load(with(minimal(), "ANTHROPIC_API_KEY", "sk-teste", "AI_MODEL", "claude-haiku-5-5", "AI_EFFORT", "xhigh",
		"AI_MAX_TOKENS", "32000", "AI_TIMEOUT", "10m", "ANTHROPIC_BASE_URL", "http://127.0.0.1:8099/"))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AI.Enabled() || cfg.AI.BaseURL != "http://127.0.0.1:8099" || cfg.AI.Model != "claude-haiku-5-5" || cfg.AI.Effort != "xhigh" || cfg.AI.MaxTokens != 32000 || cfg.AI.Timeout != 10*time.Minute {
		t.Fatalf("= %+v", cfg.AI)
	}
	// CLAUDE_API_KEY é aceita como na main; ANTHROPIC_API_KEY vence.
	cfg, _ = load(with(minimal(), "CLAUDE_API_KEY", "sk-antiga"))
	if cfg.AI.APIKey != "sk-antiga" {
		t.Fatal("CLAUDE_API_KEY ignorada")
	}
	cfg, _ = load(with(minimal(), "CLAUDE_API_KEY", "sk-antiga", "ANTHROPIC_API_KEY", "sk-nova"))
	if cfg.AI.APIKey != "sk-nova" {
		t.Fatal("ANTHROPIC_API_KEY não venceu")
	}
}

func TestAIInvalid(t *testing.T) {
	cases := map[string][]string{
		"AI_EFFORT":           {"AI_EFFORT", "turbo"},
		"AI_MAX_TOKENS":       {"AI_MAX_TOKENS", "1023"},
		"AI_MAX_TOKENS=32001": {"AI_MAX_TOKENS", "32001"},
		"AI_MAX_TOKENS=x":     {"AI_MAX_TOKENS", "x"},
		"AI_TIMEOUT":          {"AI_TIMEOUT", "9s"},
		"AI_TIMEOUT=11m":      {"AI_TIMEOUT", "11m"},
	}
	for name, kv := range cases {
		_, err := load(with(minimal(), kv...))
		if err == nil || !strings.Contains(err.Error(), kv[0]) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Produção sem chave não sobe; a chave nunca aparece em mensagem de erro.
func TestAIProductionKey(t *testing.T) {
	_, err := load(with(productionEnv(t), "ANTHROPIC_API_KEY", ""))
	if err == nil || !strings.Contains(err.Error(), "ANTHROPIC_API_KEY é obrigatória com ENV=production") {
		t.Fatalf("sem chave: %v", err)
	}
	_, err = load(with(productionEnv(t), "ANTHROPIC_API_KEY", "sk-segredo-123", "AI_EFFORT", "turbo"))
	if err == nil || strings.Contains(err.Error(), "sk-segredo-123") {
		t.Fatalf("erro vazou a chave ou não falhou: %v", err)
	}
	if _, err := load(productionEnv(t)); err != nil {
		t.Fatalf("produção completa: %v", err)
	}
}

// A chave nunca aparece quando a configuração é impressa.
func TestAIStringMasksKey(t *testing.T) {
	cfg, _ := load(with(minimal(), "ANTHROPIC_API_KEY", "sk-segredo-123"))
	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), cfg.AI.String()} {
		if strings.Contains(out, "sk-segredo-123") || !strings.Contains(out, "APIKey:***") {
			t.Fatalf("impresso: %s", out)
		}
	}
	if s := (AI{}).String(); !strings.Contains(s, "APIKey: ") {
		t.Fatalf("sem chave: %s", s)
	}
}

// NF-11: fora de produção, a API real só com AI_ALLOW_REAL_CALLS=true.
func TestAIRealCallsGuard(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		enabled bool
		blocked bool
	}{
		{"local com chave e API real", with(minimal(), "ANTHROPIC_API_KEY", "sk"), false, true},
		{"local com a URL real explícita", with(minimal(), "ANTHROPIC_API_KEY", "sk", "ANTHROPIC_BASE_URL", "https://API.anthropic.com"), false, true},
		{"local autorizado", with(minimal(), "ANTHROPIC_API_KEY", "sk", "AI_ALLOW_REAL_CALLS", "true"), true, false},
		{"local com o mock", with(minimal(), "ANTHROPIC_API_KEY", "sk", "ANTHROPIC_BASE_URL", "http://localhost:8099"), true, false},
		{"local sem chave", minimal(), false, false},
		{"produção", with(productionEnv(t), "ANTHROPIC_API_KEY", "sk"), true, false},
	}
	for _, c := range cases {
		cfg, err := load(c.env)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if cfg.AI.Enabled() != c.enabled || cfg.AI.RealCallsBlocked != c.blocked {
			t.Fatalf("%s: %+v", c.name, cfg.AI)
		}
	}
	for _, bad := range []map[string]string{
		with(minimal(), "AI_ALLOW_REAL_CALLS", "talvez"),
		with(minimal(), "ANTHROPIC_BASE_URL", "localhost:8099"),
		with(minimal(), "ANTHROPIC_BASE_URL", "ftp://mock"),
		with(productionEnv(t), "ANTHROPIC_API_KEY", "sk", "ANTHROPIC_BASE_URL", "http://127.0.0.1:8099"),
	} {
		if _, err := load(bad); err == nil {
			t.Fatalf("aceitou %v", bad)
		}
	}
	if s := (AI{APIKey: "sk-segredo", BaseURL: "http://m"}).String(); strings.Contains(s, "segredo") || !strings.Contains(s, "BaseURL:http://m") {
		t.Fatalf("String = %s", s)
	}
}
