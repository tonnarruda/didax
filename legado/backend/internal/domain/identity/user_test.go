package identity_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNormalizeEmail(t *testing.T) {
	cases := map[string]string{
		"  Ana@Escola.Didax ": "ana@escola.didax",
		"ana@escola.didax":    "ana@escola.didax",
		"":                    "",
		"   ":                 "",
	}
	for in, want := range cases {
		if got := identity.NormalizeEmail(in); got != want {
			t.Errorf("NormalizeEmail(%q) = %q, quer %q", in, got, want)
		}
	}
}

func TestUserActorAndPublic(t *testing.T) {
	u := identity.User{
		ID:           "usr_ana",
		Email:        "ana@escola.didax",
		PasswordHash: "hash-secreto",
		Name:         "Prof. Ana Silva",
		Role:         lessonplan.RoleProfessor,
		TenantID:     "sch_a",
		ClassIDs:     []string{"cls_9a"},
		CreatedAt:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	actor := u.Actor()
	if actor.UserID != "usr_ana" || actor.TenantID != "sch_a" || actor.Role != lessonplan.RoleProfessor {
		t.Errorf("Actor = %+v", actor)
	}
	if actor.Name != "Prof. Ana Silva" || len(actor.ClassIDs) != 1 {
		t.Errorf("Actor nome/turmas = %+v", actor)
	}

	pub := u.Public()
	if pub.PasswordHash != "" {
		t.Fatal("Public não pode expor o hash da senha")
	}
	if pub.Email != "ana@escola.didax" || pub.Role != lessonplan.RoleProfessor {
		t.Errorf("Public = %+v", pub)
	}
}

func TestUserValidate(t *testing.T) {
	ok := identity.User{
		ID: "usr_ana", Email: "ana@escola.didax", Name: "Ana",
		Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("válido recusado: %v", err)
	}

	bad := ok
	bad.Role = "secretario"
	if err := bad.Validate(); err == nil {
		t.Fatal("papel inválido deveria falhar")
	}

	noEmail := ok
	noEmail.Email = ""
	if err := noEmail.Validate(); err == nil {
		t.Fatal("email vazio deveria falhar")
	}
}
