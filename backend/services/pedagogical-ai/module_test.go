package pedagogicalai

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// SPEC-004 T-01: o módulo monta no gateway sem rotas e sabe se a IA está ligada.
func TestModuleSkeleton(t *testing.T) {
	off := New(nil, sys.SystemClock{}, config.AI{})
	on := New(nil, sys.SystemClock{}, config.AI{APIKey: "sk-teste"})
	if off.AIEnabled() || !on.AIEnabled() {
		t.Fatal("AIEnabled")
	}
	if err := off.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	gw := gateway.New(gateway.Config{Auth: auth}, off)
	for _, r := range gw.Routes() {
		if r != "GET "+gateway.HealthPath {
			t.Fatalf("rota inesperada: %s", r)
		}
	}
}
