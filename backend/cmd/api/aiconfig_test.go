package main

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type echoProvider struct {
	id     string
	mu     sync.Mutex
	models []string
}

func (p *echoProvider) ID() string { return p.id }

func (p *echoProvider) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	p.mu.Lock()
	p.models = append(p.models, req.Model)
	p.mu.Unlock()
	return llm.Response{Model: req.Model, StopReason: llm.StopToolUse, Final: true, Usage: llm.Usage{Input: 1_000_000},
		ToolCalls: []llm.ToolCall{{Name: req.ChoiceTool, Input: json.RawMessage(`{"feedback":"ok"}`)}}}, nil
}

type usageLog struct {
	mu    sync.Mutex
	calls []ports.AICall
}

func (u *usageLog) RecordAICall(_ context.Context, c ports.AICall) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls = append(u.calls, c)
	return nil
}

// DIDAX-RF-001 de ponta a ponta: a rota salva no backoffice troca o provedor e
// o modelo da funcionalidade, sem deploy, e o custo sai do cadastro de preços.
func TestBackofficeRouteSwitchesEngineProvider(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	bo := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Audit: repo,
		AIRoutes: repo, ModelPrices: repo})
	if err := bo.EnsureModelPriceSeed(ctx); err != nil {
		t.Fatal(err)
	}
	anthropic, other := &echoProvider{id: "anthropic"}, &echoProvider{id: "outro"}
	engine := ai.NewEngine(ai.EngineOptions{Providers: llm.NewRegistry(anthropic, other), DefaultProvider: "anthropic"})
	rec := &usageLog{}
	engine.SetUsageRecorder(rec, testLog())
	wireAIConfig(engine, bo, repo, testLog())

	if err := repo.AppendModelPrices(ctx, []modelprice.Price{{ID: "p1", Provider: "outro", Model: "modelo-x",
		Rates: usage.Rates{Input: 2, Output: 8}, ValidFrom: modelprice.SeedValidFrom}}); err != nil {
		t.Fatal(err)
	}
	if _, err := bo.SaveAIRoutes(ctx, 0, map[string]airoute.Assignment{"feedback": {Provider: "outro", Model: "modelo-x"}}, "teste"); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.SuggestFeedback(ctx, ports.FeedbackInput{StudentName: "Ana"}); err != nil {
		t.Fatal(err)
	}
	if len(anthropic.models) != 0 || len(other.models) != 1 || other.models[0] != "modelo-x" {
		t.Fatalf("anthropic=%v outro=%v", anthropic.models, other.models)
	}
	// 1 milhão de tokens de entrada a US$ 2/MTok = US$ 2 = 2.000.000 µUS$.
	if len(rec.calls) != 1 || rec.calls[0].Provider != "outro" || !rec.calls[0].Priced || rec.calls[0].CostMicroUSD != 2_000_000 {
		t.Fatalf("uso = %+v", rec.calls)
	}
}
