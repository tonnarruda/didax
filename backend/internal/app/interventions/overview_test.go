package interventions_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func overview(t *testing.T, f *fixture, who lessonplan.Actor, q interventions.OverviewFilter) *interventions.Overview {
	t.Helper()
	o, err := f.svc.Overview(context.Background(), who, q)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// Os números da Visão geral são os de Pending e Effect no mesmo período, e as
// listas somam o mesmo que os cartões.
func TestOverview(t *testing.T) {
	f := newFixture(t)
	// Oito dias depois das provas de Ciências, duas de Matemática.
	f.clock.T = f.clock.T.Add(8 * 24 * time.Hour)
	for n := range 2 {
		exam(t, f, fmt.Sprintf("mat%d", n), "usr_beto", "Matemática", "cls_7a", "EF07MA01", map[string][]float64{"s1": {0, 0}, "s3": {0, 0}})
	}
	o := overview(t, f, director, interventions.OverviewFilter{})
	if o.CurrentPeriod != "2026-2" || o.Period.ID != "2026-2" || o.Pending.Period.ID != "2026-2" || o.Effect.Period.ID != "2026-2" {
		t.Fatalf("período = %v, %v, %v", o.Period, o.Pending.Period, o.Effect.Period)
	}
	// s1 já tinha dificuldade em Ciências; só o s3 é novo.
	if o.NewThisWeek != 1 || o.Pending.InDifficulty != 2 || o.Pending.Students != 2 {
		t.Fatalf("novos %d, com dificuldade %d, sem intervenção %d", o.NewThisWeek, o.Pending.InDifficulty, o.Pending.Students)
	}
	if len(o.Actions) != 2 || o.Actions[0].SkillCode != "EF07MA01" || o.Actions[0].Severe != 2 || o.Actions[0].Enrolled != 4 || o.Actions[1].Subject != "Ciências" {
		t.Fatalf("ações = %+v", o.Actions)
	}
	if s := o.Skills[0]; s.SkillCode != "EF07MA01" || s.Students != 2 || s.Evaluated != 2 || s.Enrolled != 4 {
		t.Fatalf("habilidade = %+v", s)
	}
	// A 8º A só tem Ciências, sem prova; a 7º A está medida nas duas.
	if len(o.Gaps) != 1 || o.Gaps[0].ClassID != "cls_8a" || o.Gaps[0].Kind != analytics.GapNoAssessment {
		t.Fatalf("gargalos = %+v", o.Gaps)
	}

	create(t, f, ana, nil) // s1 e s2 em Ciências
	o = overview(t, f, director, interventions.OverviewFilter{})
	if o.Effect.StudentsActive != 2 || o.Effect.ClassesActive != 1 || len(o.Actions) != 1 || len(o.Skills) != 2 {
		t.Fatalf("com intervenção: %+v, %d ações, %d habilidades", o.Effect, len(o.Actions), len(o.Skills))
	}

	// Outro período: nada do segundo bimestre aparece, e as turmas viram gargalo.
	o = overview(t, f, director, interventions.OverviewFilter{Period: "2026-1"})
	if o.Pending.InDifficulty != 0 || o.NewThisWeek != 0 || len(o.Skills) != 0 || len(o.Gaps) != 3 {
		t.Fatalf("1º bimestre: %+v, gargalos %+v", o.Pending, o.Gaps)
	}
	// O professor só vê a disciplina dele, e a administração não vê aluno.
	if o := overview(t, f, beto, interventions.OverviewFilter{}); len(o.Actions) != 1 || o.Actions[0].Subject != "Matemática" || len(o.Gaps) != 0 {
		t.Fatalf("Beto: %+v, %+v", o.Actions, o.Gaps)
	}
	if o := overview(t, f, director, interventions.OverviewFilter{Subject: "Matemática"}); len(o.Actions) != 1 || len(o.Skills) != 1 || o.Effect.Active != 0 {
		t.Fatalf("filtro: %+v", o)
	}
	if _, err := f.svc.Overview(context.Background(), admin, interventions.OverviewFilter{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("administração: %v", err)
	}
}

// Uma prova só não fecha diagnóstico: vira gargalo com o motivo certo.
func TestOverviewGapReasons(t *testing.T) {
	f := newFixture(t)
	exam(t, f, "mat", "usr_beto", "Matemática", "cls_7a", "EF07MA01", map[string][]float64{"s1": {0, 0}})
	exam(t, f, "semcorrecao", "usr_caio", "Ciências", "cls_8a", "EF08CI01", nil)
	got := map[string]analytics.GapKind{}
	for _, g := range overview(t, f, director, interventions.OverviewFilter{}).Gaps {
		got[g.ClassID+g.Subject] = g.Kind
	}
	if len(got) != 2 || got["cls_7aMatemática"] != analytics.GapInsufficient || got["cls_8aCiências"] != analytics.GapNoSkillData {
		t.Fatalf("gargalos = %v", got)
	}
}

// A evolução traz todos os períodos, e período sem nota é nulo, nunca zero.
func TestClassHistory(t *testing.T) {
	f := newFixture(t)
	diag := analytics.New(f.mem, f.mem, f.mem, terms.New(f.mem, f.mem, f.clock)).WithClock(f.clock.Now)
	h, err := diag.ClassHistory(context.Background(), director, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Classes) != 2 || h.Classes[0].ClassName != "7º A" || len(h.Classes[0].Points) != len(h.Periods) {
		t.Fatalf("turmas = %+v", h.Classes)
	}
	pt := h.Classes[0].Points
	if pt[0].Average != nil || pt[1].Average == nil || *pt[1].Average != 5 || pt[1].Students != 3 || h.Classes[1].Points[1].Average != nil {
		t.Fatalf("pontos = %+v", pt)
	}
	if o := h.Overall; len(o) != len(h.Periods) || o[0].Average != nil || o[1].Average == nil || *o[1].Average != 5 {
		t.Fatalf("geral = %+v", o)
	}
	for i, p := range h.Periods {
		if p.Future != (i > 1) {
			t.Fatalf("período %d futuro = %v", i, p.Future)
		}
	}
	if h, err = diag.ClassHistory(context.Background(), beto, "", ""); err != nil || h.Classes[0].Points[1].Average != nil {
		t.Fatalf("Beto vê a nota de Ciências: %+v, %v", h, err)
	}
}

// O diagnóstico por aluno conta cada um num nível só, e a lista completa só
// vem a pedido.
func TestAttentionRoster(t *testing.T) {
	f := newFixture(t)
	f.clock.T = f.clock.T.Add(8 * 24 * time.Hour)
	exam(t, f, "mat", "usr_beto", "Matemática", "cls_7a", "EF07MA01", map[string][]float64{"s1": {0, 0}, "s4": {0, 0}})
	diag := analytics.New(f.mem, f.mem, f.mem, terms.New(f.mem, f.mem, f.clock)).WithClock(f.clock.Now).WithSkillFacts(f.mem)
	ask := func(roster bool) *analytics.AttentionResult {
		r, err := diag.Attention(context.Background(), director, analytics.AttentionQuery{Roster: roster})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := ask(false); r.Roster != nil {
		t.Fatalf("lista sem pedir: %+v", r.Roster)
	}
	r := ask(true)
	got := ""
	for _, st := range r.Roster {
		got += fmt.Sprintf("%s=%s ", st.StudentID, st.Level)
	}
	if got != "s1=critical s2=hypothesis s3=adequate s4=insufficient " {
		t.Fatalf("níveis = %s", got)
	}
	// As provas de Ciências têm oito dias: ninguém é novo. Uma prova só de
	// Matemática não sinaliza ninguém.
	if r.NewThisWeek != 0 || r.Groups[0].Evaluated != 3 {
		t.Fatalf("novos %d, avaliados %d", r.NewThisWeek, r.Groups[0].Evaluated)
	}
	exam(t, f, "mat2", "usr_beto", "Matemática", "cls_7a", "EF07MA01", map[string][]float64{"s1": {0, 0}, "s4": {0, 0}})
	if r := ask(true); r.NewThisWeek != 1 {
		t.Fatalf("s4 é o novo: %d", r.NewThisWeek)
	}
}
