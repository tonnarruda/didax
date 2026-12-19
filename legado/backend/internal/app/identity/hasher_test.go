package identity_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/identity"
)

func TestHasherRoundtrip(t *testing.T) {
	h := identity.NewHasher(identity.MinCost)
	hash, err := h.Hash("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if !h.Match(hash, "Didax!demo") {
		t.Fatal("senha correta deveria bater")
	}
	if h.Match(hash, "outra") {
		t.Fatal("senha errada não deveria bater")
	}
}

func TestNewHasherDefaultCost(t *testing.T) {
	h := identity.NewHasher(0)
	if h == nil {
		t.Fatal("hasher nil")
	}
}
