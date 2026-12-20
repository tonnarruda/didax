package privacy_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
)

func TestAliasAndCatalog(t *testing.T) {
	if len(privacy.Catalog()) == 0 {
		t.Fatal("catálogo vazio")
	}
	alias := privacy.Alias("t1", "s1")
	if !privacy.IsAlias(alias) {
		t.Fatalf("alias = %s", alias)
	}
	if privacy.Alias("t1", "s1") != alias {
		t.Fatal("alias deveria ser estável")
	}
	if privacy.IsAlias("Aluno Demo") {
		t.Fatal("nome comum não é alias")
	}
}
