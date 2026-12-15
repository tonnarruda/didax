package config

import (
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"
)

func env(kv map[string]string) func(string) string {
	return func(k string) string { return kv[k] }
}

func minimal() map[string]string {
	return map[string]string{"ENV": "local", "MONGO_URI": "mongodb://didax:didax-dev@localhost:27028/?authSource=admin"}
}

func with(base map[string]string, kv ...string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(env(minimal()))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Env:               "local",
		Port:              8090,
		LogLevel:          slog.LevelInfo,
		MongoURI:          "mongodb://didax:didax-dev@localhost:27028/?authSource=admin",
		MongoDB:           "didax",
		MongoIndexTimeout: 60 * time.Second,
		MongoLocalPort:    27028,
		AuthMode:          "dev",
		SeedCurriculum:    true,
		Backoffice:        BackofficeSeed{Email: "ops@didax.com.br", Name: "Operação Didax"},
		Auth: Auth{
			Issuer:          "didax",
			Audience:        "didax-api",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 7 * 24 * time.Hour,
			InviteTTL:       14 * 24 * time.Hour,
			BcryptCost:      12,
		},
		AI: AI{Model: "claude-sonnet-5", Effort: "medium", MaxTokens: 8192, Timeout: 120 * time.Second},
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("cfg = %+v\nquero %+v", cfg, want)
	}
}

func TestExplicitValues(t *testing.T) {
	cfg, err := Load(env(with(minimal(),
		"ENV", "test",
		"PORT", "9000",
		"LOG_LEVEL", "debug",
		"MONGO_URI", "mongodb+srv://cluster.example.net",
		"MONGO_DB", "didax_e2e",
		"MONGO_INDEX_TIMEOUT", "5s",
		"SEED_CURRICULUM", "false",
	)))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "test" || cfg.Port != 9000 || cfg.LogLevel != slog.LevelDebug || cfg.MongoDB != "didax_e2e" ||
		cfg.MongoIndexTimeout != 5*time.Second || cfg.SeedCurriculum || !strings.HasPrefix(cfg.MongoURI, "mongodb+srv://") {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestBlankValuesUseDefaults(t *testing.T) {
	cfg, err := Load(env(with(minimal(), "PORT", "  ", "MONGO_DB", "")))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8090 || cfg.MongoDB != "didax" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

// BR-10 / AC-11 (parte de config; a saída do processo é testada em cmd/api na T-14).
func TestBR10DevAuthOnlyInLocalOrTest(t *testing.T) {
	for _, e := range []string{"local", "test"} {
		if _, err := Load(env(with(minimal(), "ENV", e, "AUTH_MODE", "dev"))); err != nil {
			t.Errorf("ENV=%s com dev: %v", e, err)
		}
	}
	_, err := Load(env(with(minimal(), "ENV", "production", "AUTH_MODE", "dev")))
	if err == nil || !strings.Contains(err.Error(), "BR-10") {
		t.Fatalf("ENV=production AUTH_MODE=dev: erro = %v, quero citando BR-10", err)
	}
	// AUTH_MODE ausente também é dev: produção sem AUTH_MODE não sobe.
	if _, err := Load(env(with(minimal(), "ENV", "production"))); err == nil || !strings.Contains(err.Error(), "BR-10") {
		t.Fatalf("ENV=production sem AUTH_MODE: erro = %v", err)
	}
}

// ENV obrigatória: sem ela, a API não sobe (nem cai em "local" com dev auth).
func TestEnvIsRequired(t *testing.T) {
	_, err := Load(env(map[string]string{"MONGO_URI": "mongodb://x"}))
	if err == nil || !strings.Contains(err.Error(), "ENV é obrigatória") {
		t.Fatalf("erro = %v", err)
	}
}

func TestInvalidValues(t *testing.T) {
	cases := []struct {
		key, value, msg string
	}{
		{"ENV", "prod", "ENV="},
		{"PORT", "0", "PORT="},
		{"PORT", "70000", "PORT="},
		{"PORT", "abc", "PORT="},
		{"LOG_LEVEL", "verbose", "LOG_LEVEL="},
		{"MONGO_URI", "postgres://x", "MONGO_URI deve começar"},
		{"MONGO_DB", "didax.v3", "MONGO_DB="},
		{"MONGO_DB", strings.Repeat("a", 64), "MONGO_DB="},
		{"MONGO_INDEX_TIMEOUT", "60", "MONGO_INDEX_TIMEOUT="},
		{"MONGO_INDEX_TIMEOUT", "-1s", "MONGO_INDEX_TIMEOUT="},
		{"AUTH_MODE", "oauth", "AUTH_MODE="},
		{"SEED_CURRICULUM", "sim", "SEED_CURRICULUM="},
	}
	for _, c := range cases {
		t.Run(c.key+"="+c.value, func(t *testing.T) {
			cfg, err := Load(env(with(minimal(), c.key, c.value)))
			if err == nil || !strings.Contains(err.Error(), c.msg) {
				t.Fatalf("erro = %v, quero contendo %q", err, c.msg)
			}
			if !reflect.DeepEqual(cfg, Config{}) {
				t.Fatalf("com erro, cfg deveria ser o valor zero: %+v", cfg)
			}
		})
	}
}

func TestMongoURIRequired(t *testing.T) {
	if _, err := Load(env(map[string]string{"ENV": "local"})); err == nil || !strings.Contains(err.Error(), "MONGO_URI é obrigatória") {
		t.Fatalf("erro = %v", err)
	}
}

// Todos os problemas saem de uma vez, um por linha.
func TestAllProblemsReportedTogether(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "x", "SEED_CURRICULUM": "talvez"}))
	if err == nil {
		t.Fatal("quero erro")
	}
	for _, want := range []string{"ENV é obrigatória", "PORT=", "MONGO_URI é obrigatória", "SEED_CURRICULUM="} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("erro sem %q:\n%v", want, err)
		}
	}
	if n := strings.Count(err.Error(), "\n  - "); n != 4 {
		t.Errorf("%d problemas listados, quero 4:\n%v", n, err)
	}
}

func TestDevAuthAllowed(t *testing.T) {
	for e, want := range map[string]bool{"local": true, "test": true, "production": false, "": false, "staging": false} {
		if got := DevAuthAllowed(e); got != want {
			t.Errorf("DevAuthAllowed(%q) = %v, quero %v", e, got, want)
		}
	}
}

// Seed do usuário do backoffice no boot: padrões, troca por variável, senha mascarada.
func TestBackofficeSeed(t *testing.T) {
	cfg, err := load(minimal())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Backoffice.Enabled() || cfg.Backoffice.Email != "ops@didax.com.br" || cfg.Backoffice.Name != "Operação Didax" {
		t.Fatalf("padrão = %v", cfg.Backoffice)
	}
	cfg, err = load(with(minimal(), "PASSWORD_BACKOFFICE", "Segredo-do-ops-1", "SEED_BACKOFFICE_EMAIL", " Outro@Didax.com.br ", "SEED_BACKOFFICE_NAME", "Equipe Ops"))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Backoffice.Enabled() || cfg.Backoffice.Email != "outro@didax.com.br" || cfg.Backoffice.Name != "Equipe Ops" {
		t.Fatalf("trocado = %v", cfg.Backoffice)
	}
	if s := fmt.Sprintf("%v %+v", cfg.Backoffice, cfg); strings.Contains(s, "Segredo") {
		t.Fatalf("senha vazou: %s", s)
	}
	if _, err := load(with(minimal(), "SEED_BACKOFFICE_EMAIL", "sem-arroba")); err == nil {
		t.Fatal("aceitou e-mail sem @")
	}
}
