package pedagogicalai

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// SPEC-004 T-13: o módulo monta as 14 rotas, cria os índices e diz no boot como
// a IA ficou (sem nunca mostrar a chave).
func TestIntegrationModule(t *testing.T) {
	db := mongotest.Database(t)
	m := New(db, sys.SystemClock{}, config.AI{}, Deps{})
	if err := m.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	gw := gateway.New(gateway.Config{Auth: auth}, m)
	ai := 0
	for _, r := range gw.Routes() {
		if strings.Contains(r, "/api/v1/ai/") || strings.Contains(r, "/ai-wallet") {
			ai++
		}
	}
	if ai != 14 {
		t.Fatalf("rotas de IA = %d: %v", ai, gw.Routes())
	}
	m.Start(context.Background())
	m.Stop()
}

func TestIntegrationModuleStatus(t *testing.T) {
	db := mongotest.Database(t)
	cases := []struct {
		ai      config.AI
		enabled bool
		log     string
	}{
		{config.AI{}, false, "sem ANTHROPIC_API_KEY"},
		{config.AI{APIKey: "sk-segredo", RealCallsBlocked: true}, false, "bloqueada fora de produção"},
		{config.AI{APIKey: "sk-segredo", BaseURL: "http://127.0.0.1:8099"}, true, "mock local"},
		{config.AI{APIKey: "sk-segredo"}, true, "API da Anthropic"},
	}
	for _, c := range cases {
		m := New(db, sys.SystemClock{}, c.ai, Deps{})
		var buf bytes.Buffer
		m.LogStatus(slog.New(slog.NewTextHandler(&buf, nil)))
		if m.AIEnabled() != c.enabled || !strings.Contains(buf.String(), c.log) || strings.Contains(buf.String(), "segredo") {
			t.Fatalf("%+v: enabled=%t log=%s", c.ai, m.AIEnabled(), buf.String())
		}
	}
}

// NF-11: com a API real bloqueada, o módulo nem cria o gerador (as ações dão
// 503 sem reservar); só a chave não basta.
func TestIntegrationModuleNoGeneratorWhenBlocked(t *testing.T) {
	db := mongotest.Database(t)
	for _, c := range []struct {
		ai   config.AI
		want bool
	}{
		{config.AI{APIKey: "sk", RealCallsBlocked: true}, false},
		{config.AI{}, false},
		{config.AI{APIKey: "sk", BaseURL: "http://127.0.0.1:8099"}, true},
	} {
		m := New(db, sys.SystemClock{}, c.ai, Deps{})
		if (m.svc.Generator != nil) != c.want {
			t.Fatalf("%+v: gerador = %v", c.ai, m.svc.Generator)
		}
	}
}
