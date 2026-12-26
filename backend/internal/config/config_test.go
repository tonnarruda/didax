package config_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/config"
)

func TestDefaults(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")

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
	if cfg.AIProvider != config.AIClaude {
		t.Errorf("AIProvider = %q, quer claude", cfg.AIProvider)
	}
	if !cfg.UseMongo() {
		t.Error("sem MONGO_URI definida, o padrão deveria apontar para o MongoDB local")
	}
	if cfg.AISchoolQuota != 1000 {
		t.Errorf("AISchoolQuota = %d, quer 1000", cfg.AISchoolQuota)
	}
}

func TestEmptyMongoURIIsRejected(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
	t.Setenv("MONGO_URI", "")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")

	if _, err := config.Load(); err == nil {
		t.Fatal("deveria falhar sem MONGO_URI")
	} else if !strings.Contains(err.Error(), "MONGO_URI") {
		t.Errorf("erro não menciona MONGO_URI: %v", err)
	}
}

// AI_DEBUG_DIR grava texto de aluno em disco: só fora de produção.
func TestAIDebugDirRejectedInProduction(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	t.Setenv("AI_DEBUG_DIR", "/tmp/ia-debug")

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "AI_DEBUG_DIR") {
		t.Fatalf("deveria recusar AI_DEBUG_DIR em produção, erro = %v", err)
	}
}

func TestFakeProviderIsRejected(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "fake")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")

	if _, err := config.Load(); err == nil {
		t.Fatal("deveria rejeitar AI_PROVIDER=fake")
	}
}

func TestJWTModeRequiresPrivateKey(t *testing.T) {
	t.Setenv("AUTH_MODE", "jwt")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")

	t.Run("sem chave", func(t *testing.T) {
		t.Setenv("JWT_PRIVATE_KEY", "")
		t.Setenv("JWT_PRIVATE_KEY_FILE", "")
		if _, err := config.Load(); err == nil {
			t.Fatal("deveria falhar sem JWT_PRIVATE_KEY")
		} else if !strings.Contains(err.Error(), "JWT_PRIVATE_KEY") {
			t.Errorf("erro não menciona JWT_PRIVATE_KEY: %v", err)
		}
	})

	t.Run("chave presente", func(t *testing.T) {
		t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
		if _, err := config.Load(); err != nil {
			t.Errorf("chave presente rejeitada: %v", err)
		}
	})
}

func TestClaudeProviderRequiresAPIKey(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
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
	t.Setenv("ENV", "test")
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
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	t.Setenv("AI_EFFORT", "turbo")
	if _, err := config.Load(); err == nil {
		t.Fatal("deveria rejeitar AI_EFFORT inválido")
	}
}

func TestConfigRejectsAIBoundsAndDurations(t *testing.T) {
	base := func(t *testing.T) {
		t.Helper()
		t.Setenv("AUTH_MODE", "dev")
		t.Setenv("AI_PROVIDER", "claude")
		t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	}
	t.Run("tokens baixos", func(t *testing.T) {
		base(t)
		t.Setenv("AI_MAX_TOKENS", "512")
		if _, err := config.Load(); err == nil {
			t.Fatal("esperava rejeitar AI_MAX_TOKENS=512")
		}
	})
	t.Run("tokens altos", func(t *testing.T) {
		base(t)
		t.Setenv("AI_MAX_TOKENS", "32001")
		if _, err := config.Load(); err == nil {
			t.Fatal("esperava rejeitar AI_MAX_TOKENS=32001")
		}
	})
	t.Run("purge zero", func(t *testing.T) {
		base(t)
		t.Setenv("PURGE_INTERVAL", "0")
		if _, err := config.Load(); err == nil {
			t.Fatal("esperava rejeitar PURGE_INTERVAL=0")
		}
	})
	t.Run("timeout zero", func(t *testing.T) {
		base(t)
		t.Setenv("AI_TIMEOUT", "0")
		if _, err := config.Load(); err == nil {
			t.Fatal("esperava rejeitar AI_TIMEOUT=0")
		}
	})
}

func TestClaudeAPIKeyAlias(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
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
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-already-set")
	_ = os.Unsetenv("CLAUDE_API_KEY")

	if err := config.LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv("AI_PROVIDER"); got != "claude" {
		t.Errorf("AI_PROVIDER = %q", got)
	}
	if got := os.Getenv("ANTHROPIC_API_KEY"); got != "sk-already-set" {
		t.Errorf("ANTHROPIC_API_KEY sobrescrita para %q", got)
	}
	if got := os.Getenv("CLAUDE_API_KEY"); got != "sk-from-file" {
		t.Errorf("CLAUDE_API_KEY = %q, quer sk-from-file", got)
	}
}

func TestInvalidValuesAreRejected(t *testing.T) {
	cases := map[string]map[string]string{
		"modo de auth desconhecido": {"AUTH_MODE": "oauth", "AI_PROVIDER": "claude", "ANTHROPIC_API_KEY": "sk"},
		"provedor de ia desconhecido": {
			"AUTH_MODE": "dev", "AI_PROVIDER": "gpt",
		},
		"porta fora do intervalo": {"AUTH_MODE": "dev", "PORT": "99999", "AI_PROVIDER": "claude", "ANTHROPIC_API_KEY": "sk"},
		"porta não numérica":      {"AUTH_MODE": "dev", "PORT": "oitenta", "AI_PROVIDER": "claude", "ANTHROPIC_API_KEY": "sk"},
		"duração inválida":        {"AUTH_MODE": "dev", "TRASH_TTL": "trinta dias", "AI_PROVIDER": "claude", "ANTHROPIC_API_KEY": "sk"},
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

func TestDevAuthRejectedInProductionAndTunnel(t *testing.T) {
	base := func(t *testing.T) {
		t.Helper()
		t.Setenv("AUTH_MODE", "dev")
		t.Setenv("AI_PROVIDER", "claude")
		t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
		t.Setenv("ENV", "development")
		t.Setenv("NGROK", "")
		t.Setenv("NGROK_URL", "")
		t.Setenv("NGROK_TUNNEL", "")
	}

	rejected := []struct {
		name string
		key  string
		val  string
		want string
	}{
		// F0-03: o modo dev precisa ser pedido; ENV ausente ou outro ambiente recusa.
		{"ENV ausente", "ENV", "", "ENV ausente"},
		{"ENV=staging", "ENV", "staging", "ENV=staging"},
		{"ENV=homolog", "ENV", "homolog", "ENV=homolog"},
		{"ENV=production", "ENV", "production", "ENV=production"},
		{"ENV=prod", "ENV", "prod", "ENV=prod"},
		{"ENV=PRODUCTION", "ENV", "PRODUCTION", "ENV=production"},
		{"NGROK", "NGROK", "1", "NGROK"},
		{"NGROK_URL", "NGROK_URL", "https://x.ngrok-free.app", "NGROK_URL"},
		{"NGROK_TUNNEL", "NGROK_TUNNEL", "1", "NGROK_TUNNEL"},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			base(t)
			t.Setenv(tc.key, tc.val)
			err := mustLoadError(t)
			if !strings.Contains(err.Error(), "AUTH_MODE=dev") {
				t.Errorf("erro não menciona AUTH_MODE=dev: %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("erro não menciona %q: %v", tc.want, err)
			}
		})
	}

	for _, env := range []string{"development", "dev", "local", "test", "DEVELOPMENT"} {
		t.Run("permitido com ENV="+env, func(t *testing.T) {
			base(t)
			t.Setenv("ENV", env)
			if _, err := config.Load(); err != nil {
				t.Fatalf("AUTH_MODE=dev com ENV=%s deveria subir: %v", env, err)
			}
		})
	}

	t.Run("jwt em production", func(t *testing.T) {
		base(t)
		t.Setenv("AUTH_MODE", "jwt")
		t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
		t.Setenv("ENV", "production")
		t.Setenv("AUTH_DEMO_PASSWORD", "senha-propria-do-ambiente")
		if _, err := config.Load(); err != nil {
			t.Fatalf("AUTH_MODE=jwt em production: %v", err)
		}
	})

	t.Run("senha demo padrão recusada em production com seed religado", func(t *testing.T) {
		for _, val := range []string{"", config.DefaultDemoPassword} {
			base(t)
			t.Setenv("AUTH_MODE", "jwt")
			t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
			t.Setenv("ENV", "production")
			t.Setenv("AUTH_SEED_DEMO", "true")
			t.Setenv("AUTH_DEMO_PASSWORD", val)
			err := mustLoadError(t)
			if !strings.Contains(err.Error(), "AUTH_DEMO_PASSWORD") {
				t.Errorf("AUTH_DEMO_PASSWORD=%q: erro não cita a senha demo: %v", val, err)
			}
		}
	})

	t.Run("production sem seed demo não exige senha demo (SPEC-015 LG-05)", func(t *testing.T) {
		base(t)
		t.Setenv("AUTH_MODE", "jwt")
		t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
		t.Setenv("ENV", "production")
		t.Setenv("AUTH_SEED_DEMO", "")
		t.Setenv("AUTH_DEMO_PASSWORD", "")
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("production sem seed deveria subir: %v", err)
		}
		if cfg.SeedDemo {
			t.Fatal("seed demo ligado em production por padrão")
		}
	})

	t.Run("senha demo padrão aceita fora de production", func(t *testing.T) {
		base(t)
		t.Setenv("AUTH_MODE", "jwt")
		t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
		t.Setenv("AUTH_DEMO_PASSWORD", "")
		if _, err := config.Load(); err != nil {
			t.Fatalf("local com senha padrão deveria subir: %v", err)
		}
	})

	t.Run("jwt com NGROK", func(t *testing.T) {
		base(t)
		t.Setenv("AUTH_MODE", "jwt")
		t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
		t.Setenv("NGROK", "1")
		if _, err := config.Load(); err != nil {
			t.Fatalf("AUTH_MODE=jwt com NGROK: %v", err)
		}
	})
}

func mustLoadError(t *testing.T) error {
	t.Helper()
	_, err := config.Load()
	if err == nil {
		t.Fatal("esperava falha no boot")
	}
	return err
}

func TestIsProduction(t *testing.T) {
	t.Setenv("ENV", "")
	if config.IsProduction() {
		t.Fatal("ENV vazio não é produção")
	}
	t.Setenv("ENV", "development")
	if config.IsProduction() {
		t.Fatal("development não é produção")
	}
	t.Setenv("ENV", "production")
	if !config.IsProduction() {
		t.Fatal("ENV=production deveria ser produção")
	}
	t.Setenv("ENV", "PROD")
	if !config.IsProduction() {
		t.Fatal("ENV=prod deveria ser produção")
	}
}

func TestLogLevelParsing(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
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

func TestR2RequiresAllFieldsAndBlobKey(t *testing.T) {
	t.Setenv("ENV", "test")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	t.Setenv("JWT_PRIVATE_KEY_FILE", "x.pem")
	t.Setenv("R2_BUCKET", "didax")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "R2 incompleto") || !strings.Contains(err.Error(), "BLOB_ENCRYPTION_KEY") {
		t.Fatalf("R2 parcial deveria recusar, err = %v", err)
	}
	t.Setenv("R2_ACCOUNT_ID", "conta")
	t.Setenv("R2_ACCESS_KEY_ID", "ak")
	t.Setenv("R2_SECRET_ACCESS_KEY", "sk")
	t.Setenv("BLOB_ENCRYPTION_KEY", strings.Repeat("ab", 32))
	c, err := config.Load()
	if err != nil || !c.UseObjectStorage() {
		t.Fatalf("R2 completo deveria subir: %v", err)
	}
	t.Setenv("SHEET_TOKEN_KEY", "curta")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "SHEET_TOKEN_KEY") {
		t.Fatalf("SHEET_TOKEN_KEY inválida deveria recusar, err = %v", err)
	}
}

func TestFluencyPipelineInterval(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FluencyPipelineInterval != 2*time.Second {
		t.Fatalf("intervalo padrão do worker = %s, quer 2s", cfg.FluencyPipelineInterval)
	}
	t.Setenv("FLUENCY_PIPELINE_INTERVAL", "5s")
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FluencyPipelineInterval != 5*time.Second {
		t.Fatalf("intervalo configurado = %s, quer 5s", cfg.FluencyPipelineInterval)
	}
}

func TestFluencyAudioTTLDays(t *testing.T) {
	t.Setenv("AUTH_MODE", "dev")
	t.Setenv("ENV", "test")
	t.Setenv("AI_PROVIDER", "claude")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FluencyAudioTTLDays != 90 {
		t.Fatalf("TTL padrão = %d, quer 90", cfg.FluencyAudioTTLDays)
	}
	t.Setenv("FLUENCY_AUDIO_TTL_DAYS", "30")
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FluencyAudioTTLDays != 30 {
		t.Fatalf("TTL configurado = %d, quer 30", cfg.FluencyAudioTTLDays)
	}
}
