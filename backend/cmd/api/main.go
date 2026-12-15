// Comando api sobe a API do Didax (SPEC-001 T-14, SPEC-002 T-11): configuração →
// conexão Mongo → módulos → índices → seed → gateway → servidor HTTP com
// desligamento gracioso.
//
//	go run ./cmd/api              sobe a API
//	go run ./cmd/api -seed-only   roda o seed do catálogo e sai
//	go run ./cmd/api -create-platform-admin -email E -name N
//	                              cria o platform admin (senha em PASSWORD_BACKOFFICE) e sai
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tonnarruda/didax/backend/cmd/api/compose"
	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/identity"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Prazos do processo.
const (
	connectTimeout  = 15 * time.Second
	shutdownTimeout = 10 * time.Second
	healthTimeout   = 2 * time.Second
)

// Códigos de saída.
const (
	exitOK      = 0
	exitRuntime = 1 // falha depois de configurado: banco, índices, seed, servidor
	exitConfig  = 2 // configuração inválida ou proibida (inclui BR-10)
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stderr, nil))
}

// run executa o comando e devolve o código de saída. ready, se não for nil,
// recebe o endereço em que o servidor está escutando (testes).
func run(ctx context.Context, args []string, getenv func(string) string, stderr io.Writer, ready func(addr string)) int {
	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seedOnly := fs.Bool("seed-only", false, "roda o seed do catálogo curricular e sai")
	envFile := fs.String("env-file", ".env,../.env", "arquivos KEY=VALUE (separados por vírgula) lidos para variáveis ausentes do ambiente; o primeiro vence")
	createAdmin := fs.Bool("create-platform-admin", false, "cria o platform admin (ou liga a flag) e sai")
	adminEmail := fs.String("email", "", "e-mail do platform admin (com -create-platform-admin)")
	adminName := fs.String("name", "", "nome do platform admin (com -create-platform-admin)")
	passwordEnv := fs.String("password-env", "PASSWORD_BACKOFFICE", "variável de ambiente com a senha do platform admin")
	resetPassword := fs.Bool("reset-password", false, "troca a senha de um platform admin que já existe")
	if err := fs.Parse(args); err != nil {
		return exitConfig
	}

	// Ambiente do processo > backend/.env > .env da raiz (onde fica o PASSWORD_BACKOFFICE).
	// Arquivo ausente é ignorado (produção não tem nenhum).
	for _, f := range strings.Split(*envFile, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		var err error
		if getenv, err = config.WithDotEnv(f, getenv); err != nil {
			fmt.Fprintln(stderr, err)
			return exitConfig
		}
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitConfig
	}

	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	// FR-28: a senha vem só do ambiente, nunca de argumento (histórico do shell, ps).
	var adminPassword string
	if *createAdmin {
		adminPassword = getenv(*passwordEnv)
		if adminPassword == "" || *adminEmail == "" || *adminName == "" {
			fmt.Fprintf(stderr, "-create-platform-admin exige -email, -name e a senha na variável %s\n", *passwordEnv)
			return exitConfig
		}
	}

	connectCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	client, err := mongox.Connect(connectCtx, cfg.MongoURI)
	cancel()
	if err != nil {
		// A mensagem do driver pode trazer o host, nunca a senha.
		logger.Error("falha ao conectar no MongoDB", "err", err)
		return exitRuntime
	}
	defer func() { _ = client.Disconnect(context.Background()) }()

	clock := sys.SystemClock{}
	db := client.Database(cfg.MongoDB)
	app := compose.New(db, clock, identity.Config{
		PrivateKey: cfg.Auth.PrivateKey, Issuer: cfg.Auth.Issuer, Audience: cfg.Auth.Audience,
		AccessTTL: cfg.Auth.AccessTokenTTL, RefreshTTL: cfg.Auth.RefreshTokenTTL, InviteTTL: cfg.Auth.InviteTTL,
		BcryptCost: cfg.Auth.BcryptCost, AppBaseURL: cfg.Auth.AppBaseURL, CookieSecure: cfg.Env == config.EnvProduction,
	}, cfg.AI, 0)
	catalog, people := app.Catalog, app.People

	// BR-15: índices de todos os módulos, com prazo próprio.
	indexCtx, cancel := context.WithTimeout(ctx, cfg.MongoIndexTimeout)
	err = app.EnsureIndexes(indexCtx)
	cancel()
	if err != nil {
		logger.Error("falha ao criar índices", "err", err)
		return exitRuntime
	}

	if *createAdmin {
		created, username, err := people.EnsurePlatformAdmin(ctx, *adminEmail, *adminName, adminPassword, *resetPassword)
		if err != nil {
			fmt.Fprintf(stderr, "platform admin: %v\n", err)
			if errs.Is(err, errs.Invalid) {
				return exitConfig
			}
			return exitRuntime
		}
		verb := "atualizado"
		if created {
			verb = "criado"
		}
		fmt.Fprintf(stderr, "platform admin %s: usuário %s\n", verb, username)
		return exitOK
	}

	// BR-10, BR-24, BR-26: no modo jwt, token do identity e escola conferida no vínculo;
	// no modo dev, cabeçalhos X-Dev-* (só local/test).
	gwCfg := gateway.Config{
		Health:        func(ctx context.Context) error { return mongox.Ping(ctx, client, healthTimeout) },
		HealthTimeout: healthTimeout,
	}
	if cfg.AuthMode == config.AuthModeJWT {
		gwCfg.Auth, gwCfg.Memberships = people.Authenticator(), people.MembershipVerifier()
	} else {
		dev, err := gateway.NewDevHeaderAuthenticator(cfg.Env)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitConfig
		}
		gwCfg.Auth = dev
	}

	// Usuário do backoffice (idempotente): sobe junto com o catálogo, inclusive no -seed-only.
	if code, ok := seedBackoffice(ctx, people, cfg.Backoffice, logger, stderr); !ok {
		return code
	}

	if *seedOnly || cfg.SeedCurriculum {
		res, err := catalog.Seed(ctx)
		if err != nil {
			logger.Error("falha no seed do catálogo curricular", "err", err)
			return exitRuntime
		}
		if *seedOnly {
			fmt.Fprintf(stderr, "seed concluído: %d séries, %d disciplinas, %d entradas de matriz, %d habilidades inseridas\n",
				res.GradeLevels, res.Subjects, res.GradeSubjects, res.BnccSkills)
			return exitOK
		}
	}

	gw := gateway.New(gwCfg, app.Modules()...)

	ln, err := net.Listen("tcp", ":"+strconv.Itoa(cfg.Port))
	if err != nil {
		logger.Error("falha ao abrir a porta", "port", cfg.Port, "err", err)
		return exitRuntime
	}
	srv := &http.Server{
		Handler:           gw,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	// BR-36: o despachante publica o outbox já no boot e a cada 30 s; para depois
	// do servidor, esperando a rodada em andamento.
	app.Dispatcher.Start(ctx)
	defer app.Dispatcher.Stop()
	// SPEC-004 BR-44: o varredor de reservas também roda no boot e a cada 5 min.
	app.AI.Start(ctx)
	defer app.AI.Stop()
	app.AI.LogStatus(logger)
	logger.Info("API no ar", "addr", ln.Addr().String(), "env", cfg.Env, "auth_mode", cfg.AuthMode,
		"mongo_db", cfg.MongoDB, "rotas", len(gw.Routes()), "rotas_publicas", len(gw.PublicRoutes()))
	if ready != nil {
		ready(ln.Addr().String())
	}

	select {
	case err := <-served:
		logger.Error("servidor HTTP parou", "err", err)
		return exitRuntime
	case <-ctx.Done():
	}

	logger.Info("desligando")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("desligamento com erro", "err", err)
		return exitRuntime
	}
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("servidor HTTP parou", "err", err)
		return exitRuntime
	}
	return exitOK
}

// seedBackoffice garante o usuário do backoffice (config.BackofficeSeed): cria se
// não existir, ou só liga a flag de platform admin; nunca troca a senha de quem
// já existe. Sem PASSWORD_BACKOFFICE, avisa e segue. Senha fraca (SPEC-002
// FR-09) impede o boot: o erro aparece na hora, não no primeiro login.
func seedBackoffice(ctx context.Context, people *identity.Module, seed config.BackofficeSeed, logger *slog.Logger, stderr io.Writer) (int, bool) {
	if !seed.Enabled() {
		logger.Warn("seed do backoffice pulado: PASSWORD_BACKOFFICE vazia")
		return 0, true
	}
	created, username, err := people.EnsurePlatformAdmin(ctx, seed.Email, seed.Name, seed.Password, false)
	if err != nil {
		fmt.Fprintf(stderr, "seed do backoffice: %v\n", err)
		if errs.Is(err, errs.Invalid) {
			return exitConfig, false
		}
		return exitRuntime, false
	}
	logger.Info("seed do backoffice", "created", created, "username", username)
	return 0, true
}
