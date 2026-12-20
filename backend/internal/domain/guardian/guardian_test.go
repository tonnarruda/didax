package guardian_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
)

func TestLinkInviteAndRevoke(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if _, err := guardian.NewLink("l1", "t1", "", "s1", now); err == nil {
		t.Fatal("vínculo sem responsável deveria falhar")
	}
	link, err := guardian.NewLink("l1", "t1", "g1", "s1", now)
	if err != nil {
		t.Fatal(err)
	}
	if link.Status != guardian.StatusActive {
		t.Fatalf("status = %s", link.Status)
	}
	link.Revoke(now)
	if link.Status != guardian.StatusRevoked {
		t.Fatal("revogar deveria encerrar o vínculo")
	}
}
