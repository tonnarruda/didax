package ai

import (
	"context"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// O adaptador da Anthropic avisa o início do stream uma vez só, no primeiro
// evento (message_start): é o sinal para a correção soltar as outras partes,
// que então leem o prefixo do cache.
func TestAnthropicReportsStreamStartOnce(t *testing.T) {
	t.Parallel()
	srv, _ := scriptedServer(t, reviewOK)
	var mu sync.Mutex
	n := 0
	ctx := lessonplan.WithStreamStart(context.Background(), func() { mu.Lock(); n++; mu.Unlock() })
	if _, err := testClaude(t, srv.URL, 0).callTool(ctx, quizAnswersTask, "x", "revisar_respostas", "d", quizAnswersInputSchema()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if n != 1 {
		t.Fatalf("avisos de início = %d, quer 1", n)
	}
}
