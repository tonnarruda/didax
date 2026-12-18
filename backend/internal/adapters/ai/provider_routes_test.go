package ai

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// fakeProvider é um provedor qualquer (não Anthropic): devolve a ferramenta
// pedida com uma entrada fixa e guarda as requisições.
type fakeProvider struct {
	id    string
	input string
	mu    sync.Mutex
	reqs  []llm.Request
}

func (f *fakeProvider) ID() string { return f.id }

func (f *fakeProvider) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	f.mu.Lock()
	f.reqs = append(f.reqs, req)
	f.mu.Unlock()
	return llm.Response{
		Model: req.Model, StopReason: llm.StopToolUse, Final: true,
		ToolCalls: []llm.ToolCall{{ID: "t1", Name: req.ChoiceTool, Input: json.RawMessage(f.input)}},
		Usage:     llm.Usage{Input: 100, Output: 20},
	}, nil
}

type callLog struct {
	mu    sync.Mutex
	calls []ports.AICall
}

func (l *callLog) RecordAICall(_ context.Context, c ports.AICall) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, c)
	return nil
}

func feedbackSample() ports.FeedbackInput { return ports.FeedbackInput{StudentName: "Ana"} }

type staticRoutes map[string]Route

func (s staticRoutes) RouteFor(_ context.Context, task string) (Route, bool) {
	r, ok := s[task]
	return r, ok
}

// DIDAX-RF-001: o motor não depende da Anthropic. Uma tarefa roteada para
// outro provedor vai para ele, com o modelo da rota; as demais ficam no padrão.
func TestEngineRoutesTaskToConfiguredProvider(t *testing.T) {
	t.Parallel()
	main := &fakeProvider{id: "principal", input: `{"feedback":"do principal"}`}
	other := &fakeProvider{id: "outro", input: `{"feedback":"do outro"}`}
	repo := &callLog{}
	e := NewEngine(EngineOptions{Providers: llm.NewRegistry(main, other), DefaultProvider: "principal", Model: "modelo-padrao"}).
		SetUsageRecorder(repo, slog.New(slog.NewTextHandler(io.Discard, nil))).
		SetRoutes(staticRoutes{"feedback": {Provider: "outro", Model: "modelo-do-outro"}})

	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", Feature: usage.FeatureFeedback})
	got, err := e.SuggestFeedback(ctx, feedbackSample())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "do outro") {
		t.Fatalf("feedback = %q, queria a resposta do provedor roteado", got)
	}
	if len(main.reqs) != 0 || len(other.reqs) != 1 || other.reqs[0].Model != "modelo-do-outro" {
		t.Fatalf("principal=%d outro=%+v", len(main.reqs), other.reqs)
	}
	if other.reqs[0].Choice != llm.ChoiceForce || len(other.reqs[0].Tools) != 1 {
		t.Fatalf("requisição sem saída estruturada obrigatória: %+v", other.reqs[0])
	}

	// O uso registra o provedor que atendeu.
	calls := repo.calls
	if len(calls) != 1 || calls[0].Provider != "outro" || calls[0].Model != "modelo-do-outro" {
		t.Fatalf("uso = %+v", calls)
	}
}

// Rota para provedor não configurado falha claro, sem cair em outro (sem fallback, §3.5).
func TestEngineRejectsUnknownProvider(t *testing.T) {
	t.Parallel()
	main := &fakeProvider{id: "principal", input: `{"feedback":"x"}`}
	e := NewEngine(EngineOptions{Providers: llm.NewRegistry(main), DefaultProvider: "principal"}).
		SetRoutes(staticRoutes{"feedback": {Provider: "inexistente"}})
	if _, err := e.SuggestFeedback(context.Background(), feedbackSample()); err == nil {
		t.Fatal("esperava erro de provedor não configurado")
	}
	if len(main.reqs) != 0 {
		t.Fatal("caiu no provedor padrão: não pode haver fallback")
	}
}
