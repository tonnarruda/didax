package ai

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// stubSearcher devolve uma habilidade fixa e guarda as consultas recebidas.
type stubSearcher struct {
	mu    sync.Mutex
	calls [][3]string
}

func (s *stubSearcher) SearchSkills(term, stage, subject, grade string, limit int) []ports.BNCCSkill {
	s.mu.Lock()
	s.calls = append(s.calls, [3]string{term, subject, grade})
	s.mu.Unlock()
	if strings.Contains(term, "nada") {
		return nil
	}
	return []ports.BNCCSkill{{Code: "EF05MA04", Description: "Identificar frações equivalentes.", Component: "Matemática", Years: "5º ano"}}
}

// recordedRequest é o pedaço do corpo enviado à API que os testes conferem.
type recordedRequest struct {
	ToolChoice struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"tool_choice"`
	Tools []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"tools"`
	Messages []struct {
		Role    string            `json:"role"`
		Content []json.RawMessage `json:"content"`
	} `json:"messages"`
}

// scriptedServer responde cada requisição com o passo seguinte do roteiro.
func scriptedServer(t *testing.T, steps ...func(w http.ResponseWriter)) (*httptest.Server, *[]recordedRequest) {
	t.Helper()
	var mu sync.Mutex
	var reqs []recordedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var rec recordedRequest
		if err := json.Unmarshal(body, &rec); err != nil {
			t.Errorf("corpo inválido: %v", err)
		}
		mu.Lock()
		reqs = append(reqs, rec)
		i := len(reqs) - 1
		mu.Unlock()
		if i >= len(steps) {
			t.Errorf("requisição %d além do roteiro", i+1)
			http.Error(w, "fora do roteiro", http.StatusInternalServerError)
			return
		}
		steps[i](w)
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs
}

func lookupCall(input string) func(w http.ResponseWriter) {
	return func(w http.ResponseWriter) { streamToolUse(w, lookupToolName, input, "tool_use") }
}

func emitCall(content string) func(w http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		b, _ := json.Marshal(map[string]string{"content": content})
		streamToolUse(w, chatToolName, string(b), "tool_use")
	}
}

func chatIn() ports.ChatInput {
	return ports.ChatInput{Messages: []ports.ChatTurn{{Role: "user", Content: "habilidades de frações do 5º ano?"}}}
}

func TestChatLookupConsultsCatalogThenAnswers(t *testing.T) {
	srv, reqs := scriptedServer(t,
		lookupCall(`{"termo":"frações","disciplina":"Matemática","ano":"5º ano"}`),
		emitCall("- EF05MA04: Identificar frações equivalentes."),
	)
	searcher := &stubSearcher{}
	c := testClaude(t, srv.URL, 0).SetBNCC(searcher)

	got, err := c.Chat(context.Background(), chatIn())
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if got != "- EF05MA04: Identificar frações equivalentes." {
		t.Fatalf("resposta = %q", got)
	}
	if len(searcher.calls) != 1 || searcher.calls[0] != [3]string{"frações", "Matemática", "5º ano"} {
		t.Fatalf("consultas ao catálogo = %v", searcher.calls)
	}
	if len(*reqs) != 2 {
		t.Fatalf("requisições = %d, quer 2", len(*reqs))
	}
	first := (*reqs)[0]
	if first.ToolChoice.Type != "auto" || len(first.Tools) != 2 {
		t.Fatalf("1ª requisição: tool_choice %q, %d ferramentas; quer auto e 2", first.ToolChoice.Type, len(first.Tools))
	}
	// A 2ª requisição leva a mensagem do assistente com o tool_use e o
	// tool_result com o texto oficial do catálogo.
	second := (*reqs)[1]
	if len(second.Messages) != 3 || second.Messages[1].Role != "assistant" || second.Messages[2].Role != "user" {
		t.Fatalf("2ª requisição: mensagens = %+v", second.Messages)
	}
	result := string(second.Messages[2].Content[0])
	for _, want := range []string{`"type":"tool_result"`, `"tool_use_id":"toolu_test"`, "EF05MA04 [Matemática · 5º ano]: Identificar frações equivalentes."} {
		if !strings.Contains(result, want) {
			t.Errorf("tool_result sem %q: %s", want, result)
		}
	}
}

func TestChatLookupEmptyResultTellsModelNotToCite(t *testing.T) {
	srv, reqs := scriptedServer(t,
		lookupCall(`{"termo":"nada disso","disciplina":"","ano":""}`),
		emitCall("Não encontrei habilidade da BNCC para isso."),
	)
	c := testClaude(t, srv.URL, 0).SetBNCC(&stubSearcher{})
	if _, err := c.Chat(context.Background(), chatIn()); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	result := string((*reqs)[1].Messages[2].Content[0])
	if !strings.Contains(result, "Nenhuma habilidade encontrada") || !strings.Contains(result, "Não cite habilidade que a consulta não devolveu") {
		t.Fatalf("tool_result de busca vazia = %s", result)
	}
}

func TestChatLookupForcesAnswerAfterMaxRounds(t *testing.T) {
	steps := make([]func(http.ResponseWriter), 0, maxLookupRounds+1)
	for i := 0; i < maxLookupRounds; i++ {
		steps = append(steps, lookupCall(`{"termo":"frações","disciplina":"","ano":""}`))
	}
	steps = append(steps, emitCall("resposta final"))
	srv, reqs := scriptedServer(t, steps...)
	c := testClaude(t, srv.URL, 0).SetBNCC(&stubSearcher{})

	got, err := c.Chat(context.Background(), chatIn())
	if err != nil || got != "resposta final" {
		t.Fatalf("Chat = %q, %v", got, err)
	}
	if len(*reqs) != maxLookupRounds+1 {
		t.Fatalf("requisições = %d, quer %d", len(*reqs), maxLookupRounds+1)
	}
	last := (*reqs)[maxLookupRounds]
	// O modelo padrão do teste (claude-sonnet-5) aceita tool_choice forçado.
	if last.ToolChoice.Type != "tool" || last.ToolChoice.Name != chatToolName {
		t.Fatalf("última rodada: tool_choice = %+v, quer tool %s", last.ToolChoice, chatToolName)
	}
}

func TestChatLookupStopsIfModelKeepsSearching(t *testing.T) {
	steps := make([]func(http.ResponseWriter), 0, maxLookupRounds+1)
	for i := 0; i <= maxLookupRounds; i++ {
		steps = append(steps, lookupCall(`{"termo":"frações","disciplina":"","ano":""}`))
	}
	srv, _ := scriptedServer(t, steps...)
	c := testClaude(t, srv.URL, 0).SetBNCC(&stubSearcher{})
	if _, err := c.Chat(context.Background(), chatIn()); err == nil {
		t.Fatal("quer erro quando o modelo não responde nem na rodada final")
	}
}

func TestChatLookupAcceptsPlainTextAnswer(t *testing.T) {
	srv, _ := scriptedServer(t, func(w http.ResponseWriter) { streamTextOnly(w, "end_turn") })
	c := testClaude(t, srv.URL, 0).SetBNCC(&stubSearcher{})
	got, err := c.Chat(context.Background(), chatIn())
	if err != nil || got != "sem ferramenta" {
		t.Fatalf("Chat = %q, %v", got, err)
	}
}

func TestChatWithoutSearcherMakesSingleForcedCall(t *testing.T) {
	srv, reqs := scriptedServer(t, emitCall("oi"))
	c := testClaude(t, srv.URL, 0) // sem SetBNCC: comportamento anterior
	if got, err := c.Chat(context.Background(), chatIn()); err != nil || got != "oi" {
		t.Fatalf("Chat = %q, %v", got, err)
	}
	r := (*reqs)[0]
	if len(*reqs) != 1 || len(r.Tools) != 1 || r.ToolChoice.Type != "tool" {
		t.Fatalf("sem catálogo: %d requisições, %d ferramentas, tool_choice %q", len(*reqs), len(r.Tools), r.ToolChoice.Type)
	}
}

// Cada ida ao modelo no ciclo de consulta é cobrada e precisa aparecer no
// painel de uso: consulta + resposta = 2 chamadas de chat.
func TestChatLookupRecordsEveryRound(t *testing.T) {
	srv, _ := scriptedServer(t,
		lookupCall(`{"termo":"frações","disciplina":"Matemática","ano":"5º ano"}`),
		emitCall("ok"),
	)
	repo := memrepo.New()
	c := testClaude(t, srv.URL, 0).SetBNCC(&stubSearcher{}).SetUsageRecorder(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", UserID: "usr_prof", Feature: usage.FeatureChat})
	if _, err := c.Chat(ctx, chatIn()); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	got, _ := repo.AIUsageSince(context.Background(), "2000-01-01")
	if len(got) != 1 || got[0].Feature != usage.FeatureChat || got[0].Count != 2 || got[0].Errors != 0 {
		t.Fatalf("uso registrado = %+v", got)
	}
}
