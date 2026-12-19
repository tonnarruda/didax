package literacy

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// D-23: intervenção com "antes" gravado; redação vinculada vai só para quem
// está em acompanhamento e põe a intervenção em andamento ao publicar; o
// "depois" vem da correção dela; o professor conclui só para quem avançou.
func TestInterventionCycle(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	// "Antes": Ana com Coesão no nível inicial.
	correct(t, f, f.submit(t, "al1"), "coesao", 0)

	iv, err := f.s.CreateIntervention(ctx, prof, []string{"al1", "al2"}, "", lit.Recommendation{Competency: "coesao", Skill: "Coesão", Activity: "Reescrita com conectivos"})
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := iv.Baseline["al1"]; !ok || b.Rank != 0 || b.Label == "" {
		t.Fatalf("antes da Ana = %+v", iv.Baseline)
	}
	if _, ok := iv.Baseline["al2"]; ok {
		t.Fatal("Beto sem correção ganhou um antes")
	}

	// Aplicar: turma errada é recusada; a certa vai só para o grupo.
	p := approved(t, f.s, prof)
	if _, err := f.s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_2a"}, InterventionID: iv.ID}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("turma de fora = %v", err)
	}
	res, err := f.s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_5a"}, InterventionID: iv.ID})
	if err != nil || !slices.Equal(res.Activity.StudentIDs, []string{"al1", "al2"}) {
		t.Fatalf("redação vinculada = %+v %v", res, err)
	}
	if v, _ := f.s.GetIntervention(ctx, prof, iv.ID); v.Status != lit.InterventionPlanned || len(v.Activities) != 1 || v.Activities[0].Published {
		t.Fatalf("antes de publicar = %+v", v)
	}
	act, err := f.s.PublishActivity(ctx, prof, res.Activity.ID)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := f.s.GetIntervention(ctx, prof, iv.ID)
	if v.Status != lit.InterventionOngoing || v.Progress[0].Outcome != "aguardando" {
		t.Fatalf("depois de publicar = %+v %+v", v.Status, v.Progress)
	}

	// "Depois": Ana sobe para adequado; Beto fica no inicial.
	f.clock.Advance(24 * time.Hour)
	f.act = act
	correct(t, f, f.submit(t, "al1"), "coesao", 2)
	correct(t, f, f.submit(t, "al2"), "coesao", 0)
	v, _ = f.s.GetIntervention(ctx, prof, iv.ID)
	if v.Progress[0].Outcome != "avancou" || v.Progress[0].After == nil || v.Progress[1].Outcome != "nao_avancou" {
		t.Fatalf("andamento = %+v", v.Progress)
	}

	// Conclui só para a Ana: o Beto segue em acompanhamento.
	if _, err := f.s.ConcludeIntervention(ctx, student("al1"), iv.ID, []string{"al1"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno conclui = %v", err)
	}
	got, err := f.s.ConcludeIntervention(ctx, prof, iv.ID, []string{"al1"})
	if err != nil || got.Status != lit.InterventionOngoing || !got.IsConcluded("al1") || got.IsConcluded("al2") {
		t.Fatalf("concluir para a Ana = %+v %v", got, err)
	}
	m, _ := f.s.ManagementOverview(ctx, coord)
	for _, fl := range m.Flagged {
		if fl.StudentID == "al2" {
			t.Fatal("Beto, ainda em acompanhamento, aparece como sinalizado sem intervenção")
		}
	}
}

// correct publica a correção manual da entrega com o nível escolhido no
// critério (índice na escala) e o adequado nos outros.
func correct(t *testing.T, f *flow, sub *lit.Submission, key string, level int) {
	t.Helper()
	ctx := context.Background()
	form, err := f.s.GetManualForm(ctx, prof, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	var crit []lit.CriterionResult
	for _, c := range form.Rubric.Criteria {
		i := 2
		if c.Key == key {
			i = level
		}
		crit = append(crit, lit.CriterionResult{Key: c.Key, LevelCode: c.Levels[i].Code})
	}
	if _, err := f.s.SaveManualAssessment(ctx, prof, sub.ID, ManualInput{Criteria: crit, Publish: true}); err != nil {
		t.Fatal(err)
	}
}
