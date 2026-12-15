package app

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// FR-28: cria uma vez; depois só liga a flag; senha só muda com ResetPassword.
func TestIntegrationEnsurePlatformAdmin(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	in := PlatformAdminInput{Email: "Ops@Didax.com.br", Name: "Ops Didax", Password: pw}

	created, username, err := e.svc.EnsurePlatformAdmin(ctx, in)
	if err != nil || !created || username != "ops.didax" {
		t.Fatalf("1ª: %v %q %v", created, username, err)
	}
	a, err := e.login(t, "ops.didax", pw)
	if err != nil || !a.User.IsPlatformAdmin {
		t.Fatalf("login do admin: %+v %v", a.User, err)
	}

	in.Password = "Outra-senha-9"
	if created, _, err := e.svc.EnsurePlatformAdmin(ctx, in); err != nil || created {
		t.Fatalf("2ª sem reset: %v %v", created, err)
	}
	if _, err := e.login(t, "ops.didax", pw); err != nil {
		t.Fatal("sem -reset-password a senha não pode mudar")
	}
	in.ResetPassword = true
	if _, _, err := e.svc.EnsurePlatformAdmin(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := e.login(t, "ops.didax", "Outra-senha-9"); err != nil {
		t.Fatalf("com -reset-password: %v", err)
	}

	// Usuário comum existente vira platform admin sem perder a senha.
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	if created, username, err := e.svc.EnsurePlatformAdmin(ctx, PlatformAdminInput{Email: ana.Email, Name: "Ana Lima"}); err != nil || created || username != "ana.lima" {
		t.Fatalf("usuário existente: %v %q %v", created, username, err)
	}
	if a, err := e.login(t, "ana.lima", pw); err != nil || !a.User.IsPlatformAdmin {
		t.Fatalf("ana virou admin com a mesma senha: %+v %v", a.User, err)
	}

	for name, bad := range map[string]PlatformAdminInput{
		"e-mail inválido": {Email: "ops", Name: "Ops Didax", Password: pw},
		"senha fraca":     {Email: "novo@didax.com.br", Name: "Novo Admin", Password: "curta"},
	} {
		if _, _, err := e.svc.EnsurePlatformAdmin(ctx, bad); !errs.Is(err, errs.Invalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := e.repo.UserByEmail(ctx, "novo@didax.com.br"); !errs.Is(err, errs.NotFound) {
		t.Error("senha fraca não pode criar o usuário")
	}
}
