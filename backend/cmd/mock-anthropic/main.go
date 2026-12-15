// Command mock-anthropic sobe o mock da API de Mensagens da Anthropic para o QA
// manual do Didax (SPEC-004 NF-11): nenhuma chamada sai da máquina. Escuta só
// em 127.0.0.1. Uso: make run-mock-ai, e a API com ANTHROPIC_BASE_URL apontando
// para cá (make run-jwt-mock).
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tonnarruda/didax/backend/cmd/mock-anthropic/anthropicmock"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8099", "endereço (só localhost)")
	delay := flag.Duration("chunk-delay", 40*time.Millisecond, "espera entre os pedaços do stream (progresso visível)")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	mock := anthropicmock.New(log)
	mock.ChunkDelay = *delay
	srv := &http.Server{Addr: *addr, Handler: mock, ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	log.Info("mock-anthropic no ar", "addr", *addr, "chunk_delay", delay.String())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("mock-anthropic caiu", "err", err)
		os.Exit(1)
	}
	log.Info("mock-anthropic parado", "calls", len(mock.Calls()))
}
