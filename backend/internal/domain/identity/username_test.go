package identity_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestUsernameFromName(t *testing.T) {
	cases := map[string]string{
		"Ana Silva":              "ana.silva",
		"Ana Beatriz Souza Lima": "ana.lima",
		"  João  da Conceição ":  "joao.conceicao",
		"Maria da Silva":         "maria.silva",
		"Pedro dos Santos":       "pedro.santos",
		"Luís de":                "luis",
		"Célia":                  "celia",
		"Prof. Ana Silva":        "ana.silva",
		"Coord. Célia":           "celia",
		"Prof Ana Silva":         "prof.silva", // sem ponto não é título
		"Maria-Clara O'Neil":     "mariaclara.oneil",
		"ÁGATHA MÜLLER":          "agatha.muller",
		"Li":                     "li",
		"!!!":                    "",
		"":                       "",
	}
	for in, want := range cases {
		if got := identity.UsernameFromName(in); got != want {
			t.Errorf("UsernameFromName(%q) = %q, quer %q", in, got, want)
		}
	}
	long := identity.UsernameFromName(strings.Repeat("a", 80) + " Silva")
	if len(long) > 60 {
		t.Errorf("base longa = %d caracteres", len(long))
	}
}

func TestPickUsername(t *testing.T) {
	taken := map[string]bool{"ana.silva": true, "ana.silva2": true}
	got, err := identity.PickUsername("Ana Silva", func(c string) (bool, error) { return taken[c], nil })
	if err != nil || got != "ana.silva3" {
		t.Fatalf("PickUsername = %q, %v; quer ana.silva3", got, err)
	}
	// Nome curto sempre leva sufixo de 2 dígitos para ter 3+ caracteres.
	short, _ := identity.PickUsername("Li", func(string) (bool, error) { return false, nil })
	if short != "li01" || !identity.ValidUsername(short) {
		t.Fatalf("nome curto = %q", short)
	}
	// Todo candidato gerado é um usuário válido, inclusive com sufixo no teto.
	for _, name := range []string{"X", strings.Repeat("b", 90), "Ana Silva"} {
		base := identity.UsernameFromName(name)
		for _, i := range []int{1, 2, 999} {
			if c := identity.UsernameCandidate(base, i); !identity.ValidUsername(c) {
				t.Errorf("candidato inválido %q (nome %q, i=%d)", c, name, i)
			}
		}
	}
	if _, err := identity.PickUsername("!!!", func(string) (bool, error) { return false, nil }); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nome sem letras = %v", err)
	}
	boom := errors.New("banco fora")
	if _, err := identity.PickUsername("Ana", func(string) (bool, error) { return false, boom }); !errors.Is(err, boom) {
		t.Fatalf("erro do diretório não propagou: %v", err)
	}
}
