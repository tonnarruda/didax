package httpapi_test

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// Proteção contra geração duplicada: a mesma Idempotency-Key não chama a IA
// nem cobra de novo; devolve a mesma resposta.

func anaWithKey(key string) map[string]string {
	return map[string]string{
		httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
		"Idempotency-Key": key,
	}
}

func newIdemAPI(t *testing.T) *creditsAPI {
	t.Helper()
	c := newCreditsAPI(t, 100, school.CreditsActive)
	c.srv.SetIdempotencyStore(c.repo)
	return c
}

// O caso da prova duplicada: a conexão caiu, o professor reenviou o mesmo
// pedido. Uma geração, uma cobrança, a mesma resposta.
func TestIdempotentRetryReturnsSameResultWithoutChargingAgain(t *testing.T) {
	c := newIdemAPI(t)
	first := c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, anaWithKey("k1"))
	if first.Code != http.StatusCreated {
		t.Fatalf("primeira = %d %s", first.Code, first.Body)
	}
	second := c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, anaWithKey("k1"))
	if second.Code != http.StatusCreated || second.Body.String() != first.Body.String() {
		t.Fatalf("repetição = %d, corpo igual = %v", second.Code, second.Body.String() == first.Body.String())
	}
	if second.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("repetição sem a marca de resposta repetida")
	}
	if c.fake.GenerateCalls != 1 {
		t.Fatalf("chamadas à IA = %d", c.fake.GenerateCalls)
	}
	if b := c.balance(t); b.Used != 8 {
		t.Fatalf("usado = %d, a repetição cobrou", b.Used)
	}
}

// No SSE a repetição recebe o stream guardado, com o evento final.
func TestIdempotentRetryReplaysStream(t *testing.T) {
	c := newIdemAPI(t)
	first := c.doAs(http.MethodPost, "/v1/lesson-plans/generate?stream=1", planBody, anaWithKey("s1"))
	second := c.doAs(http.MethodPost, "/v1/lesson-plans/generate?stream=1", planBody, anaWithKey("s1"))
	if !strings.Contains(second.Body.String(), "event: plan") || second.Body.String() != first.Body.String() {
		t.Fatalf("stream repetido = %s", second.Body)
	}
	if !strings.HasPrefix(second.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("content-type = %q", second.Header().Get("Content-Type"))
	}
	if c.fake.GenerateCalls != 1 || c.balance(t).Used != 8 {
		t.Fatalf("chamadas = %d, usado = %d", c.fake.GenerateCalls, c.balance(t).Used)
	}
}

// Erro não fica guardado: a nova tentativa com a mesma chave roda de verdade.
// Vale também para o erro que sai como evento dentro do SSE (status 200).
func TestIdempotentFailureAllowsRetry(t *testing.T) {
	for _, path := range []string{"/v1/lesson-plans/generate", "/v1/lesson-plans/generate?stream=1"} {
		c := newIdemAPI(t)
		c.fake.Err = errors.New("anthropic fora")
		c.doAs(http.MethodPost, path, planBody, anaWithKey("f1"))
		c.fake.Err = nil
		rec := c.doAs(http.MethodPost, path, planBody, anaWithKey("f1"))
		if rec.Header().Get("Idempotent-Replayed") == "true" || c.fake.GenerateCalls != 2 {
			t.Fatalf("%s: repetiu o erro em vez de rodar (chamadas = %d)", path, c.fake.GenerateCalls)
		}
		if b := c.balance(t); b.Used != 8 {
			t.Fatalf("%s: usado = %d", path, b.Used)
		}
	}
}

// Chave nova é geração nova; a mesma chave de outro usuário não recebe a
// resposta guardada da primeira (a coordenação não gera plano: 403).
func TestIdempotencyKeyIsPerAttemptAndPerUser(t *testing.T) {
	c := newIdemAPI(t)
	c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, anaWithKey("a"))
	c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, anaWithKey("b"))
	other := map[string]string{
		httpapi.HeaderUser: "usr_coord", httpapi.HeaderName: "Coord", httpapi.HeaderRole: "coordenador", httpapi.HeaderTenant: "sch_a",
		"Idempotency-Key": "a",
	}
	if rec := c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, other); rec.Code != http.StatusForbidden {
		t.Fatalf("outro usuário com a mesma chave = %d %s", rec.Code, rec.Body)
	}
	// Sem a chave (cliente antigo): sempre gera.
	c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody)
	if c.fake.GenerateCalls != 3 {
		t.Fatalf("chamadas à IA = %d, esperado 3", c.fake.GenerateCalls)
	}
}

// Clique duplo: duas requisições ao mesmo tempo com a mesma chave. A segunda
// espera a primeira e recebe a mesma resposta; a IA roda uma vez.
func TestIdempotentConcurrentDuplicateRunsOnce(t *testing.T) {
	c := newIdemAPI(t)
	c.fake.Delay = 300 * time.Millisecond
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = c.doAs(http.MethodPost, "/v1/lesson-plans/generate", planBody, anaWithKey("dup")).Code
		}(i)
	}
	wg.Wait()
	if codes[0] != http.StatusCreated || codes[1] != http.StatusCreated {
		t.Fatalf("status = %v", codes)
	}
	if c.fake.GenerateCalls != 1 || c.balance(t).Used != 8 {
		t.Fatalf("chamadas = %d, usado = %d", c.fake.GenerateCalls, c.balance(t).Used)
	}
}
