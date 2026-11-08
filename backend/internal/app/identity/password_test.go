package identity_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// BACKLOG P0-7: o próprio usuário troca a senha; a antiga deixa de valer.
func TestChangePasswordReplacesCredential(t *testing.T) {
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())
	ctx := context.Background()

	// Duas sessões abertas antes da troca (ex.: celular e computador da escola).
	other, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := svc.ChangePassword(ctx, "usr_ana", "Didax!demo", "nova-senha-123")
	if err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if sess == nil || sess.RefreshToken == "" {
		t.Fatal("o aparelho que trocou deveria receber sessão nova")
	}
	if _, err := svc.Refresh(ctx, other.RefreshToken); !identity.IsUnauthorized(err) {
		t.Fatalf("sessão aberta com a senha antiga deveria parar de renovar, err = %v", err)
	}
	if _, err := svc.Refresh(ctx, sess.RefreshToken); err != nil {
		t.Fatalf("sessão nova deveria renovar: %v", err)
	}
	if _, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "nova-senha-123"}); err != nil {
		t.Fatalf("login com a senha nova: %v", err)
	}
	if _, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"}); !identity.IsUnauthorized(err) {
		t.Fatalf("senha antiga deveria ser recusada, err = %v", err)
	}
}

func TestChangePasswordRejections(t *testing.T) {
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())
	ctx := context.Background()

	cases := []struct {
		name, current, next, field, reason string
	}{
		{"atual errada", "errada!!", "nova-senha-123", "current_password", "mismatch"},
		{"atual vazia", "", "nova-senha-123", "current_password", "required"},
		{"nova curta", "Didax!demo", "curta", "password", "too_short"},
		{"nova igual", "Didax!demo", "Didax!demo", "new_password", "unchanged"},
	}
	for _, c := range cases {
		_, err := svc.ChangePassword(ctx, "usr_ana", c.current, c.next)
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: quer validação, veio %v", c.name, err)
			continue
		}
		if !hasFieldError(err, c.field, c.reason) {
			t.Errorf("%s: quer %s/%s, veio %v", c.name, c.field, c.reason, err)
		}
	}
	// Nenhuma recusa pode ter trocado a senha.
	if _, err := svc.Login(ctx, identity.Credentials{Email: "ana@escola.didax", Password: "Didax!demo"}); err != nil {
		t.Fatalf("senha original deveria continuar valendo: %v", err)
	}
}

// Falsificação: quem foi desativado não consegue trocar a senha (e com isso
// não "se reativa" pela escrita de senha).
func TestChangePasswordRefusesDisabledUser(t *testing.T) {
	svc, _, _ := newService(t)
	mustCreate(t, svc, userAna())
	ctx := context.Background()
	if _, err := svc.SetUserStatus(ctx, "usr_ana", domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ChangePassword(ctx, "usr_ana", "Didax!demo", "nova-senha-123"); err == nil {
		t.Fatal("usuário desativado não deveria trocar a senha")
	}
}

func hasFieldError(err error, field, reason string) bool {
	var e *lessonplan.Error
	if !errors.As(err, &e) {
		return false
	}
	for _, d := range e.Fields {
		if d.Field == field && d.Reason == reason {
			return true
		}
	}
	return false
}
