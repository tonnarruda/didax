package literacy

import "testing"

// QA IA-PROFESSOR A-39: carta argumentativa vai para a rubrica de opinião;
// carta pessoal e relato, para a de narrar.
func TestDefaultRubricFor(t *testing.T) {
	for _, tc := range []struct {
		grade Grade
		genre Genre
		arg   bool
		want  string
	}{
		{"EF7", GenreCarta, true, "rub_didax_ef_argumentativo"},
		{"EF7", GenreCarta, false, "rub_didax_ef_narrativo"},
		{"EF7", GenreRelato, true, "rub_didax_ef_narrativo"}, // relato só tem a de narrar
		{"EF5", GenreCarta, true, "rub_didax_ei_narrativo"},  // anos iniciais: só a narrativa
		{"EM2", GenreCarta, true, "rub_didax_em_dissertativo"},
		{"EM2", GenreCarta, false, "rub_didax_em_geral"},
	} {
		if got := DefaultRubricFor(tc.grade, tc.genre, tc.arg); got != tc.want {
			t.Errorf("%s %s arg=%v = %q, quer %q", tc.grade, tc.genre, tc.arg, got, tc.want)
		}
	}
}
