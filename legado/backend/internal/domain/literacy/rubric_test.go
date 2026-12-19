package literacy

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func twoCriteria() *Rubric {
	return &Rubric{Name: "T", Stage: StageEFFinais, Criteria: buildCriteria([]criterionSpec{
		{key: "a", name: "A", weight: 2},
		{key: "b", name: "B", weight: 1},
	})}
}

// RB-07: nota de 0 a 10 com pesos, nível geral pela mediana.
func TestRubricScore(t *testing.T) {
	cases := []struct {
		name    string
		chosen  map[string]string
		score   float64
		mastery string
	}{
		{"tudo no mínimo", map[string]string{"a": LevelInicial, "b": LevelInicial}, 0, LevelInicial},
		{"tudo no máximo", map[string]string{"a": LevelAvancado, "b": LevelAvancado}, 10, LevelAvancado},
		{"peso conta: A no máximo, B no mínimo", map[string]string{"a": LevelAvancado, "b": LevelInicial}, 6.7, LevelAdequado},
		{"peso conta: A no mínimo, B no máximo", map[string]string{"a": LevelInicial, "b": LevelAvancado}, 3.3, LevelAdequado},
		{"níveis vizinhos: a mediana cai na fronteira e sobe", map[string]string{"a": LevelEmDesenvolvimento, "b": LevelAdequado}, 4.4, LevelAdequado},
		{"um degrau acima do mínimo não tira do Inicial", map[string]string{"a": LevelInicial, "b": LevelEmDesenvolvimento}, 1.1, LevelInicial},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, m, err := twoCriteria().Score(c.chosen)
			if err != nil {
				t.Fatal(err)
			}
			if s != c.score || m != c.mastery {
				t.Fatalf("Score = %v %s, quer %v %s", s, m, c.score, c.mastery)
			}
		})
	}
}

func TestRubricScoreErrors(t *testing.T) {
	r := twoCriteria()
	for name, chosen := range map[string]map[string]string{
		"falta critério":    {"a": LevelInicial},
		"nível inexistente": {"a": "otimo", "b": LevelInicial},
		"critério a mais":   {"a": LevelInicial, "b": LevelInicial, "c": LevelInicial},
	} {
		if _, _, err := r.Score(chosen); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: erro = %v, quer validation_failed", name, err)
		}
	}
}

func TestRubricValidate(t *testing.T) {
	ok := twoCriteria()
	if err := ok.Validate(); err != nil {
		t.Fatalf("rubrica válida recusada: %v", err)
	}
	bad := []func(r *Rubric){
		func(r *Rubric) { r.Name = " " },
		func(r *Rubric) { r.Stage = "ei" },
		func(r *Rubric) { r.Criteria = nil },
		func(r *Rubric) { r.Criteria[1].Key = "a" },
		func(r *Rubric) { r.Criteria[0].Weight = 0 },
		func(r *Rubric) { r.Criteria[0].Levels = r.Criteria[0].Levels[:1] },
		func(r *Rubric) { r.Criteria[0].Levels[2].Points = 0 },
		func(r *Rubric) { r.Grades = []Grade{"EF2"} },                // série de outra etapa
		func(r *Rubric) { r.Genres = []Genre{GenreDissertativoArg} }, // gênero do EM
	}
	for i, mut := range bad {
		r := twoCriteria()
		mut(r)
		if err := r.Validate(); err == nil {
			t.Errorf("mutação %d deveria ser recusada", i)
		}
	}
}

// As rubricas DIDAX semeadas são válidas, provisórias e cobrem todas as
// séries com ao menos uma rubrica para cada gênero da etapa.
func TestDefaultRubrics(t *testing.T) {
	rs := DefaultRubrics(time.Now())
	for _, r := range rs {
		if err := r.Validate(); err != nil {
			t.Fatalf("%s inválida: %v", r.RubricID, err)
		}
		if !r.Provisional || !r.Global() || r.Version != 1 {
			t.Fatalf("%s: provisória/global/versão = %v %v %d", r.RubricID, r.Provisional, r.Global(), r.Version)
		}
	}
	for _, g := range Grades {
		for _, genre := range GenresFor(g.Stage()) {
			found := false
			for _, r := range rs {
				if r.FitsGrade(g) && r.FitsGenre(genre) {
					found = true
				}
			}
			if !found {
				t.Errorf("sem rubrica DIDAX para %s × %s", g, genre)
			}
		}
	}
}

func TestNextVersionKeepsIdentity(t *testing.T) {
	r := DefaultRubrics(time.Now())[0]
	edited := *r
	edited.Name = "Editada"
	n := r.NextVersion("v2", edited, "usr_x", time.Now())
	if n.RubricID != r.RubricID || n.Version != 2 || n.Name != "Editada" || r.Name == "Editada" {
		t.Fatalf("versão nova = %+v", n)
	}
}

func TestParseGrade(t *testing.T) {
	cases := map[string]Grade{"5º ano": "EF5", "9º": "EF9", "2º ano EM": "EM2", "1ª série do Ensino Médio": "EM1", "EF3": "EF3", "3º ano em": "EM3"}
	for in, want := range cases {
		if g, ok := ParseGrade(in); !ok || g != want {
			t.Errorf("ParseGrade(%q) = %q %v, quer %q", in, g, ok, want)
		}
	}
	for _, in := range []string{"", "Infantil 5", "Maternal II", "turma A", "10º ano"} {
		if g, ok := ParseGrade(in); ok {
			t.Errorf("ParseGrade(%q) = %q, quer não reconhecido", in, g)
		}
	}
	if EF := Grade("EF6"); EF.Stage() != StageEFFinais || Grade("EF5").Stage() != StageEFIniciais || Grade("EM1").Stage() != StageEM || Grade("EM2").Label() != "2º ano EM" {
		t.Fatal("etapa ou rótulo da série")
	}
}
