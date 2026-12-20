package credits_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
)

func TestWalletBlocksOnlyInActiveMode(t *testing.T) {
	wallet := credits.Wallet{Quota: 10, Used: 10, Mode: credits.ModeShadow}
	if err := wallet.CanSpend(1, 100, 0); err != nil {
		t.Fatalf("sombra não bloqueia: %v", err)
	}
	wallet.Mode = credits.ModeActive
	if err := wallet.CanSpend(1, 100, 0); err == nil {
		t.Fatal("ativo sem saldo deveria bloquear")
	}
	wallet.Used = 4
	if err := wallet.CanSpend(1, 5, 5); err == nil {
		t.Fatal("teto do professor deveria bloquear")
	}
	if err := wallet.CanSpend(1, 5, 4); err != nil {
		t.Fatal(err)
	}
	wallet.Spend(2)
	if wallet.Used != 6 {
		t.Fatalf("usado = %d", wallet.Used)
	}
}
