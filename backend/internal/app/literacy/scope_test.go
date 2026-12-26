package literacy

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// O recorte da coordenação vale em todo o Letramento: quem coordena só o 7º B
// não chega ao que é do 5º A nem do 2º A, por lista ou por id.
func TestCoordinatorScope(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	scoped := func(ids ...string) lessonplan.Actor {
		a := coord
		a.Scope = &lessonplan.ViewScope{Classes: map[string]bool{}, Teachers: map[string]bool{}}
		for _, id := range ids {
			a.Scope.Classes[id] = true
		}
		return a
	}
	only7b, only5a := scoped("cls_7b"), scoped("cls_5a")

	publishOne(t, f, "al1") // 5º A, na atividade só do 5º A
	only5aAct := f.act
	results, err := f.repo.ListLiteracyResults(ctx, "sch_a", ports.ResultFilter{StudentID: "al1"})
	if err != nil || len(results) != 1 {
		t.Fatalf("correção = %v %v", results, err)
	}
	iv, err := f.s.CreateIntervention(ctx, prof, []string{"al1"}, "manual", lit.Recommendation{Skill: "Pontuação", Activity: "Ditado", Goal: "Usar ponto final"})
	if err != nil {
		t.Fatal(err)
	}
	reading := measuredReading(t, f, "antes") // 2º A
	// Atividade das duas turmas: cada coordenação vê só as produções da sua.
	res, err := f.s.CreateActivity(ctx, admin, lit.ActivityInput{PromptID: approved(t, f.s, admin).ID, ClassIDs: []string{"cls_5a", "cls_7b"}})
	if err != nil {
		t.Fatal(err)
	}
	if f.act, err = f.s.PublishActivity(ctx, admin, res.Activity.ID); err != nil {
		t.Fatal(err)
	}
	of5a, of7b := f.submit(t, "al2"), f.submit(t, "al3")

	t.Run("por id, fora do recorte", func(t *testing.T) {
		calls := map[string]func(lessonplan.Actor) error{
			"atividade": func(a lessonplan.Actor) error { _, err := f.s.GetActivity(ctx, a, only5aAct.ID); return err },
			"produções da atividade": func(a lessonplan.Actor) error {
				_, err := f.s.ListActivitySubmissions(ctx, a, only5aAct.ID)
				return err
			},
			"produção":          func(a lessonplan.Actor) error { _, err := f.s.GetSubmission(ctx, a, of5a.ID); return err },
			"correção":          func(a lessonplan.Actor) error { _, err := f.s.GetResult(ctx, a, results[0].ID); return err },
			"perfil do aluno":   func(a lessonplan.Actor) error { _, err := f.s.StudentProfile(ctx, a, "al1"); return err },
			"ENEM do aluno":     func(a lessonplan.Actor) error { _, err := f.s.StudentEnemProgress(ctx, a, "al1"); return err },
			"leituras do aluno": func(a lessonplan.Actor) error { _, err := f.s.StudentReadingHistory(ctx, a, "al1"); return err },
			"indicadores":       func(a lessonplan.Actor) error { _, err := f.s.ClassIndicators(ctx, a, "cls_5a"); return err },
			"ENEM da turma":     func(a lessonplan.Actor) error { _, err := f.s.ClassEnemProgress(ctx, a, "cls_5a"); return err },
			"intervenções":      func(a lessonplan.Actor) error { _, _, err := f.s.ClassInterventions(ctx, a, "cls_5a"); return err },
			"intervenção":       func(a lessonplan.Actor) error { _, err := f.s.GetIntervention(ctx, a, iv.ID); return err },
		}
		for name, call := range calls {
			if err := call(only7b); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
				t.Errorf("%s: coordenação do 7º B recebeu %v, quer não encontrado", name, err)
			}
			if err := call(only5a); err != nil {
				t.Errorf("%s: coordenação do 5º A perdeu o acesso: %v", name, err)
			}
			if err := call(coord); err != nil {
				t.Errorf("%s: coordenação da escola inteira perdeu o acesso: %v", name, err)
			}
		}
		if _, _, err := f.s.GetFile(ctx, only7b, of5a.ID, 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("foto da redação = %v", err)
		}
		if _, err := f.s.GetReadingActivity(ctx, only7b, reading.ActivityID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("atividade de leitura = %v", err)
		}
		if _, err := f.s.GetReadingActivity(ctx, scoped("cls_2a"), reading.ActivityID); err != nil {
			t.Errorf("coordenação do 2º A perdeu a atividade de leitura: %v", err)
		}
	})

	t.Run("listas", func(t *testing.T) {
		if acts, err := f.s.ListActivities(ctx, only7b, ports.ActivityFilter{}); err != nil || len(acts) != 1 || acts[0].ID != f.act.ID {
			t.Errorf("atividades = %d %v, quer só a das duas turmas", len(acts), err)
		}
		if subs, err := f.s.ListActivitySubmissions(ctx, only7b, f.act.ID); err != nil || len(subs) != 1 || subs[0].ID != of7b.ID {
			t.Errorf("produções da atividade das duas turmas = %d %v, quer só a do 7º B", len(subs), err)
		}
		if subs, err := f.s.ListActivitySubmissions(ctx, coord, f.act.ID); err != nil || len(subs) != 2 {
			t.Errorf("escola inteira vê %d produções %v, quer 2", len(subs), err)
		}
		if acts, err := f.s.ListReadingActivities(ctx, only7b); err != nil || len(acts) != 0 {
			t.Errorf("atividades de leitura = %d %v", len(acts), err)
		}
		if acts, err := f.s.ListReadingActivities(ctx, scoped("cls_2a")); err != nil || len(acts) != 1 {
			t.Errorf("atividades de leitura do 2º A = %d %v", len(acts), err)
		}
		if ivs, err := f.s.Interventions(ctx, only7b, ""); err != nil || len(ivs) != 0 {
			t.Errorf("intervenções = %d %v", len(ivs), err)
		}
		if ivs, err := f.s.Interventions(ctx, only5a, ""); err != nil || len(ivs) != 1 {
			t.Errorf("intervenções do 5º A = %d %v", len(ivs), err)
		}
		if o, err := f.s.SchoolOverview(ctx, only7b); err != nil || len(o) != 1 || o[0].ClassID != "cls_7b" {
			t.Errorf("visão geral = %+v %v", o, err)
		}
	})

	t.Run("painel de gestão", func(t *testing.T) {
		f.clock.Advance(22 * 24 * time.Hour)
		m, err := f.s.ManagementOverview(ctx, only7b)
		if err != nil || len(m.Classes) != 1 || m.Classes[0].ClassID != "cls_7b" || len(m.Interventions) != 0 {
			t.Fatalf("painel = %+v %v", m, err)
		}
		if len(m.Stalled) != 1 || m.Stalled[0].Count != 1 {
			t.Errorf("redações paradas = %+v, quer só a do 7º B", m.Stalled)
		}
		if m, _ := f.s.ManagementOverview(ctx, coord); len(m.Classes) != 5 || len(m.Stalled) != 1 || m.Stalled[0].Count != 2 {
			t.Errorf("painel da escola inteira = %+v", m)
		}
	})
}
