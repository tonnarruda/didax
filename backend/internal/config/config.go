// Package config carrega a configuração do ambiente.
//
// Falha no boot quando algo obrigatório está ausente: é melhor não subir do que
// subir e quebrar na primeira requisição do professor (plan.md § Configuração).
package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Modos de autenticação.
const (
	AuthJWT = "jwt"
	AuthDev = "dev"
)

// DefaultDemoPassword é a senha das contas demo quando AUTH_DEMO_PASSWORD não
// está definida. É pública (README); produção recusa usá-la.
const DefaultDemoPassword = "Didax!demo"

// Provedores de IA.
const (
	AIClaude = "claude"
	AIFake   = "fake"
)

// Config é a configuração da API.
type Config struct {
	Port int

	MongoURI string
	MongoDB  string

	AuthMode          string
	JWTSecret         string // legado HS256; ignorado quando há chave Ed25519
	JWTIssuer         string
	JWTAudience       string
	JWTPrivateKeyPEM  string
	JWTPrivateKeyFile string
	DemoPassword      string
	// SeedDemo grava usuários e escola de demonstração com diretório vazio.
	// Desligado em produção, salvo AUTH_SEED_DEMO=true (SPEC-015 LG-05).
	SeedDemo bool
	// TrustedProxies são CIDRs cujo X-Forwarded-For identifica o cliente
	// (limite por IP das rotas de convite, SPEC-015 IV-10).
	TrustedProxies string
	// AppBaseURL é a URL pública do app, usada nos links de convite.
	AppBaseURL string
	// SchoolURLTemplate é o endereço de cada escola, com {slug} no lugar do
	// nome. Vazio: todas usam a AppBaseURL.
	SchoolURLTemplate string
	// DidaxWhatsApp é o WhatsApp do Didax (só dígitos, com DDI) que o aviso
	// de mensalidade em atraso mostra à direção (SPEC-026 AV-06). Vazio: o
	// aviso sai sem link.
	DidaxWhatsApp string

	AIProvider      string
	AnthropicAPIKey string
	AIModel         string
	AIEffort        string
	AIMaxTokens     int
	AITimeout       time.Duration
	// AIDebugDir grava em disco as chamadas do Letramento, com texto de
	// aluno, para calibrar os prompts. Só local: recusado em produção.
	AIDebugDir string

	AISchoolQuota       int
	AISchoolQuotaWindow time.Duration
	// SheetGradesFinal fecha a correção quando a folha de respostas traz a
	// nota de todas as discursivas (PRD correcao-impressa-sem-ia RN-P2-06).
	// Desligado até a medição com folhas reais (SPEC-021 F4).
	SheetGradesFinal bool
	// OpenBatchModel troca o modelo da correção de discursiva por questão (P3,
	// teste do Haiku 5.5). Vazio usa o do prompt correcao-aberta-lote.md.
	OpenBatchModel string
	// OpenBatchPoll é de quanto em quanto tempo o worker confere a fila de
	// lote da correção em segundo plano (P3, RN-P3-29).
	OpenBatchPoll time.Duration
	// Limites de entrada do quiz ao vivo por minuto (SPEC-020 QZ-22): por IP
	// e código, e de código errado por IP.
	LiveJoinPerMinute       int
	LiveJoinMissesPerMinute int

	TrashTTL      time.Duration
	PurgeInterval time.Duration

	// Armazenamento de objetos (Cloudflare R2, SPEC-021 F0). Vazio: disco
	// local, que é efêmero no Render.
	R2AccountID       string
	R2Endpoint        string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2Bucket          string
	// BlobEncryptionKey cifra scans e áudios (32 bytes em hex).
	BlobEncryptionKey string
	// SheetTokenKey assina o token do QR das folhas de resposta (SPEC-021
	// SC-03). Opcional: vazia, a API usa a chave guardada no banco
	// (app_secrets), gerada na primeira subida. Trocar a chave invalida as
	// folhas já impressas.
	SheetTokenKey string

	LogLevel slog.Level

	ReadingEngineURL           string
	ReadingEngineKey           string
	FluencyAIEnabled           bool
	FluencyCreditBudget        int
	FluencyClassCreditBudget   int
	FluencyAutoConsolidateDays int
	FluencyUploadSecret        string
	FluencyBlockCoordAudio     bool
	FluencyAudioTTLDays        int
	FluencyPipelineInterval    time.Duration
}

// UseMongo informa se há MongoDB configurado. A API exige URI válida no boot.
func (c Config) UseMongo() bool { return c.MongoURI != "" }

// Load lê a configuração do ambiente.
func Load() (Config, error) {
	c := Config{
		Port: envInt("PORT", 8080),
		// MONGO_URI usa envAllowEmpty: definir a variável vazia é uma escolha
		// ("suba sem banco"), diferente de não definir ("use o padrão").
		MongoURI:                   envAllowEmpty("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:                    env("MONGO_DB", "didax"),
		AuthMode:                   env("AUTH_MODE", AuthJWT),
		JWTSecret:                  env("JWT_SECRET", ""),
		JWTIssuer:                  env("JWT_ISSUER", "didax"),
		JWTAudience:                env("JWT_AUDIENCE", "didax-api"),
		JWTPrivateKeyPEM:           env("JWT_PRIVATE_KEY", ""),
		JWTPrivateKeyFile:          env("JWT_PRIVATE_KEY_FILE", ""),
		DemoPassword:               env("AUTH_DEMO_PASSWORD", DefaultDemoPassword),
		SeedDemo:                   envBool("AUTH_SEED_DEMO", !IsProduction()),
		TrustedProxies:             env("TRUSTED_PROXIES", ""),
		AppBaseURL:                 env("APP_BASE_URL", ""),
		SchoolURLTemplate:          env("SCHOOL_URL_TEMPLATE", ""),
		DidaxWhatsApp:              digitsOnly(env("DIDAX_WHATSAPP", "")),
		AIProvider:                 env("AI_PROVIDER", AIClaude),
		AnthropicAPIKey:            firstNonEmpty(env("ANTHROPIC_API_KEY", ""), env("CLAUDE_API_KEY", "")),
		AIModel:                    env("AI_MODEL", "claude-sonnet-5"),
		AIEffort:                   strings.ToLower(env("AI_EFFORT", "medium")),
		AIMaxTokens:                envInt("AI_MAX_TOKENS", 8192),
		AITimeout:                  envDuration("AI_TIMEOUT", 120*time.Second),
		AIDebugDir:                 env("AI_DEBUG_DIR", ""),
		AISchoolQuota:              envInt("AI_SCHOOL_QUOTA", 1000),
		AISchoolQuotaWindow:        envDuration("AI_SCHOOL_QUOTA_WINDOW", time.Hour),
		SheetGradesFinal:           envBool("SHEET_GRADES_FINAL", false),
		OpenBatchModel:             strings.TrimSpace(os.Getenv("AI_OPEN_BATCH_MODEL")),
		OpenBatchPoll:              envDuration("OPEN_BATCH_POLL", time.Minute),
		LiveJoinPerMinute:          envInt("LIVE_JOIN_PER_MINUTE", 300),
		LiveJoinMissesPerMinute:    envInt("LIVE_JOIN_MISSES_PER_MINUTE", 20),
		TrashTTL:                   envDuration("TRASH_TTL", 30*24*time.Hour),
		PurgeInterval:              envDuration("PURGE_INTERVAL", time.Hour),
		LogLevel:                   envLogLevel("LOG_LEVEL", slog.LevelInfo),
		R2AccountID:                env("R2_ACCOUNT_ID", ""),
		R2Endpoint:                 env("R2_ENDPOINT", ""),
		R2AccessKeyID:              env("R2_ACCESS_KEY_ID", ""),
		R2SecretAccessKey:          env("R2_SECRET_ACCESS_KEY", ""),
		R2Bucket:                   env("R2_BUCKET", ""),
		BlobEncryptionKey:          env("BLOB_ENCRYPTION_KEY", ""),
		SheetTokenKey:              env("SHEET_TOKEN_KEY", ""),
		ReadingEngineURL:           env("READING_ENGINE_URL", ""),
		ReadingEngineKey:           env("READING_ENGINE_KEY", ""),
		FluencyAIEnabled:           envBool("FLUENCY_AI_ENABLED", true),
		FluencyCreditBudget:        envInt("FLUENCY_CREDIT_BUDGET", 0),
		FluencyClassCreditBudget:   envInt("FLUENCY_CLASS_CREDIT_BUDGET", 0),
		FluencyAutoConsolidateDays: envInt("FLUENCY_AUTO_CONSOLIDATE_DAYS", 0),
		FluencyUploadSecret:        env("FLUENCY_UPLOAD_SECRET", ""),
		FluencyBlockCoordAudio:     envBool("FLUENCY_BLOCK_COORD_AUDIO", false),
		FluencyAudioTTLDays:        envInt("FLUENCY_AUDIO_TTL_DAYS", 90),
		FluencyPipelineInterval:    envDuration("FLUENCY_PIPELINE_INTERVAL", 2*time.Second),
	}

	var problems []string

	if c.Port < 1 || c.Port > 65535 {
		problems = append(problems, "PORT fora do intervalo 1..65535")
	}
	if !c.UseMongo() {
		problems = append(problems, "MONGO_URI é obrigatório — a API não sobe sem banco de dados")
	}

	if t := c.SchoolURLTemplate; t != "" && (strings.Count(t, "{slug}") != 1 || !(strings.HasPrefix(t, "https://") || (!IsProduction() && strings.HasPrefix(t, "http://")))) {
		problems = append(problems, "SCHOOL_URL_TEMPLATE precisa começar com https:// e ter {slug} uma vez")
	}

	switch c.AuthMode {
	case AuthJWT:
		if c.JWTPrivateKeyPEM == "" && c.JWTPrivateKeyFile == "" {
			problems = append(problems, "JWT_PRIVATE_KEY ou JWT_PRIVATE_KEY_FILE é obrigatório quando AUTH_MODE=jwt")
		}
		if c.JWTIssuer == "" {
			problems = append(problems, "JWT_ISSUER não pode ser vazio")
		}
		if c.JWTAudience == "" {
			problems = append(problems, "JWT_AUDIENCE não pode ser vazio")
		}
		// As contas demo são semeadas com AUTH_DEMO_PASSWORD, e a senha padrão
		// é pública (README, tela de login). Em produção o seed fica desligado
		// (LG-05); quem o religar com AUTH_SEED_DEMO=true precisa de senha própria.
		if IsProduction() && c.SeedDemo && c.DemoPassword == DefaultDemoPassword {
			problems = append(problems, "AUTH_DEMO_PASSWORD com a senha padrão é recusado em produção: defina uma senha própria")
		}
	case AuthDev:
		if reason := denyDevAuthReason(); reason != "" {
			problems = append(problems, "AUTH_MODE=dev é recusado com "+reason+" (fail-closed)")
		}
	default:
		problems = append(problems, fmt.Sprintf("AUTH_MODE inválido: %q (use jwt ou dev)", c.AuthMode))
	}

	switch c.AIProvider {
	case AIClaude:
		if c.AnthropicAPIKey == "" {
			problems = append(problems, "ANTHROPIC_API_KEY (ou CLAUDE_API_KEY) é obrigatório quando AI_PROVIDER=claude")
		}
		if c.AIModel == "" {
			problems = append(problems, "AI_MODEL não pode ser vazio")
		}
		switch c.AIEffort {
		case "low", "medium", "high", "xhigh", "max":
		default:
			problems = append(problems, fmt.Sprintf("AI_EFFORT inválido: %q (use low, medium, high, xhigh ou max)", c.AIEffort))
		}
		if c.AIMaxTokens < 1024 || c.AIMaxTokens > 32000 {
			problems = append(problems, "AI_MAX_TOKENS precisa estar entre 1024 e 32000")
		}
	case AIFake:
		problems = append(problems, "AI_PROVIDER=fake não é suportado — use claude")
	default:
		problems = append(problems, fmt.Sprintf("AI_PROVIDER inválido: %q (use claude)", c.AIProvider))
	}

	if c.TrashTTL <= 0 {
		problems = append(problems, "TRASH_TTL precisa ser positivo")
	}
	if c.PurgeInterval <= 0 {
		problems = append(problems, "PURGE_INTERVAL precisa ser positivo")
	}
	if c.FluencyPipelineInterval <= 0 {
		problems = append(problems, "FLUENCY_PIPELINE_INTERVAL precisa ser positivo")
	}
	if c.AITimeout <= 0 {
		problems = append(problems, "AI_TIMEOUT precisa ser positivo")
	}
	if c.AIDebugDir != "" && IsProduction() {
		problems = append(problems, "AI_DEBUG_DIR grava texto de aluno em disco e não é aceito em produção")
	}
	if c.AISchoolQuota < 1 {
		problems = append(problems, "AI_SCHOOL_QUOTA precisa ser pelo menos 1")
	}
	if c.LiveJoinPerMinute < 1 || c.LiveJoinMissesPerMinute < 1 {
		problems = append(problems, "LIVE_JOIN_PER_MINUTE e LIVE_JOIN_MISSES_PER_MINUTE precisam ser pelo menos 1")
	}
	if c.AISchoolQuotaWindow <= 0 {
		problems = append(problems, "AI_SCHOOL_QUOTA_WINDOW precisa ser positivo")
	}

	if c.UseObjectStorage() {
		if c.R2Bucket == "" || c.R2AccessKeyID == "" || c.R2SecretAccessKey == "" || (c.R2AccountID == "" && c.R2Endpoint == "") {
			problems = append(problems, "R2 incompleto: defina R2_BUCKET, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY e R2_ACCOUNT_ID (ou R2_ENDPOINT)")
		}
		if !validHexKey(c.BlobEncryptionKey) {
			problems = append(problems, "BLOB_ENCRYPTION_KEY (32 bytes em hex) é obrigatória com R2")
		}
	}
	if c.SheetTokenKey != "" && !validHexKey(c.SheetTokenKey) {
		problems = append(problems, "SHEET_TOKEN_KEY deve ser 32 bytes em hex")
	}

	if len(problems) > 0 {
		return Config{}, errors.New("configuração inválida:\n  - " + strings.Join(problems, "\n  - "))
	}
	return c, nil
}

// UseObjectStorage diz se algum R2_* foi definido: aí todos são exigidos.
func (c Config) UseObjectStorage() bool {
	return c.R2AccountID != "" || c.R2Endpoint != "" || c.R2AccessKeyID != "" || c.R2SecretAccessKey != "" || c.R2Bucket != ""
}

func validHexKey(v string) bool {
	b, err := hex.DecodeString(strings.TrimSpace(v))
	return err == nil && len(b) == 32
}

// IsProduction indica ENV=production ou prod (fail-closed para docs e DevAuth).
func IsProduction() bool {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	return env == "production" || env == "prod"
}

// IsDevelopment indica ambiente de desenvolvimento declarado em ENV. ENV
// ausente ou desconhecido não conta: simulador nunca roda por engano.
func IsDevelopment() bool {
	return devEnvs[strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))]
}

// devEnvs são os valores de ENV em que AUTH_MODE=dev é aceito (F0-03). O modo
// dev entrega a identidade a quem mandar os cabeçalhos X-Didax-*, então
// precisa ser pedido explicitamente: ENV ausente ou qualquer outro valor
// (staging, homolog…) recusa o boot, em vez de só ENV=production recusar.
var devEnvs = map[string]bool{"development": true, "dev": true, "local": true, "test": true}

// denyDevAuthReason recusa DevAuth fora de um ambiente de desenvolvimento
// declarado em ENV, ou com túnel público.
func denyDevAuthReason() string {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	if env == "" {
		return "ENV ausente (defina ENV=development para usar o modo dev localmente)"
	}
	if !devEnvs[env] {
		return "ENV=" + env + " (o modo dev só vale com ENV=development, dev, local ou test)"
	}
	for _, key := range []string{"NGROK", "NGROK_URL", "NGROK_TUNNEL"} {
		if strings.TrimSpace(os.Getenv(key)) != "" {
			return key + " definido"
		}
	}
	return ""
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// digitsOnly tira de um telefone tudo que não é dígito ("+55 (11) 9…" → "5511…").
func digitsOnly(v string) string {
	var b strings.Builder
	for _, r := range v {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// envAllowEmpty distingue "variável não definida" de "definida como vazia".
//
// Para a maioria das variáveis os dois casos são equivalentes e env() basta. Para
// MONGO_URI não são: `MONGO_URI=` é como se pede a API sem banco, e cair no
// padrão nesse caso faria o processo tentar conectar e morrer no boot.
func envAllowEmpty(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(v)
	}
	return def
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return -1 // detectado na validação
	}
	return n
}

func envDuration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return -1 // detectado na validação
	}
	return d
}

func envLogLevel(key string, def slog.Level) slog.Level {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	return def
}
