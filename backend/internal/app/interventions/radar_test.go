package interventions_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func investigate(t *testing.T, f *fixture, itv, student string, c diagnosis.Conclusion) {
	t.Helper()
	at := f.clock.T
	x := &investigation.Investigation{ID: "inv_" + itv + student, TenantID: tenant, ClassID: "cls_7a", StudentID: student, Subject: "Ciências",
		SkillCode: "EF07CI02", InterventionID: itv, Status: investigation.StatusDone, Conclusion: c, Version: 1, CreatedAt: at, UpdatedAt: at, FinishedAt: &at}
	if err := f.mem.InsertInvestigation(context.Background(), x); err != nil {
		t.Fatal(err)
	}
}

// 3.6: a investigação ligada à intervenção entra no antes e depois, também no
// resultado congelado; a que não está ligada não entra.
func TestInvestigationIsAReassessment(t *testing.T) {
	f := newFixture(t)
	f.svc.WithInvestigations(f.mem)
	ctx := context.Background()
	it := create(t, f, ana, nil)
	outcomes := func() map[string]diagnosis.Outcome {
		d, err := f.svc.Get(ctx, ana, it.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]diagnosis.Outcome{}
		for _, ch := range d.Comparison.Changes {
			out[ch.StudentID] = ch.Outcome
		}
		return out
	}
	f.clock.T = f.clock.T.Add(48 * time.Hour)
	investigate(t, f, "", "s2", diagnosis.ConclusionNotConfirmed)
	if got := outcomes(); got["s1"] != diagnosis.OutcomeNoEvidence || got["s2"] != diagnosis.OutcomeNoEvidence {
		t.Fatalf("sem reavaliação = %v", got)
	}
	investigate(t, f, it.ID, "s1", diagnosis.ConclusionNotConfirmed)
	investigate(t, f, it.ID, "s2", diagnosis.ConclusionNotConfirmed)
	// s1 partiu de dificuldade: melhora um degrau. s2, de hipótese: alcança.
	want := map[string]diagnosis.Outcome{"s1": diagnosis.OutcomeImproving, "s2": diagnosis.OutcomeReached}
	if got := outcomes(); got["s1"] != want["s1"] || got["s2"] != want["s2"] {
		t.Fatalf("com reavaliação = %v", got)
	}
	st := intervention.StatusDone
	d, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Status: &st})
	if err != nil || !d.Frozen {
		t.Fatalf("concluir = %+v, %v", d, err)
	}
	if got := outcomes(); got["s1"] != want["s1"] || got["s2"] != want["s2"] {
		t.Fatalf("congelada = %v", got)
	}
}

// F-06 (8.6): a soma das situações é o total de pares, "sem evidência" nunca
// vira melhora, e a parada é a que passou de 21 dias sem movimento.
func TestEffectSection(t *testing.T) {
	r := &interventions.EffectResult{Done: 1, Counts: interventions.EffectCounts{Total: 3, Reached: 2, Insufficient: 1},
		Classes: []interventions.EffectGroup{{Label: "6º A", Counts: interventions.EffectCounts{Total: 3, Reached: 2, Insufficient: 1}}}}
	x := r.Section()
	if len(x.Rows) != 2 || strings.Join(x.Rows[1], "|") != "Total|2|0|0|0|1" || len(x.Columns) != len(x.Rows[0]) {
		t.Fatalf("seção = %+v", x)
	}
	drawn := strings.Join(analytics.RenderExecutivePDF(&analytics.ManagementResult{}, x).Drawn(), "\n")
	for _, want := range []string{"Efeito das intervenções", "6º A", "não prova o motivo"} {
		if !strings.Contains(drawn, want) {
			t.Fatalf("%q fora do PDF", want)
		}
	}
	if x := (&interventions.EffectResult{}).Section(); len(x.Rows) != 0 {
		t.Fatal("sem concluída não há tabela")
	}
}

func TestEffectAddsUp(t *testing.T) {
	f := newFixture(t)
	f.svc.WithInvestigations(f.mem)
	ctx := context.Background()
	finished := create(t, f, ana, nil)
	f.clock.T = f.clock.T.Add(time.Hour)
	investigate(t, f, finished.ID, "s2", diagnosis.ConclusionNotConfirmed)
	st := intervention.StatusDone
	if _, err := f.svc.Update(ctx, ana, finished.ID, interventions.Patch{Status: &st}); err != nil {
		t.Fatal(err)
	}
	create(t, f, ana, nil)
	effect := func(who lessonplan.Actor, q interventions.EffectFilter) *interventions.EffectResult {
		t.Helper()
		e, err := f.svc.Effect(ctx, who, q)
		if err != nil {
			t.Fatal(err)
		}
		c := e.Counts
		if c.Reached+c.Improved+c.Unchanged+c.Worse+c.Insufficient != c.Total || c.Total != len(e.Pairs) {
			t.Fatalf("a soma não fecha: %+v com %d pares", c, len(e.Pairs))
		}
		for _, groups := range [][]interventions.EffectGroup{e.Classes, e.Subjects, e.Skills} {
			sum := 0
			for _, g := range groups {
				sum += g.Counts.Total
			}
			if sum != c.Total {
				t.Fatalf("a quebra soma %d de %d", sum, c.Total)
			}
		}
		if len(e.Interventions) != e.Active+e.Done {
			t.Fatalf("lista com %d intervenções, cartões %d + %d", len(e.Interventions), e.Active, e.Done)
		}
		return e
	}
	e := effect(director, interventions.EffectFilter{})
	if e.Active != 1 || e.Stalled != 0 || e.Done != 1 || e.Counts.Total != 2 || e.Counts.Reached != 1 || e.Counts.Insufficient != 1 {
		t.Fatalf("efeito = %+v", e)
	}
	if e := effect(director, interventions.EffectFilter{Period: "2026-1"}); e.Done != 0 || e.Active != 1 {
		t.Fatalf("outro período = %+v", e)
	}
	if e := effect(caio, interventions.EffectFilter{}); e.Active+e.Done != 0 {
		t.Fatalf("professor de outra turma vê %+v", e)
	}
	f.clock.T = f.clock.T.Add(21 * 24 * time.Hour)
	if e := effect(director, interventions.EffectFilter{}); e.Stalled != 0 {
		t.Fatal("21 dias exatos ainda não é parada")
	}
	f.clock.T = f.clock.T.Add(time.Minute)
	if e := effect(director, interventions.EffectFilter{}); e.Stalled != 1 || e.Active != 1 {
		t.Fatalf("parada = %+v", e)
	}
}

// 4.1 e 4.2: a sugestão não vale nada até salvar; o destino dela fica gravado.
func TestSuggestionDestiny(t *testing.T) {
	f := newFixture(t)
	f.svc.WithSuggestions(f.mem, &ai.Fake{})
	ctx := context.Background()
	base := interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}
	ask := func() *intervention.Suggestion {
		s, err := f.svc.Suggest(ctx, ana, base, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	decision := func(id string) intervention.Decision {
		s, err := f.mem.FindSuggestion(ctx, tenant, id)
		if err != nil {
			t.Fatal(err)
		}
		return s.Decision
	}
	s1 := ask()
	if list, _ := f.svc.List(ctx, ana, interventions.Filter{}); len(list) != 0 || decision(s1.ID) != intervention.DecisionPending {
		t.Fatal("a sugestão sozinha criou algo")
	}
	plan := s1.Plan
	it := create(t, f, ana, func(in *interventions.CreateInput) { in.Plan, in.SuggestionID = &plan, s1.ID })
	if decision(s1.ID) != intervention.DecisionAccepted || it.SuggestionID != s1.ID || !it.Plan.Equal(&plan) {
		t.Fatalf("aceita = %s, %+v", decision(s1.ID), it)
	}
	s2 := ask()
	edited := s2.Plan
	edited.Objective = "Outro objetivo"
	if _, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Plan: &edited, SuggestionID: s2.ID}); err != nil || decision(s2.ID) != intervention.DecisionEdited {
		t.Fatalf("editada = %s, %v", decision(s2.ID), err)
	}
	s3 := ask()
	if err := f.svc.Discard(ctx, beto, s3.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor decidiu: %v", err)
	}
	if err := f.svc.Discard(ctx, ana, s3.ID); err != nil || decision(s3.ID) != intervention.DecisionDiscarded {
		t.Fatalf("descartada = %s, %v", decision(s3.ID), err)
	}
	if _, err := f.svc.Suggest(ctx, director, base, nil); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("direção pediu sugestão: %v", err)
	}
}
