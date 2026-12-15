// Comando api sobe a API do Didax (SPEC-001 T-14): configuração → conexão Mongo →
// módulos → índices → seed → gateway → servidor HTTP com desligamento gracioso.
//
//	go run ./cmd/api              sobe a API
//	go run ./cmd/api -seed-only   roda o seed do catálogo e sai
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
	"syscall"
	"time"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/curriculum"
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
	envFile := fs.String("env-file", ".env", "arquivo KEY=VALUE lido para variáveis ausentes do ambiente")
	if err := fs.Parse(args); err != nil {
		return exitConfig
	}

	getenv, err := config.WithDotEnv(*envFile, getenv)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitConfig
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitConfig
	}

	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	if cfg.AuthMode != config.AuthModeDev {
		// A autenticação por token é montada na SPEC-002 T-11; até lá, recusar é
		// mais seguro que cair no autenticador por cabeçalhos.
		fmt.Fprintf(stderr, "AUTH_MODE=%s ainda não está disponível nesta versão da API (SPEC-002 T-11)\n", cfg.AuthMode)
		return exitConfig
	}
	auth, err := gateway.NewDevHeaderAuthenticator(cfg.Env)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitConfig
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
	catalog := curriculum.New(client.Database(cfg.MongoDB), clock)

	// BR-15: índices de todos os módulos, com prazo próprio.
	indexCtx, cancel := context.WithTimeout(ctx, cfg.MongoIndexTimeout)
	err = catalog.EnsureIndexes(indexCtx)
	cancel()
	if err != nil {
		logger.Error("falha ao criar índices", "err", err)
		return exitRuntime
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

	gw := gateway.New(gateway.Config{
		Auth:          auth,
		Health:        func(ctx context.Context) error { return mongox.Ping(ctx, client, healthTimeout) },
		HealthTimeout: healthTimeout,
	}, catalog)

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
	logger.Info("API no ar", "addr", ln.Addr().String(), "env", cfg.Env, "mongo_db", cfg.MongoDB, "rotas", len(gw.Routes()))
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
