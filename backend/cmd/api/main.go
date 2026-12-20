package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/app/catalog"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/app/seed"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	uri := env("MONGO_URI", "mongodb://didax:didax-dev@127.0.0.1:27017/?authSource=admin")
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

	if err := catalog.SyncLegacy(ctx, store, env("MONGO_URI", "mongodb://didax:didax-dev@127.0.0.1:27017/?authSource=admin"), env("LEGACY_MONGO_DB", "didax")); err != nil {
		logger.Error("escolas do backoffice", "err", err)
		os.Exit(1)
	}
	svc := auth.New(store, sys.RealClock{})
	if err := seed.EnsureDemoInvite(ctx, store, svc, logger); err != nil {
		logger.Error("convite demo", "err", err)
		os.Exit(1)
	}
	if err := seed.EnsureDemoCampus(ctx, store); err != nil {
		logger.Error("estrutura demo", "err", err)
		os.Exit(1)
	}
	if err := seed.EnsureDemoLiteracy(ctx, store); err != nil {
		logger.Error("letramento demo", "err", err)
		os.Exit(1)
	}
	if err := seed.EnsureDemoCredits(ctx, store); err != nil {
		logger.Error("créditos demo", "err", err)
		os.Exit(1)
	}
	if err := seed.EnsureDemoGuardian(ctx, store); err != nil {
		logger.Error("responsável demo", "err", err)
		os.Exit(1)
	}

	campusSvc := campus.New(store, svc, sys.RealClock{})
	catalogBNCC, err := bncc.LoadFirst("data/bncc.json", "backend/data/bncc.json")
	if err != nil {
		logger.Error("bncc", "err", err)
		os.Exit(1)
	}
	planSvc := plans.New(store, campusSvc, catalogBNCC, ai.Fake{}, sys.RealClock{})
	questionSvc := questions.New(store, campusSvc, catalogBNCC, ai.Fake{}, sys.RealClock{})
	assessmentSvc := assessments.New(store, campusSvc, planSvc, catalogBNCC, ai.Fake{}, sys.RealClock{})
	correctionSvc := corrections.New(store, campusSvc, assessmentSvc, ai.Fake{}, sys.RealClock{})
	materialSvc := materials.New(store, campusSvc, planSvc, ai.Fake{}, sys.RealClock{})
	historySvc := history.New(store, campusSvc, sys.RealClock{})
	handler := httpapi.New(svc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), planSvc, questionSvc, assessmentSvc, correctionSvc, materialSvc, httpapi.Extra{
		Library: library.New(planSvc, assessmentSvc, materialSvc), Calendar: calendar.New(store, campusSvc, historySvc, sys.RealClock{}), History: historySvc,
		Reports: reports.New(store, campusSvc, assessmentSvc, sys.RealClock{}), Interventions: interventions.New(store, campusSvc, sys.RealClock{}),
		Literacy: literacy.New(store, campusSvc, sys.RealClock{}),
		Quizzes: quizzes.New(store, campusSvc, sys.RealClock{}),
		Credits: credits.New(store, campusSvc, sys.RealClock{}),
		Guardians: guardians.New(store, campusSvc, sys.RealClock{}).WithAuth(svc),
	})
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
