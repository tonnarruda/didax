// Package config lê e valida a configuração da API a partir do ambiente
// (SPEC-001 §6). Toda variável inválida é reportada de uma vez; a API não sobe
// com configuração inválida.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Ambientes.
const (
	EnvLocal      = "local"
	EnvTest       = "test"
	EnvProduction = "production"
)

// Modos de autenticação. Só "dev" existe nesta spec; o modo com token chega na SPEC-002.
const AuthModeDev = "dev"

// Config é a configuração validada.
type Config struct {
	Env               string
	Port              int
	LogLevel          slog.Level
	MongoURI          string
	MongoDB           string
	MongoIndexTimeout time.Duration
	AuthMode          string
	SeedCurriculum    bool
}

// Mongo limita nomes de banco a 63 bytes e proíbe / \ . " $ espaço.
var validDBName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,63}$`)

// Load lê as variáveis por getenv (os.Getenv na API, um mapa nos testes).
//
// ENV é obrigatória, ao contrário do padrão "local" previsto na §6: com padrão,
// um deploy que esquecesse ENV subiria em produção aceitando os cabeçalhos X-Dev-*.
func Load(getenv func(string) string) (Config, error) {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	get := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}

	cfg := Config{}

	cfg.Env = get("ENV", "")
	switch cfg.Env {
	case EnvLocal, EnvTest, EnvProduction:
	case "":
		add("ENV é obrigatória (local, test ou production)")
	default:
		add("ENV=%q inválida (local, test ou production)", cfg.Env)
	}

	port, err := strconv.Atoi(get("PORT", "8090"))
	if err != nil || port < 1 || port > 65535 {
		add("PORT=%q inválida (1 a 65535)", getenv("PORT"))
	}
	cfg.Port = port

	if err := cfg.LogLevel.UnmarshalText([]byte(get("LOG_LEVEL", "info"))); err != nil {
		add("LOG_LEVEL=%q inválido (debug, info, warn ou error)", getenv("LOG_LEVEL"))
	}

	cfg.MongoURI = get("MONGO_URI", "")
	if cfg.MongoURI == "" {
		add("MONGO_URI é obrigatória")
	} else if !strings.HasPrefix(cfg.MongoURI, "mongodb://") && !strings.HasPrefix(cfg.MongoURI, "mongodb+srv://") {
		add("MONGO_URI deve começar com mongodb:// ou mongodb+srv://")
	}

	cfg.MongoDB = get("MONGO_DB", "didax_v3")
	if !validDBName.MatchString(cfg.MongoDB) {
		add("MONGO_DB=%q inválido (letras, números, _ e -, até 63)", cfg.MongoDB)
	}

	timeout, err := time.ParseDuration(get("MONGO_INDEX_TIMEOUT", "60s"))
	if err != nil || timeout <= 0 {
		add("MONGO_INDEX_TIMEOUT=%q inválido (duração positiva, ex. 60s)", getenv("MONGO_INDEX_TIMEOUT"))
	}
	cfg.MongoIndexTimeout = timeout

	cfg.AuthMode = get("AUTH_MODE", AuthModeDev)
	if cfg.AuthMode != AuthModeDev {
		add("AUTH_MODE=%q não suportado nesta versão (só dev)", cfg.AuthMode)
	} else if cfg.Env != "" && !DevAuthAllowed(cfg.Env) {
		add("AUTH_MODE=dev é proibido com ENV=%s: só local ou test (SPEC-001 BR-10)", cfg.Env)
	}

	seed, err := strconv.ParseBool(get("SEED_CURRICULUM", "true"))
	if err != nil {
		add("SEED_CURRICULUM=%q inválido (true ou false)", getenv("SEED_CURRICULUM"))
	}
	cfg.SeedCurriculum = seed

	if len(problems) > 0 {
		return Config{}, errors.New("configuração inválida:\n  - " + strings.Join(problems, "\n  - "))
	}
	return cfg, nil
}

// DevAuthAllowed diz se o ambiente admite autenticação por cabeçalhos X-Dev-* (BR-10).
func DevAuthAllowed(env string) bool {
	return env == EnvLocal || env == EnvTest
}
