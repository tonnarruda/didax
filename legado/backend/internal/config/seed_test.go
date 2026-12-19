package config_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/config"
)

// SPEC-015 LG-05: seed de demonstração desligado em produção, salvo opt-in.
func TestSeedDemoDefaults(t *testing.T) {
	setup := func(t *testing.T, env string) {
		t.Setenv("AUTH_MODE", "jwt")
		t.Setenv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nM\n-----END PRIVATE KEY-----")
		t.Setenv("ANTHROPIC_API_KEY", "sk-ant-teste")
		t.Setenv("AUTH_SEED_DEMO", "")
		// Seed ligado em produção exige senha própria (Fase 0).
		t.Setenv("AUTH_DEMO_PASSWORD", "senha-propria-do-piloto")
		t.Setenv("ENV", env)
	}
	cases := []struct {
		env, flag string
		want      bool
	}{
		{"development", "", true},
		{"", "", true},
		{"production", "", false},
		{"prod", "", false},
		{"production", "true", true},
		{"development", "false", false},
	}
	for _, tc := range cases {
		t.Run(tc.env+"/"+tc.flag, func(t *testing.T) {
			setup(t, tc.env)
			if tc.flag != "" {
				t.Setenv("AUTH_SEED_DEMO", tc.flag)
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SeedDemo != tc.want {
				t.Errorf("SeedDemo = %v, quer %v", cfg.SeedDemo, tc.want)
			}
		})
	}
}
