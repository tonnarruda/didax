package literacy

import (
	"strings"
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
	if _, err := NewIntervention("i", "s", []string{"al"}, "c", "p", "", Recommendation{}, now); err == nil {
		t.Fatal("intervenção vazia aceita")
	}
	if _, err := NewIntervention("i", "s", []string{" "}, "c", "p", "", Recommendation{Skill: "Coesão", Activity: "x"}, now); err == nil {
		t.Fatal("intervenção sem aluno aceita")
	}
	i, err := NewIntervention("i", "s", []string{"al", "al2", "al"}, "c", "p", "", Recommendation{Skill: "Coesão", Activity: "x"}, now)
	if err != nil || i.Status != InterventionPlanned || i.Origin != "recomendacao" {
		t.Fatalf("criar = %+v %v", i, err)
	}
	if len(i.StudentIDs) != 2 || !i.Has("al2") || i.Has("al3") {
		t.Fatalf("grupo = %v", i.StudentIDs)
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

func TestSuggestFromResult(t *testing.T) {
	r := DefaultRubrics(time.Now())[1] // narrativa, anos iniciais
	ev := Evaluation{}
	for _, c := range r.Criteria {
		lv := LevelAdequado
		if c.Key == "coesao" {
			lv = LevelInicial
		}
		if c.Key == "pontuacao" {
			lv = LevelEmDesenvolvimento
		}
		ev.Criteria = append(ev.Criteria, CriterionResult{Key: c.Key, Name: c.Name, LevelCode: lv, LevelLabel: MasteryLabels[lv],
			Evidence: []Evidence{{Quote: "ai ele foi"}}})
	}
	rec, ok := SuggestFromResult(r, ev)
	if !ok || rec.Competency != "coesao" || rec.Activity != writingRecCatalog["coesao"].activity || !strings.Contains(rec.Evidence, "ai ele foi") {
		t.Fatalf("sugestão = %+v %v", rec, ok)
	}
	for i := range ev.Criteria {
		ev.Criteria[i].LevelCode = LevelAdequado
	}
	if _, ok := SuggestFromResult(r, ev); ok {
		t.Fatal("sugeriu intervenção para correção toda adequada")
	}
	enem := DefaultENEMRubric(time.Now())
	ee := Evaluation{}
	for _, c := range enem.Criteria {
		code := "n4"
		if c.Key == "c3" {
			code = "n2"
		}
		ee.Criteria = append(ee.Criteria, CriterionResult{Key: c.Key, Name: c.Name, LevelCode: code, LevelLabel: "Nível"})
	}
	if rec, ok := SuggestFromResult(enem, ee); !ok || rec.Competency != "c3" || rec.Skill != recCatalog["c3"].skill {
		t.Fatalf("sugestão ENEM = %+v %v", rec, ok)
	}
}

func TestSuggestFromReading(t *testing.T) {
	low := ReadingMetrics{WCPM: 40, Accuracy: 0.8, Prosody: ProsodyEstimate{Label: "boa"}}
	if rec, ok := SuggestFromReading(low, "Dia de chuva"); !ok || rec.Competency != "leitura" || !strings.Contains(rec.Evidence, "80% de precisão") {
		t.Fatalf("precisão = %+v %v", rec, ok)
	}
	if rec, ok := SuggestFromReading(ReadingMetrics{WCPM: 90, Accuracy: 0.95, Prosody: ProsodyEstimate{Label: "baixa"}}, "x"); !ok || rec.Competency != "leitura_expressividade" {
		t.Fatalf("expressividade = %+v %v", rec, ok)
	}
	if _, ok := SuggestFromReading(ReadingMetrics{WCPM: 130, Accuracy: 0.98, Prosody: ProsodyEstimate{Label: "boa"}}, "x"); ok {
		t.Fatal("sugeriu intervenção para leitura boa")
	}
}

// D-23: atividade vinculada põe a intervenção em andamento; conclusão por aluno.
func TestInterventionLinkAndConcludeFor(t *testing.T) {
	now := time.Now()
	i, _ := NewIntervention("i", "s", []string{"a", "b"}, "c", "p", "", Recommendation{Skill: "Coesão", Activity: "x"}, now)
	if err := i.LinkActivity("lac1", "Carta", "p", false, now); err != nil || i.Status != InterventionPlanned || len(i.ActivityIDs) != 1 {
		t.Fatalf("vincular rascunho = %+v %v", i, err)
	}
	if err := i.LinkActivity("lac1", "Carta", "p", true, now); err != nil || i.Status != InterventionOngoing || len(i.ActivityIDs) != 1 {
		t.Fatalf("vincular publicada = %+v %v", i, err)
	}
	if err := i.ConcludeFor([]string{"x"}, "p", now); err == nil {
		t.Fatal("concluiu aluno de fora")
	}
	if err := i.ConcludeFor([]string{"a"}, "p", now); err != nil || i.Status != InterventionOngoing || !i.IsConcluded("a") || len(i.OpenStudents()) != 1 {
		t.Fatalf("concluir para um = %+v %v", i, err)
	}
	if err := i.ConcludeFor([]string{"a"}, "p", now); err == nil {
		t.Fatal("concluiu de novo quem já estava concluído")
	}
	if err := i.ConcludeFor([]string{"b"}, "p", now); err != nil || i.Status != InterventionDone {
		t.Fatalf("concluir o último = %+v %v", i.Status, err)
	}
	if err := i.LinkActivity("lac2", "x", "p", true, now); err == nil {
		t.Fatal("vinculou atividade a intervenção encerrada")
	}
}

func TestImproved(t *testing.T) {
	ini := &Snapshot{Rank: 0}
	if !Improved("coesao", ini, Snapshot{Rank: 1.0 / 3}) || Improved("coesao", ini, Snapshot{Rank: 0}) {
		t.Fatal("escrita: subir um nível é avançar; ficar no mesmo, não")
	}
	if !Improved("coesao", nil, Snapshot{Rank: 2.0 / 3}) || Improved("coesao", nil, Snapshot{Rank: 1.0 / 3}) {
		t.Fatal("sem antes: vale chegar ao adequado")
	}
	if !Improved("leitura", &Snapshot{Rank: 0.7}, Snapshot{Rank: 0.76}) || Improved("leitura", &Snapshot{Rank: 0.7}, Snapshot{Rank: 0.72}) || !Improved("leitura", nil, Snapshot{Rank: 0.92}) {
		t.Fatal("leitura: 5 pontos de precisão ou 90%")
	}
}
