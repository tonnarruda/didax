package literacy

import (
	"slices"
	"testing"
	"time"
)

// T-EN1: total ENEM = soma dos pontos; competência faltando recusada.
func TestEnemTotal(t *testing.T) {
	r := DefaultENEMRubric(time.Now())
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	chosen := map[string]string{"c1": "n5", "c2": "n4", "c3": "n3", "c4": "n2", "c5": "n0"}
	if total, err := r.EnemTotal(chosen); err != nil || total != 200+160+120+80+0 {
		t.Fatalf("total = %d %v", total, err)
	}
	delete(chosen, "c5")
	if _, err := r.EnemTotal(chosen); err == nil {
		t.Fatal("competência faltando aceita")
	}
	if !r.FitsGrade("EF9") || r.FitsGrade("EF8") || !r.FitsGenre(GenreDissertativoArg) {
		t.Fatal("matriz ENEM deve servir do 9º ao 3º EM, só no dissertativo-argumentativo")
	}
	for _, c := range r.Criteria {
		for _, l := range c.Levels {
			if l.Label == "" || l.Label[0] == '0' || l.Points%40 != 0 {
				t.Fatalf("nível %+v", l)
			}
		}
	}
}

// T-EN2: modo por série.
func TestEnemMode(t *testing.T) {
	cases := map[Grade]EnemMode{"EF8": "", "EF9": EnemFormative, "EM1": EnemDevelopment, "EM2": EnemDevelopment, "EM3": EnemSimulado}
	for g, want := range cases {
		if got := EnemModeFor(g); got != want {
			t.Errorf("%s = %s, quer %s", g, got, want)
		}
	}
	if ShowsEnemScore("EF9") || !ShowsEnemScore("EM1") || !ShowsEnemScore("EM3") {
		t.Fatal("o 9º ano não vê pontuação; o EM vê")
	}
	if !GenreDissertativoArg.AllowedForGrade("EF9") || GenreDissertativoArg.AllowedForGrade("EF8") {
		t.Fatal("dissertativo-argumentativo no 9º ano")
	}
}

func TestTopicsAndRecommend(t *testing.T) {
	for _, tp := range DefaultTopics(time.Now()) {
		if !tp.Provisional || !tp.Global() || len(tp.MotivatingTexts) == 0 || !tp.FitsGrade("EM3") {
			t.Fatalf("tema %s", tp.ID)
		}
		in := tp.ToPrompt("EM2", "rub_didax_enem")
		if err := in.Validate(); err != nil || in.Genre != GenreDissertativoArg {
			t.Fatalf("proposta do tema %s: %v", tp.ID, err)
		}
	}
	if _, err := NewTopic("t", "sch", "u", TopicInput{Theme: "x", Grades: []Grade{"EF5"}}, time.Now()); err == nil {
		t.Fatal("tema para o 5º ano aceito")
	}
	pts := []EnemPoint{
		{Competency: map[string]int{"c1": 160, "c2": 80, "c3": 120, "c4": 160, "c5": 40}},
		{Competency: map[string]int{"c1": 160, "c2": 120, "c3": 160, "c4": 160, "c5": 80}},
	}
	recs := Recommend(pts, map[string]string{"c5": "C5 · Proposta de intervenção"})
	if len(recs) != 2 || recs[0].Competency != "c5" || recs[1].Competency != "c2" || recs[0].Activity == "" {
		t.Fatalf("recomendações = %+v", recs)
	}
	strong := []EnemPoint{{Competency: map[string]int{"c1": 200, "c2": 200, "c3": 160, "c4": 200, "c5": 200}}}
	if got := Recommend(strong, nil); len(got) != 0 {
		t.Fatalf("aluno forte recebeu %d recomendações", len(got))
	}
}

func TestWeakestCompetencies(t *testing.T) {
	cases := []struct {
		name string
		comp map[string]int
		want []string
	}{
		{"mais baixa", map[string]int{"c1": 160, "c2": 120, "c3": 80, "c4": 160, "c5": 40}, []string{"c5"}},
		{"empate entra todas", map[string]int{"c1": 120, "c2": 80, "c3": 80, "c4": 160, "c5": 200}, []string{"c2", "c3"}},
		{"todas iguais: nenhuma", map[string]int{"c1": 160, "c2": 160, "c3": 160, "c4": 160, "c5": 160}, []string{}},
		{"sem competências", map[string]int{}, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WeakestCompetencies(EnemPoint{Competency: tc.comp}); !slices.Equal(got, tc.want) {
				t.Fatalf("= %v, quer %v", got, tc.want)
			}
		})
	}
}
