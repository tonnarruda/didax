package literacy

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func publishOne(t *testing.T, f *flow, studentID string) {
	t.Helper()
	ctx := context.Background()
	f.submit(t, studentID)
	f.drain(t)
	pending, err := f.s.PendingReviews(ctx, prof)
	if err != nil || len(pending) == 0 {
		t.Fatalf("pendentes = %v %v", pending, err)
	}
	if _, err := f.s.PublishResult(ctx, prof, pending[0].Result.ID); err != nil {
		t.Fatal(err)
	}
}

// IP-01..03: perfil a partir das correções publicadas; indicadores da turma
// contam quem participou sem tratar ausência como baixo desempenho.
func TestStudentProfileAndClassIndicators(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	publishOne(t, f, "al1")

	p, err := f.s.StudentProfile(ctx, prof, "al1")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ana" || len(p.Writing) != 1 || len(p.Criteria) == 0 || p.WritingLevel == "" || p.Writing[0].Title == "" {
		t.Fatalf("perfil = %+v", p)
	}
	if _, err := f.s.StudentProfile(ctx, student("al1"), "al1"); err != nil {
		t.Fatalf("aluno vê a própria evolução = %v", err)
	}
	if _, err := f.s.StudentProfile(ctx, student("al2"), "al1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro aluno vê = %v", err)
	}
	empty, err := f.s.StudentProfile(ctx, prof, "al2")
	if err != nil || len(empty.Writing) != 0 || len(empty.NeedsAttention()) != 0 {
		t.Fatalf("aluno sem correção = %+v %v", empty, err)
	}

	ind, err := f.s.ClassIndicators(ctx, prof, "cls_5a")
	if err != nil {
		t.Fatal(err)
	}
	if ind.Students != 2 || ind.Participating != 1 || len(ind.Criteria) == 0 || len(ind.Monthly) != 1 || ind.Monthly[0].Productions != 1 {
		t.Fatalf("indicadores = %+v", ind)
	}
	if _, err := f.s.ClassIndicators(ctx, prof2, "cls_5a"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("professor de outra turma = %v", err)
	}
	if _, err := f.s.ClassIndicators(ctx, student("al1"), "cls_5a"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno vê a turma = %v", err)
	}
	if _, err := f.s.ClassIndicators(ctx, coord, "cls_5a"); err != nil {
		t.Fatalf("coordenação vê a turma = %v", err)
	}

	over, err := f.s.SchoolOverview(ctx, coord)
	if err != nil || len(over) != 5 {
		t.Fatalf("visão da escola = %d %v", len(over), err)
	}
	mine, _ := f.s.SchoolOverview(ctx, prof2)
	if len(mine) != 1 || mine[0].ClassID != "cls_7b" {
		t.Fatalf("professor vê só as turmas dele = %+v", mine)
	}
}

// IP-04..06: intervenção só existe quando o professor aceita (RN-019);
// situação muda com registro; encerrada não reabre.
func TestInterventions(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	rec := lit.Recommendation{Competency: "coesao", Skill: "Usar conectivos", Activity: "Reescrever parágrafo com conectivos", Goal: "3 conectivos"}

	if _, err := f.s.CreateIntervention(ctx, student("al1"), []string{"al1"}, "manual", rec); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno cria = %v", err)
	}
	if _, err := f.s.CreateIntervention(ctx, prof2, []string{"al1"}, "", rec); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("professor de outra turma cria = %v", err)
	}
	if _, err := f.s.CreateIntervention(ctx, prof, []string{"al1"}, "", lit.Recommendation{Skill: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem atividade = %v", err)
	}
	i, err := f.s.CreateIntervention(ctx, prof, []string{"al1"}, "", rec)
	if err != nil {
		t.Fatal(err)
	}
	if i.Origin != "recomendacao" || i.ClassID != "cls_5a" || i.Status != lit.InterventionPlanned {
		t.Fatalf("intervenção = %+v", i)
	}
	if i, err = f.s.UpdateIntervention(ctx, prof, i.ID, lit.InterventionDone, "aluno usou 4 conectivos"); err != nil || len(i.History) != 2 {
		t.Fatalf("concluir = %+v %v", i, err)
	}
	if _, err := f.s.UpdateIntervention(ctx, prof, i.ID, lit.InterventionOngoing, ""); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reabrir = %v", err)
	}
	list, names, err := f.s.ClassInterventions(ctx, prof, "cls_5a")
	if err != nil || len(list) != 1 || names["al1"] != "Ana" {
		t.Fatalf("intervenções da turma = %d %v", len(list), err)
	}
	p, _ := f.s.StudentProfile(ctx, prof, "al1")
	if len(p.Interventions) != 1 {
		t.Fatalf("perfil sem a intervenção = %+v", p.Interventions)
	}

	// Grupo: alunos da mesma turma com a mesma dificuldade.
	g, err := f.s.CreateIntervention(ctx, prof, []string{"al1", "al2"}, "manual", rec)
	if err != nil || g.ClassID != "cls_5a" || len(g.StudentIDs) != 2 {
		t.Fatalf("grupo = %+v %v", g, err)
	}
	if _, err := f.s.CreateIntervention(ctx, prof, []string{"al1", "al6"}, "manual", rec); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("grupo de turmas diferentes = %v", err)
	}
	if p, _ := f.s.StudentProfile(ctx, prof, "al2"); len(p.Interventions) != 1 {
		t.Fatalf("a intervenção do grupo não aparece no perfil do Beto: %+v", p.Interventions)
	}
	// Lista geral: o professor vê as das turmas dele; a gestão, todas; o outro professor, nenhuma.
	all, err := f.s.Interventions(ctx, prof, "")
	if err != nil || len(all) != 2 || all[0].ClassName != "5º A" {
		t.Fatalf("lista do professor = %+v %v", all, err)
	}
	if open, _ := f.s.Interventions(ctx, prof, lit.InterventionPlanned); len(open) != 1 || open[0].StudentNames[1] != "Beto" {
		t.Fatalf("lista filtrada = %+v", open)
	}
	if list, _ := f.s.Interventions(ctx, coord, ""); len(list) != 2 {
		t.Fatalf("lista da gestão = %d", len(list))
	}
	if list, _ := f.s.Interventions(ctx, prof2, ""); len(list) != 0 {
		t.Fatalf("lista de outro professor = %d", len(list))
	}
	if v, err := f.s.GetIntervention(ctx, prof, g.ID); err != nil || v.ClassName != "5º A" || len(v.StudentNames) != 2 || v.StudentNames[0] != "Ana" {
		t.Fatalf("intervenção = %+v %v", v, err)
	}
	if _, err := f.s.GetIntervention(ctx, prof2, g.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor abre a intervenção = %v", err)
	}
	if _, err := f.s.GetIntervention(ctx, coord, g.ID); err != nil {
		t.Fatalf("gestão abre a intervenção = %v", err)
	}
}
