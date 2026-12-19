package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/seed"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	uri := env("MONGO_URI", "mongodb://didax:didax-dev@localhost:27017/?authSource=admin")
	dbName := env("MONGO_DB", "didax_v2")
	addr := env("HTTP_ADDR", ":8080")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	store, err := mongo.Connect(ctx, uri, dbName)
	if err != nil {
		logger.Error("mongodb", "err", err)
		os.Exit(1)
	}
	n, err := store.CountSchools(ctx)
	if err != nil {
		logger.Error("contar escolas", "err", err)
		os.Exit(1)
	}
	if n == 0 {
		if err := seed.Demo(ctx, store); err != nil {
			logger.Error("seed", "err", err)
			os.Exit(1)
		}
		logger.Info("seed de demonstração gravado")
	}

	handler := httpapi.New(auth.New(store, sys.RealClock{}), store)
	logger.Info("api ouvindo", "addr", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("http", "err", err)
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
