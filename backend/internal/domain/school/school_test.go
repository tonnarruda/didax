package school

import "testing"

func TestValidSlug(t *testing.T) {
	t.Parallel()

	ok := []string{"demo", "colegio-alfa", "a1"}
	for _, slug := range ok {
		if !ValidSlug(slug) {
			t.Fatalf("ValidSlug(%q) = false, quer true", slug)
		}
	}

	bad := []string{"", "Admin", "admin", "www", "api", "backoffice", "-x", "x-", "a b", "escola.a"}
	for _, slug := range bad {
		if ValidSlug(slug) {
			t.Fatalf("ValidSlug(%q) = true, quer false", slug)
		}
	}
}

func TestHasModule(t *testing.T) {
	t.Parallel()

	s := School{Modules: []Module{ModuleGestao}}
	if !s.HasModule(ModuleEssencial) {
		t.Fatal("essencial deve estar sempre ligado")
	}
	if !s.HasModule(ModuleGestao) {
		t.Fatal("gestão contratada deveria estar ligada")
	}
	if s.HasModule(ModuleFluencia) {
		t.Fatal("letramento não contratado não pode aparecer")
	}
}

func TestActive(t *testing.T) {
	t.Parallel()

	if !(School{Status: StatusActive}).Active() {
		t.Fatal("escola ativa")
	}
	if (School{Status: StatusSuspended}).Active() {
		t.Fatal("escola suspensa não está ativa")
	}
}
