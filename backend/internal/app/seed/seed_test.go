package seed

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestDemoCreatesTwoSchools(t *testing.T) {
	store := memory.New()
	ctx := context.Background()
	if err := Demo(ctx, store); err != nil {
		t.Fatal(err)
	}
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	outra, err := store.FindSchoolBySlug(ctx, "outra")
	if err != nil {
		t.Fatal(err)
	}
	if !sys.ValidID(demo.ID) || !sys.ValidID(outra.ID) {
		t.Fatalf("ids da escola devem ser UUID: %q %q", demo.ID, outra.ID)
	}
	ana, err := store.FindUserByTenantEmail(ctx, demo.ID, "ana@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	bruno, err := store.FindUserByTenantEmail(ctx, outra.ID, "bruno@outra.didax")
	if err != nil {
		t.Fatal(err)
	}
	if !sys.ValidID(ana.ID) || !sys.ValidID(bruno.ID) {
		t.Fatalf("ids de usuário devem ser UUID: %q %q", ana.ID, bruno.ID)
	}
	if ana.TenantID != demo.ID || bruno.TenantID != outra.ID {
		t.Fatal("usuário precisa apontar para o UUID da escola")
	}
	for _, email := range []string{
		"celia@escola.didax", "diretor@escola.didax", "admin@escola.didax",
		"aluno@escola.didax", "responsavel@escola.didax",
	} {
		user, err := store.FindUserByTenantEmail(ctx, demo.ID, email)
		if err != nil {
			t.Fatalf("%s: %v", email, err)
		}
		if !sys.ValidID(user.ID) {
			t.Fatalf("id de %s = %q", email, user.ID)
		}
	}
	op, err := store.FindOperatorByEmail(ctx, "nina@didax")
	if err != nil {
		t.Fatal(err)
	}
	if !sys.ValidID(op.ID) {
		t.Fatalf("id do operador = %q", op.ID)
	}
	pending, err := store.FindUserByTenantEmail(ctx, demo.ID, "nova@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	if pending.Status != identity.StatusPending {
		t.Fatalf("convidado demo = %s", pending.Status)
	}
}
