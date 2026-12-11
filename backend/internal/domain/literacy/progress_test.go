package literacy

import (
	"testing"
	"time"
)

func resultWith(r *Rubric, levels map[string]string) ResultWithRubric {
	ev := Evaluation{}
	for _, c := range r.Criteria {
		ev.Criteria = append(ev.Criteria, CriterionResult{Key: c.Key, Name: c.Name, LevelCode: levels[c.Key]})
	}
	return ResultWithRubric{Result: &AssessmentResult{Final: ev}, Rubric: r}
}

func TestCriteriaStatsAndRecommendations(t *testing.T) {
	var r *Rubric
	for _, x := range DefaultRubrics(time.Now()) {
		if x.RubricID == "rub_didax_ei_narrativo" {
			r = x
		}
	}
	all := func(code string) map[string]string {
		m := map[string]string{}
		for _, c := range r.Criteria {
			m[c.Key] = code
		}
		return m
	}
	first := all(LevelAdequado)
	first["coesao"], first["pontuacao"] = LevelInicial, LevelInicial
	second := all(LevelAvancado)
	second["coesao"], second["pontuacao"] = LevelInicial, LevelEmDesenvolvimento
	stats := CriteriaStats([]ResultWithRubric{resultWith(r, first), resultWith(r, second)})
	if stats[0].Key != "coesao" || stats[0].Level != LevelInicial || stats[0].Count != 2 || stats[1].Key != "pontuacao" || stats[1].Trend <= 0 {
		t.Fatalf("estatísticas = %+v", stats[:2])
	}
	recs := WritingRecommendations(stats)
	if len(recs) != 2 || recs[0].Competency != "coesao" || recs[0].Activity == "" || recs[0].Evidence == "" {
		t.Fatalf("recomendações = %+v", recs)
	}
	enem := resultWith(DefaultENEMRubric(time.Now()), map[string]string{"c1": "n1", "c2": "n1", "c3": "n1", "c4": "n1", "c5": "n1"})
	if got := CriteriaStats([]ResultWithRubric{enem}); len(got) != 0 {
		t.Fatal("a matriz ENEM não entra nos critérios de escrita")
	}
}

func TestReadingRecommendationNeedsAccuracy(t *testing.T) {
	if got := ReadingRecommendations([]ReadingPoint{{WCPM: 20, Accuracy: 0.95}}); len(got) != 0 {
		t.Fatal("velocidade baixa com boa precisão não gera recomendação (PRD §5.5)")
	}
	if got := ReadingRecommendations([]ReadingPoint{{WCPM: 90, Accuracy: 0.7, Title: "x"}}); len(got) != 1 {
		t.Fatal("precisão baixa gera recomendação")
	}
}

func TestInterventionLifecycle(t *testing.T) {
	now := time.Now()
	if _, err := NewIntervention("i", "s", "al", "c", "p", "", Recommendation{}, now); err == nil {
		t.Fatal("intervenção vazia aceita")
	}
	i, err := NewIntervention("i", "s", "al", "c", "p", "", Recommendation{Skill: "Coesão", Activity: "x"}, now)
	if err != nil || i.Status != InterventionPlanned || i.Origin != "recomendacao" {
		t.Fatalf("criar = %+v %v", i, err)
	}
	_ = i.SetStatus(InterventionOngoing, "começou", "p", now)
	_ = i.SetStatus(InterventionDone, "melhorou", "p", now)
	if err := i.SetStatus(InterventionOngoing, "", "p", now); err == nil {
		t.Fatal("reabriu intervenção concluída")
	}
	if len(i.History) != 3 {
		t.Fatalf("histórico = %+v", i.History)
	}
}

func TestNeedsAttention(t *testing.T) {
	p := &StudentProfile{Writing: []WritingPoint{{Mastery: LevelInicial}}, Reading: []ReadingPoint{{Accuracy: 0.7}},
		Criteria: []CriterionStat{{AvgRank: 0.1}, {AvgRank: 0.2}}}
	if got := p.NeedsAttention(); len(got) != 3 {
		t.Fatalf("motivos = %v", got)
	}
	if got := (&StudentProfile{}).NeedsAttention(); len(got) != 0 {
		t.Fatal("sem avaliação não é baixo desempenho (RN-014)")
	}
}
