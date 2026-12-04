package privacy

import (
	"regexp"
	"testing"
)

func TestAlias(t *testing.T) {
	a := Alias("sch_a", "stu_1")
	if !regexp.MustCompile(`^Aluno removido [0-9A-F]{4}$`).MatchString(a) {
		t.Fatalf("formato do código: %q", a)
	}
	if a != Alias("sch_a", "stu_1") {
		t.Fatal("o código tem de ser estável")
	}
	if a == Alias("sch_a", "stu_2") || a == Alias("sch_b", "stu_1") {
		t.Fatal("alunos ou escolas diferentes não podem dividir o código (na amostra)")
	}
	if !IsAlias(a) || IsAlias("Ana Souza") {
		t.Fatal("IsAlias")
	}
}

func TestConfirmMatches(t *testing.T) {
	for _, tc := range []struct {
		typed, name string
		want        bool
	}{
		{"Elisa Freitas", "Elisa Freitas", true},
		{"  elisa   freitas ", "Elisa Freitas", true},
		{"Otavio Prado", "Otávio Prado", true},
		{"Elisa", "Elisa Freitas", false},
		{"", "", false},
		{"Elisa Freitas", "", false},
	} {
		if got := ConfirmMatches(tc.typed, tc.name); got != tc.want {
			t.Errorf("ConfirmMatches(%q, %q) = %v, quer %v", tc.typed, tc.name, got, tc.want)
		}
	}
}

// Todo dado do aluno tem finalidade, base legal, retenção e destino na
// exclusão; IDs não se repetem.
func TestCatalogComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Catalog() {
		if c.ID == "" || c.Name == "" || c.Data == "" || c.Purpose == "" || c.LegalBase == "" || c.Retention == "" {
			t.Errorf("categoria incompleta: %+v", c)
		}
		if c.OnErasure != FateErased && c.OnErasure != FateAliased {
			t.Errorf("%s: destino inválido %q", c.ID, c.OnErasure)
		}
		if seen[c.ID] {
			t.Errorf("ID repetido: %s", c.ID)
		}
		seen[c.ID] = true
	}
	for _, id := range []string{"identification", "account", "answers", "scans", "fluency", "school_record"} {
		if !seen[id] {
			t.Errorf("falta a categoria %s", id)
		}
	}
}
