package analytics

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// O mesmo indicador, com o mesmo recorte, vale o mesmo em toda tela e no PDF
// (PRD de acessos, F04-4). Cada tela tem a própria montagem: a inicial e
// Relatórios partem de Compute, a Gestão e o PDF executivo de Management, e o
// Diagnóstico de Diagnose e Attention. Se uma delas passar a contar diferente,
// este teste falha.

// wholeSchoolCoord é a coordenação que vê a escola inteira, como a direção.
var wholeSchoolCoord = lessonplan.Actor{UserID: "usr_coord", Name: "Coord.", Role: lessonplan.RoleCoordinator, TenantID: tenant}

func summaryValue(t *testing.T, items []SummaryItem, label string) string {
	t.Helper()
	for _, it := range items {
		if it.Label == label {
			return it.Value
		}
	}
	t.Fatalf("o resumo não tem %q: %+v", label, items)
	return ""
}

func TestSameGradeIndicatorsOnEveryScreen(t *testing.T) {
	svc, _ := newManagementFixture(t)
	ctx := context.Background()
	type cut struct {
		actor    lessonplan.Actor
		period   string
		minGrade float64
	}
	var cuts []cut
	for _, actor := range []lessonplan.Actor{wholeSchoolCoord, director} {
		for _, period := range []string{"2026-1", "2026-2"} {
			// 5 e 10 caem em cima das notas do fixture: pegam quem trocar
			// "abaixo de" por "até" ou usar outro corte.
			for _, min := range []float64{5, 6, 10} {
				cuts = append(cuts, cut{actor, period, min})
			}
		}
	}
	for _, c := range cuts {
		actor, period := c.actor, c.period
		t.Run(fmt.Sprintf("%s %s corte %g", actor.Role, period, c.minGrade), func(t *testing.T) {
			tm := term.Default(tenant, 2026)
			tm.MinGrade = c.minGrade
			if err := svc.classes.(ports.TermRepository).UpsertTerm(ctx, tm); err != nil {
				t.Fatal(err)
			}
			home, err := svc.Compute(ctx, actor, Query{Period: period})
			if err != nil {
				t.Fatal(err)
			}
			if home.Overview.Students == 0 {
				t.Fatal("o recorte precisa ter notas para a comparação valer")
			}
			mg := management(t, svc, actor, period)
			pdf := BuildExecutive(mg).Summary

			if g, w := mg.Summary.Attention, home.Overview.Attention; g != w {
				t.Errorf("abaixo da média: gestão %d, tela inicial %d", g, w)
			}
			if g, w := len(home.Attention), home.Overview.Attention; g != w {
				t.Errorf("abaixo da média: a lista tem %d alunos, o cartão diz %d", g, w)
			}
			if g, w := mg.Summary.Students, home.Overview.Students; g != w {
				t.Errorf("alunos com nota: gestão %d, tela inicial %d", g, w)
			}
			if g, w := fmtScore(mg.Summary.Average), fmtScore(home.Overview.Average); g != w {
				t.Errorf("média: gestão %s, tela inicial %s", g, w)
			}
			if g, w := mg.Summary.Assessments, home.Overview.Assessments; g != w {
				t.Errorf("avaliações: gestão %d, tela inicial %d", g, w)
			}
			if g, w := summaryValue(t, pdf, LabelBelowMin), fmt.Sprintf("%d de %d", home.Overview.Attention, home.Overview.Students); g != w {
				t.Errorf("abaixo da média: PDF %q, tela inicial %q", g, w)
			}
			if g, w := summaryValue(t, pdf, "Média · "+mg.Period.Name), fmtScore(home.Overview.Average); g != w {
				t.Errorf("média: PDF %s, tela inicial %s", g, w)
			}

			rep, err := svc.Report(ctx, actor, ReportClass, Query{Period: period})
			if err != nil {
				t.Fatal(err)
			}
			if g, w := summaryValue(t, rep.Summary, LabelBelowMin), fmt.Sprint(home.Overview.Attention); g != w {
				t.Errorf("abaixo da média: relatório %s, tela inicial %s", g, w)
			}
			if g, w := summaryValue(t, rep.Summary, "Média"), fmtScore(home.Overview.Average); g != w {
				t.Errorf("média: relatório %s, tela inicial %s", g, w)
			}
		})
	}
}

// Habilidades: a Gestão lê o ano todo, então a comparação é com o Diagnóstico
// do ano todo.
func TestSameSkillIndicatorsOnEveryScreen(t *testing.T) {
	svc, _ := newManagementFixture(t)
	ctx := context.Background()
	year := DiagnosisQuery{Period: "2026"}
	for _, actor := range []lessonplan.Actor{wholeSchoolCoord, director} {
		t.Run(string(actor.Role), func(t *testing.T) {
			mg := management(t, svc, actor, "2026-2")
			dg, err := svc.Diagnose(ctx, actor, year)
			if err != nil {
				t.Fatal(err)
			}
			at, err := svc.Attention(ctx, actor, AttentionQuery{DiagnosisQuery: year})
			if err != nil {
				t.Fatal(err)
			}
			inDifficulty := map[string]int{}
			for _, g := range at.Groups {
				inDifficulty[g.SkillCode] = g.Difficulty
			}
			status := map[string]SkillDiagnosis{}
			for _, sk := range dg.Skills {
				status[sk.SkillCode] = sk
			}
			if len(mg.CriticalSkills) == 0 || len(mg.HypothesisSkills) == 0 {
				t.Fatal("o recorte precisa ter dificuldade e hipótese para a comparação valer")
			}
			check := func(cs CriticalSkill, want diagnosis.Status) {
				d, ok := status[cs.SkillCode]
				if !ok || d.Status != want || d.Percent != cs.Percent {
					t.Errorf("%s: gestão %s %.1f%%, diagnóstico %s %.1f%%", cs.SkillCode, want, cs.Percent, d.Status, d.Percent)
				}
				if g, w := cs.StudentsInDifficulty, inDifficulty[cs.SkillCode]; g != w {
					t.Errorf("%s: alunos em dificuldade: gestão %d, diagnóstico %d", cs.SkillCode, g, w)
				}
			}
			for _, cs := range mg.CriticalSkills {
				check(cs, diagnosis.StatusDifficulty)
			}
			for _, cs := range mg.HypothesisSkills {
				check(cs, diagnosis.StatusHypothesis)
			}
			if g, w := summaryValue(t, BuildExecutive(mg).Summary, "Habilidades em dificuldade"), fmt.Sprint(mg.Summary.CriticalSkills); g != w {
				t.Errorf("habilidades em dificuldade: PDF %s, gestão %s", g, w)
			}
		})
	}
}

// Base e amostra pequena (F04-3 e F04-5): a turma 8º A tem 2 alunos com nota e
// leva a marca na tela e no PDF; a 7º A tem 5, o corte, e não leva.
func TestBaseAndSmallSampleOnReportAndPDF(t *testing.T) {
	svc, _ := newManagementFixture(t)
	ctx := context.Background()
	rep, err := svc.Report(ctx, director, ReportClass, Query{Period: "2026-2"})
	if err != nil {
		t.Fatal(err)
	}
	marks := map[string]bool{}
	for _, r := range rep.Rows {
		marks[r.Key] = r.SmallSample
	}
	if !marks["cls_8a"] || marks["cls_7a"] || marks["cls_7b"] {
		t.Fatalf("marcas: %v", marks)
	}
	if rep.SmallSample != SmallSample || rep.Summary[0].Base != "12 alunos com nota" || rep.Summary[0].SmallSample {
		t.Fatalf("resumo: %+v", rep.Summary[0])
	}
	drawn := strings.Join(RenderReportPDF(rep).Drawn(), " ")
	for _, s := range []string{"8º A *", "(12 alunos com nota)", "Amostra pequena (* no PDF) = menos de 5"} {
		if !strings.Contains(drawn, s) {
			t.Errorf("%q fora do PDF", s)
		}
	}
	if n := strings.Count(drawn, "º A *") + strings.Count(drawn, "º B *"); n != 1 {
		t.Errorf("%d linhas marcadas no PDF, quer 1", n)
	}
	// Só a turma pequena: o resumo também leva a marca.
	one, err := svc.Report(ctx, director, ReportClass, Query{Period: "2026-2", ClassID: "cls_8a"})
	if err != nil {
		t.Fatal(err)
	}
	if !one.Summary[0].SmallSample || !strings.Contains(strings.Join(RenderReportPDF(one).Drawn(), " "), "(2 alunos com nota, amostra pequena)") {
		t.Errorf("resumo da turma pequena: %+v", one.Summary[0])
	}
}
