// Package config lê e valida a configuração da API a partir do ambiente
// (SPEC-001 §6). Toda variável inválida é reportada de uma vez; a API não sobe
// com configuração inválida.
package config

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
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

// Modos de autenticação (SPEC-002 §4.3).
const (
	AuthModeDev = "dev" // cabeçalhos X-Dev-*, só ENV=local|test (BR-10)
	AuthModeJWT = "jwt" // access token EdDSA + sessão
)

// Config é a configuração validada.
type Config struct {
	Env               string
	Port              int
	LogLevel          slog.Level
	MongoURI          string
	MongoDB           string
	MongoIndexTimeout time.Duration
	MongoLocalPort    int
	AuthMode          string
	SeedCurriculum    bool
	Auth              Auth
	AI                AI
	// Backoffice é o platform admin semeado a cada boot (idempotente).
	Backoffice BackofficeSeed
}

// BackofficeSeed é o usuário do backoffice criado no boot se ainda não existir
// (SEED_BACKOFFICE_EMAIL, SEED_BACKOFFICE_NAME, senha em PASSWORD_BACKOFFICE).
// Sem senha, o boot pula o seed. Usuário que já existe não tem a senha trocada:
// para trocar, -create-platform-admin -reset-password.
type BackofficeSeed struct {
	Email    string
	Name     string
	Password string // nunca em log nem em mensagem de erro
}

// Enabled diz se há senha para semear.
func (b BackofficeSeed) Enabled() bool { return b.Password != "" }

// String mascara a senha.
func (b BackofficeSeed) String() string {
	pw := ""
	if b.Password != "" {
		pw = "***"
	}
	return fmt.Sprintf("{Email:%s Name:%s Password:%s}", b.Email, b.Name, pw)
}

// AI é a configuração da IA pedagógica (SPEC-004 §4.4). Os valores são os padrões
// das ações sem modelo, esforço ou limite próprios (§4.5).
type AI struct {
	// APIKey vazia fora de produção sobe a API com a IA desligada (ações → 503).
	// Nunca aparece em mensagem de erro nem em log.
	APIKey    string
	Model     string
	Effort    string
	MaxTokens int
	Timeout   time.Duration
	// BaseURL é a ANTHROPIC_BASE_URL: vazia = API real; local e testes apontam
	// para o mock (cmd/mock-anthropic, NF-11).
	BaseURL string
	// AllowRealCalls (AI_ALLOW_REAL_CALLS) libera a API real fora de produção:
	// só com autorização do Ton (NF-11).
	AllowRealCalls bool
	// RealCallsBlocked: fora de produção, com chave, apontando para a API real e
	// sem AllowRealCalls. A IA fica desligada (503) em vez de gastar crédito real.
	RealCallsBlocked bool
}

// AnthropicHost é o host da API real.
const AnthropicHost = "api.anthropic.com"

// Enabled diz se a IA pode ser chamada: há chave e a chamada não está bloqueada.
func (a AI) Enabled() bool { return a.APIKey != "" && !a.RealCallsBlocked }

// RealAPI diz se a URL base é a da Anthropic (vazia = padrão do SDK).
func (a AI) RealAPI() bool {
	if a.BaseURL == "" {
		return true
	}
	u, err := url.Parse(a.BaseURL)
	return err == nil && strings.EqualFold(u.Hostname(), AnthropicHost)
}

// String mascara a chave: a configuração impressa (log, %+v, erro de teste) nunca a mostra.
func (a AI) String() string {
	key := ""
	if a.APIKey != "" {
		key = "***"
	}
	return fmt.Sprintf("{APIKey:%s Model:%s Effort:%s MaxTokens:%d Timeout:%s BaseURL:%s AllowRealCalls:%t RealCallsBlocked:%t}",
		key, a.Model, a.Effort, a.MaxTokens, a.Timeout, a.BaseURL, a.AllowRealCalls, a.RealCallsBlocked)
}

// Esforços aceitos por AI_EFFORT.
var aiEfforts = map[string]bool{"low": true, "medium": true, "high": true, "xhigh": true, "max": true}

// Auth é a configuração da autenticação por token (SPEC-002 §4.3).
type Auth struct {
	// PrivateKey só é carregada com AUTH_MODE=jwt.
	PrivateKey      ed25519.PrivateKey
	Issuer          string
	Audience        string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	InviteTTL       time.Duration
	BcryptCost      int
	// AppBaseURL é a base dos links de convite, sem barra no fim.
	AppBaseURL string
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

	cfg.MongoDB = get("MONGO_DB", "didax")
	if !validDBName.MatchString(cfg.MongoDB) {
		add("MONGO_DB=%q inválido (letras, números, _ e -, até 63)", cfg.MongoDB)
	}

	timeout, err := time.ParseDuration(get("MONGO_INDEX_TIMEOUT", "60s"))
	if err != nil || timeout <= 0 {
		add("MONGO_INDEX_TIMEOUT=%q inválido (duração positiva, ex. 60s)", getenv("MONGO_INDEX_TIMEOUT"))
	}
	cfg.MongoIndexTimeout = timeout

	localPort, err := strconv.Atoi(get("MONGO_LOCAL_PORT", "27028"))
	if err != nil || localPort < 1 || localPort > 65535 {
		add("MONGO_LOCAL_PORT=%q inválida (1 a 65535)", getenv("MONGO_LOCAL_PORT"))
	}
	cfg.MongoLocalPort = localPort
	if cfg.Env == EnvLocal && cfg.MongoURI != "" && localPort > 0 {
		if problem := checkLocalMongo(cfg.MongoURI, localPort); problem != "" {
			add("%s", problem)
		}
	}

	cfg.AuthMode = get("AUTH_MODE", AuthModeDev)
	switch cfg.AuthMode {
	case AuthModeDev:
		if cfg.Env != "" && !DevAuthAllowed(cfg.Env) {
			add("AUTH_MODE=dev é proibido com ENV=%s: só local ou test (SPEC-001 BR-10)", cfg.Env)
		}
	case AuthModeJWT:
		key, problem := loadPrivateKey(getenv("JWT_PRIVATE_KEY"), strings.TrimSpace(getenv("JWT_PRIVATE_KEY_FILE")))
		if problem != "" {
			add("%s", problem)
		}
		cfg.Auth.PrivateKey = key
	default:
		add("AUTH_MODE=%q inválido (dev ou jwt)", cfg.AuthMode)
	}

	cfg.Auth.Issuer = get("JWT_ISSUER", "didax")
	cfg.Auth.Audience = get("JWT_AUDIENCE", "didax-api")
	cfg.Auth.AccessTokenTTL = durationIn(add, get, "ACCESS_TOKEN_TTL", "15m", time.Minute, time.Hour)
	cfg.Auth.RefreshTokenTTL = durationIn(add, get, "REFRESH_TOKEN_TTL", "168h", time.Hour, 30*24*time.Hour)
	cfg.Auth.InviteTTL = durationIn(add, get, "INVITE_TTL", "336h", time.Hour, 30*24*time.Hour)

	cost, err := strconv.Atoi(get("BCRYPT_COST", "12"))
	if err != nil || cost < 10 || cost > 14 {
		add("BCRYPT_COST=%q inválido (10 a 14)", getenv("BCRYPT_COST"))
	}
	cfg.Auth.BcryptCost = cost

	cfg.Auth.AppBaseURL = strings.TrimRight(get("APP_BASE_URL", ""), "/")
	if problem := checkAppBaseURL(cfg.Auth.AppBaseURL, cfg.Env); problem != "" {
		add("%s", problem)
	}

	loadAI(&cfg, add, get)

	seed, err := strconv.ParseBool(get("SEED_CURRICULUM", "true"))
	if err != nil {
		add("SEED_CURRICULUM=%q inválido (true ou false)", getenv("SEED_CURRICULUM"))
	}
	cfg.SeedCurriculum = seed

	cfg.Backoffice = BackofficeSeed{
		Email:    strings.ToLower(get("SEED_BACKOFFICE_EMAIL", "ops@didax.com.br")),
		Name:     get("SEED_BACKOFFICE_NAME", "Operação Didax"),
		Password: getenv("PASSWORD_BACKOFFICE"),
	}
	if !strings.Contains(cfg.Backoffice.Email, "@") {
		add("SEED_BACKOFFICE_EMAIL=%q inválido (e-mail)", cfg.Backoffice.Email)
	}

	if len(problems) > 0 {
		return Config{}, errors.New("configuração inválida:\n  - " + strings.Join(problems, "\n  - "))
	}
	return cfg, nil
}

// DevAuthAllowed diz se o ambiente admite autenticação por cabeçalhos X-Dev-* (BR-10).
func DevAuthAllowed(env string) bool {
	return env == EnvLocal || env == EnvTest
}

// checkLocalMongo é a trava de banco local (T-14): com ENV=local, a URI só pode
// apontar para localhost na porta do Mongo do Didax. Evita gravar o seed no Mongo
// da Educbank (porta 27017) ou no Atlas por engano. Devolve o problema ou "".
func checkLocalMongo(uri string, port int) string {
	if strings.HasPrefix(uri, "mongodb+srv://") {
		return "MONGO_URI com mongodb+srv:// é proibida com ENV=local: aponta para um cluster remoto"
	}
	u, err := url.Parse(uri)
	if err != nil || u.Host == "" {
		return "MONGO_URI inválida"
	}
	want := strconv.Itoa(port)
	for _, h := range strings.Split(u.Host, ",") {
		host, p, err := net.SplitHostPort(h)
		if err != nil {
			host, p = h, "27017" // sem porta explícita, o driver usa 27017
		}
		if (host != "localhost" && host != "127.0.0.1" && host != "::1") || p != want {
			return fmt.Sprintf("MONGO_URI com ENV=local precisa ser localhost:%s (Mongo do Didax; ajuste MONGO_LOCAL_PORT se mudou); recebido %s", want, net.JoinHostPort(host, p))
		}
	}
	return ""
}

// durationIn lê uma duração e confere os limites [min, max].
func durationIn(add func(string, ...any), get func(string, string) string, key, def string, min, max time.Duration) time.Duration {
	raw := get(key, def)
	d, err := time.ParseDuration(raw)
	if err != nil || d < min || d > max {
		add("%s=%q inválido (duração entre %s e %s)", key, raw, min, max)
		return 0
	}
	return d
}

// loadAI lê a configuração da IA (SPEC-004 §4.4). A chave vem de ANTHROPIC_API_KEY ou,
// como na main, de CLAUDE_API_KEY; é obrigatória com ENV=production.
func loadAI(cfg *Config, add func(string, ...any), get func(string, string) string) {
	cfg.AI.APIKey = get("ANTHROPIC_API_KEY", get("CLAUDE_API_KEY", ""))
	if cfg.Env == EnvProduction && cfg.AI.APIKey == "" {
		add("ANTHROPIC_API_KEY é obrigatória com ENV=production (IA pedagógica)")
	}
	cfg.AI.Model = get("AI_MODEL", "claude-sonnet-5")
	cfg.AI.Effort = get("AI_EFFORT", "medium")
	if !aiEfforts[cfg.AI.Effort] {
		add("AI_EFFORT=%q inválido (low, medium, high, xhigh ou max)", cfg.AI.Effort)
	}
	raw := get("AI_MAX_TOKENS", "8192")
	tokens, err := strconv.Atoi(raw)
	if err != nil || tokens < 1024 || tokens > 32000 {
		add("AI_MAX_TOKENS=%q inválido (1024 a 32000)", raw)
	}
	cfg.AI.MaxTokens = tokens
	cfg.AI.Timeout = durationIn(add, get, "AI_TIMEOUT", "120s", 10*time.Second, 10*time.Minute)

	cfg.AI.BaseURL = strings.TrimRight(strings.TrimSpace(get("ANTHROPIC_BASE_URL", "")), "/")
	if cfg.AI.BaseURL != "" {
		u, err := url.Parse(cfg.AI.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			add("ANTHROPIC_BASE_URL=%q inválida (URL http ou https)", cfg.AI.BaseURL)
		}
	}
	if cfg.Env == EnvProduction && !cfg.AI.RealAPI() {
		add("ANTHROPIC_BASE_URL fora de %s com ENV=production (o mock não vai para produção)", AnthropicHost)
	}
	allow, err := strconv.ParseBool(get("AI_ALLOW_REAL_CALLS", "false"))
	if err != nil {
		add("AI_ALLOW_REAL_CALLS deve ser true ou false")
	}
	cfg.AI.AllowRealCalls = allow
	// NF-11: fora de produção, a API real só com autorização explícita.
	cfg.AI.RealCallsBlocked = cfg.Env != EnvProduction && cfg.AI.APIKey != "" && cfg.AI.RealAPI() && !allow
}

// loadPrivateKey lê a chave Ed25519 do PEM em JWT_PRIVATE_KEY ou do arquivo em
// JWT_PRIVATE_KEY_FILE (só uma das duas). Mensagens de erro nunca citam o conteúdo.
func loadPrivateKey(inline, file string) (ed25519.PrivateKey, string) {
	inline = strings.TrimSpace(inline)
	switch {
	case inline != "" && file != "":
		return nil, "JWT_PRIVATE_KEY e JWT_PRIVATE_KEY_FILE juntas: use só uma"
	case inline == "" && file == "":
		return nil, "AUTH_MODE=jwt exige JWT_PRIVATE_KEY ou JWT_PRIVATE_KEY_FILE (PEM Ed25519)"
	}
	source, data := "JWT_PRIVATE_KEY", []byte(inline)
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Sprintf("JWT_PRIVATE_KEY_FILE: não foi possível ler o arquivo (%v)", errors.Unwrap(err))
		}
		source, data = "JWT_PRIVATE_KEY_FILE", b
	} else {
		// Painéis de variáveis costumam guardar a quebra de linha como \n literal.
		data = []byte(strings.ReplaceAll(inline, `\n`, "\n"))
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, source + ": PEM inválido (esperado o bloco completo com BEGIN/END PRIVATE KEY)"
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, source + ": chave PKCS#8 inválida"
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, source + ": a chave não é Ed25519 (gere com: openssl genpkey -algorithm Ed25519)"
	}
	return key, ""
}

// checkAppBaseURL: obrigatória em produção, e lá só https; quando presente,
// precisa ser uma URL absoluta sem query nem fragmento.
func checkAppBaseURL(raw, env string) string {
	if raw == "" {
		if env == EnvProduction {
			return "APP_BASE_URL é obrigatória com ENV=production (base dos links de convite)"
		}
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Sprintf("APP_BASE_URL=%q inválida (ex.: https://didax-app.vercel.app)", raw)
	}
	if env == EnvProduction && u.Scheme != "https" {
		return "APP_BASE_URL precisa ser https com ENV=production"
	}
	return ""
}
