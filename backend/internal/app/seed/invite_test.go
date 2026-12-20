package seed

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestEnsureDemoInviteCreatesPendingAccount(t *testing.T) {
	store := memory.New()
	ctx := context.Background()
	if err := Demo(ctx, store); err != nil {
		t.Fatal(err)
	}
	svc := auth.New(store, sys.RealClock{})
	if err := EnsureDemoInvite(ctx, store, svc, nil); err != nil {
		t.Fatal(err)
	}
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	user, err := store.FindUserByTenantEmail(ctx, demo.ID, "nova@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	if user.Status != identity.StatusPending {
		t.Fatalf("status = %s", user.Status)
	}
}
