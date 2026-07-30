package config_test

import (
	"strings"
	"os"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/config"
)

func TestDefaults(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev") // dev não exige segredo

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, quer 8080", cfg.Port)
	}
	if cfg.MongoDB != "didax" {
		t.Errorf("MongoDB = %q", cfg.MongoDB)
	}
	if cfg.AIProvider != config.AIFake {
		t.Errorf("AIProvider = %q, quer fake", cfg.AIProvider)
	}
	if !cfg.UseMongo() {
		t.Error("sem MONGO_URI definida, o padrão deveria apontar para o MongoDB local")
	}
}

func TestEmptyMongoURIMeansNoDatabase(t *testing.T) {
	// Regressão: `MONGO_URI=` é a forma de pedir a API sem banco (é o que o
	// Makefile faz em `make run`). Antes, a variável vazia caía no valor padrão e
	// o processo morria no boot tentando conectar.
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("MONGO_URI", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.MongoURI != "" {
		t.Errorf("MongoURI = %q, quer vazia", cfg.MongoURI)
	}
	if cfg.UseMongo() {
		t.Error("UseMongo() deveria ser false com MONGO_URI vazia")
	}
}

func TestJWTModeRequiresStrongSecret(t *testing.T) {
	t.Setenv("AUTH_MODE", "jwt")

	t.Run("sem segredo", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "")
		if _, err := config.Load(); err == nil {
			t.Fatal("deveria falhar sem JWT_SECRET")
		} else if !strings.Contains(err.Error(), "JWT_SECRET") {
			t.Errorf("erro não menciona JWT_SECRET: %v", err)
		}
	})

	t.Run("segredo curto", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "curto")
		if _, err := config.Load(); err == nil {
			t.Fatal("deveria falhar com segredo abaixo de 32 caracteres")
		}
	})

	t.Run("segredo válido", func(t *testing.T) {
		t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
		if _, err := config.Load(); err != nil {
			t.Errorf("segredo válido rejeitado: %v", err)
		}
	})
}

func TestClaudeProviderRequiresAPIKey(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("CLAUDE_API_KEY", "")

	if _, err := config.Load(); err == nil {
		t.Fatal("deveria falhar sem ANTHROPIC_API_KEY")
	} else if !strings.Contains(err.Error(), "ANTHROPIC_API_KEY") {
		t.Errorf("erro não menciona a chave: %v", err)
	}

	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AIModel != "claude-sonnet-5" {
		t.Errorf("AIModel = %q, quer claude-sonnet-5", cfg.AIModel)
	}
	if cfg.AIEffort != "medium" {
		t.Errorf("AIEffort = %q, quer medium", cfg.AIEffort)
	}
	if cfg.AIMaxTokens != 8192 {
		t.Errorf("AIMaxTokens = %d, quer 8192", cfg.AIMaxTokens)
	}
}

func TestClaudeSpeedOverrides(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	t.Setenv("AI_MODEL", "claude-haiku-4-5")
	t.Setenv("AI_EFFORT", "low")
	t.Setenv("AI_MAX_TOKENS", "4096")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AIModel != "claude-haiku-4-5" {
		t.Errorf("AIModel = %q", cfg.AIModel)
	}
	if cfg.AIEffort != "low" {
		t.Errorf("AIEffort = %q", cfg.AIEffort)
	}
	if cfg.AIMaxTokens != 4096 {
		t.Errorf("AIMaxTokens = %d", cfg.AIMaxTokens)
	}
}

func TestClaudeRejectsInvalidEffort(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	t.Setenv("AI_EFFORT", "turbo")
	if _, err := config.Load(); err == nil {
		t.Fatal("deveria rejeitar AI_EFFORT inválido")
	}
}

func TestClaudeAPIKeyAlias(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("CLAUDE_API_KEY", "sk-ant-via-claude")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AnthropicAPIKey != "sk-ant-via-claude" {
		t.Errorf("AnthropicAPIKey = %q, quer a CLAUDE_API_KEY", cfg.AnthropicAPIKey)
	}
}

func TestLoadDotEnvDoesNotOverrideExisting(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/.env"
	if err := os.WriteFile(path, []byte("AI_PROVIDER=claude\nCLAUDE_API_KEY=sk-from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("AI_PROVIDER", "fake") // já definida — não pode ser sobrescrita
	_ = os.Unsetenv("CLAUDE_API_KEY")
	_ = os.Unsetenv("ANTHROPIC_API_KEY")

	if err := config.LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv("AI_PROVIDER"); got != "fake" {
		t.Errorf("AI_PROVIDER sobrescrita para %q", got)
	}
	if got := os.Getenv("CLAUDE_API_KEY"); got != "sk-from-file" {
		t.Errorf("CLAUDE_API_KEY = %q, quer sk-from-file", got)
	}
}

func TestInvalidValuesAreRejected(t *testing.T) {
	cases := map[string]map[string]string{
		"modo de auth desconhecido": {"AUTH_MODE": "oauth"},
		"provedor de ia desconhecido": {
			"AUTH_MODE": "dev", "AI_PROVIDER": "gpt",
		},
		"porta fora do intervalo": {"AUTH_MODE": "dev", "PORT": "99999"},
		"porta não numérica":      {"AUTH_MODE": "dev", "PORT": "oitenta"},
		"duração inválida":        {"AUTH_MODE": "dev", "TRASH_TTL": "trinta dias"},
	}
	for name, envs := range cases {
		t.Run(name, func(t *testing.T) {
			for k, v := range envs {
				t.Setenv(k, v)
			}
			if _, err := config.Load(); err == nil {
				t.Errorf("%s: deveria ter falhado", name)
			}
		})
	}
}

func TestLogLevelParsing(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	for value, want := range map[string]string{
		"debug": "DEBUG", "info": "INFO", "warn": "WARN", "error": "ERROR",
		"BARULHO": "INFO", // valor desconhecido cai no padrão
	} {
		t.Setenv("LOG_LEVEL", value)
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("LOG_LEVEL=%s: %v", value, err)
		}
		if got := cfg.LogLevel.String(); got != want {
			t.Errorf("LOG_LEVEL=%s → %s, quer %s", value, got, want)
		}
	}
}
