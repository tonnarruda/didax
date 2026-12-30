package interventions_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
)

func pending(t *testing.T, f *fixture, who lessonplan.Actor, filter interventions.PendingFilter) *interventions.PendingResult {
	t.Helper()
	r, err := f.svc.Pending(context.Background(), who, filter)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// line resume a resposta: estado, totais, habilidades (com * em quem já teve
// intervenção), turmas e hipóteses.
func line(r *interventions.PendingResult) string {
	skills := func(in []interventions.PendingSkill) string {
		var out []string
		for _, g := range in {
			var who []string
			for _, st := range g.Students {
				mark := ""
				if st.HadIntervention {
					mark = "*"
				}
				who = append(who, st.StudentID+mark)
			}
			out = append(out, g.SkillCode+"="+strings.Join(who, ","))
		}
		return strings.Join(out, " ")
	}
	var cls []string
	for _, c := range r.Classes {
		cls = append(cls, fmt.Sprintf("%s:%d", c.ClassName, c.Students))
	}
	wait := ""
	if r.Waiting > 0 || len(r.AwaitingEvaluation) > 0 {
		wait = fmt.Sprintf(" | espera %d %s", r.Waiting, skills(r.AwaitingEvaluation))
	}
	return fmt.Sprintf("%s %d/%d base %d/%d | %s | %s | hip %s%s", r.State, r.Students, r.InDifficulty, r.Conclusive, r.Enrolled,
		skills(r.Skills), strings.Join(cls, " "), skills(r.Hypotheses), wait)
}

func expect(t *testing.T, step string, r *interventions.PendingResult, want string) {
	t.Helper()
	if got := line(r); got != want {
		t.Fatalf("%s:\n veio %s\n quer %s", step, got, want)
	}
}

// exam grava uma prova corrigida; pontos por aluno, 1 por questão, todas da
// mesma habilidade.
func exam(t *testing.T, f *fixture, id, owner, subject, class, skill string, scores map[string][]float64) {
	t.Helper()
	ctx := context.Background()
	now := f.clock.Now()
	a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: owner, Title: id, Subject: subject, ClassIDs: []string{class},
		Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: "2026-2", CreatedAt: now, UpdatedAt: now}
	for range 2 {
		a.Items = append(a.Items, assessment.AssessmentItem{Prompt: "q", Points: 1, SkillCodes: []string{skill}})
	}
	if err := f.mem.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	for st, pts := range scores {
		sub := &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: owner, AssessmentID: id, ClassID: class,
			StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		var items []correction.ItemScore
		for i, p := range pts {
			items = append(items, correction.ItemScore{ItemIndex: i, Points: p, Max: 1, QuestionID: fmt.Sprintf("q_%s_%d", id, i), SkillCodes: []string{skill}})
		}
		if err := sub.GradeItems(items, "", true, now); err != nil {
			t.Fatal(err)
		}
		if err := f.mem.InsertSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
}

func setStatus(t *testing.T, f *fixture, id string, st intervention.Status) {
	t.Helper()
	if _, err := f.svc.Update(context.Background(), coord, id, interventions.Patch{Status: &st}); err != nil {
		t.Fatal(err)
	}
}

// A vida de uma pendência: aparece, some com a intervenção, volta quando ela
// é cancelada (sem marca). Concluída, espera a nova avaliação; se a correção
// seguinte ainda mostrar dificuldade, volta com a marca.
func TestPendingLifecycle(t *testing.T) {
	f := newFixture(t)
	none := interventions.PendingFilter{}
	const open = "pending 1/1 base 3/5 | EF07CI02=s1 | 7º A:1 | hip EF07CI02=s2"
	r := pending(t, f, coord, none)
	expect(t, "sem intervenção", r, open)
	st := r.Skills[0].Students[0]
	if st.StudentName != "Aluno s1" || st.ClassID != "cls_7a" || st.Subject != "Ciências" || st.Percent != 0 || st.Questions != 6 || st.Assessments != 3 {
		t.Fatalf("aluno = %+v", st)
	}

	// Só o s1: a hipótese do s2 continua à parte.
	it := create(t, f, ana, func(in *interventions.CreateInput) { in.StudentIDs = []string{"s1"} })
	expect(t, "em andamento", pending(t, f, coord, none), "clear 0/1 base 3/5 |  |  | hip EF07CI02=s2")

	setStatus(t, f, it.ID, intervention.StatusCanceled)
	expect(t, "cancelada", pending(t, f, coord, none), open)

	setStatus(t, f, it.ID, intervention.StatusActive)
	setStatus(t, f, it.ID, intervention.StatusDone)
	r = pending(t, f, coord, none)
	expect(t, "concluída, sem avaliação depois", r, "awaiting_evaluation 0/1 base 3/5 |  |  | hip EF07CI02=s2 | espera 1 EF07CI02=s1*")
	if at := r.AwaitingEvaluation[0].Students[0].ClosedAt; at == nil || !at.Equal(f.clock.T) {
		t.Fatalf("conclusão = %v", at)
	}

	// Correção de outra habilidade não mede esta.
	f.clock.T = f.clock.T.Add(time.Hour)
	exam(t, f, "outra", "usr_ana", "Ciências", "cls_7a", "EF07CI09", map[string][]float64{"s1": {0, 0}})
	if r := pending(t, f, coord, none); r.State != interventions.PendingWaiting {
		t.Fatalf("outra habilidade: %s", line(r))
	}
	exam(t, f, "depois", "usr_ana", "Ciências", "cls_7a", "EF07CI02", map[string][]float64{"s1": {0, 0}})
	expect(t, "avaliado de novo e a dificuldade continua", pending(t, f, coord, none),
		"pending 1/1 base 3/5 | EF07CI02=s1* | 7º A:1 | hip EF07CI02=s2")
}

// O número principal conta o aluno uma vez, mesmo com duas habilidades, e as
// listas vêm da maior pendência para a menor.
func TestPendingCountsStudentsOnce(t *testing.T) {
	f := newFixture(t)
	for n := range 2 {
		exam(t, f, fmt.Sprintf("mat%d", n), "usr_beto", "Matemática", "cls_7a", "EF07MA01", map[string][]float64{"s1": {0, 0}, "s3": {0, 0}})
		exam(t, f, fmt.Sprintf("oit%d", n), "usr_caio", "Ciências", "cls_8a", "EF08CI01", map[string][]float64{"s9": {0, 0}})
	}
	expect(t, "direção", pending(t, f, director, interventions.PendingFilter{}),
		"pending 3/3 base 4/5 | EF07MA01=s1,s3 EF07CI02=s1 EF08CI01=s9 | 7º A:2 8º A:1 | hip EF07CI02=s2")
	expect(t, "filtro de disciplina", pending(t, f, director, interventions.PendingFilter{Subject: "Matemática"}),
		"pending 2/2 base 2/5 | EF07MA01=s1,s3 | 7º A:2 | hip ")
	expect(t, "filtro de turma", pending(t, f, director, interventions.PendingFilter{ClassID: "cls_8a"}),
		"pending 1/1 base 1/1 | EF08CI01=s9 | 8º A:1 | hip ")
	// Cobrir uma habilidade não tira o aluno da outra.
	create(t, f, ana, func(in *interventions.CreateInput) { in.StudentIDs = []string{"s1"} })
	expect(t, "s1 coberto só em Ciências", pending(t, f, director, interventions.PendingFilter{ClassID: "cls_7a"}),
		"pending 2/2 base 3/4 | EF07MA01=s1,s3 | 7º A:2 | hip EF07CI02=s2")
}

// F02-7: o alcance de cada perfil.
func TestPendingScope(t *testing.T) {
	f := newFixture(t)
	for n := range 2 {
		exam(t, f, fmt.Sprintf("oit%d", n), "usr_caio", "Ciências", "cls_8a", "EF08CI01", map[string][]float64{"s9": {0, 0}})
	}
	only8 := coord
	only8.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_8a": true}}
	both := "pending 2/2 base 4/5 | EF07CI02=s1 EF08CI01=s9 | 7º A:1 8º A:1 | hip EF07CI02=s2"
	eighth := "pending 1/1 base 1/1 | EF08CI01=s9 | 8º A:1 | hip "
	for _, c := range []struct {
		name   string
		who    lessonplan.Actor
		want   string
		create bool
	}{
		{"Ana: Ciências na 7º A", ana, "pending 1/1 base 3/4 | EF07CI02=s1 | 7º A:1 | hip EF07CI02=s2", true},
		{"Beto: só Matemática, sem prova", beto, "insufficient_data 0/0 base 0/4 |  |  | hip ", true},
		{"Caio: 8º A", caio, eighth, true},
		{"coordenação da escola", coord, both, true},
		{"coordenação só da 8º A", only8, eighth, true},
		{"direção", director, both, false},
	} {
		r := pending(t, f, c.who, interventions.PendingFilter{})
		expect(t, c.name, r, c.want)
		if r.CanCreate != c.create {
			t.Errorf("%s: can_create = %v", c.name, r.CanCreate)
		}
	}
	// Intervenção de outro professor da turma também é acompanhamento.
	create(t, f, coord, func(in *interventions.CreateInput) {
		in.Subject, in.ResponsibleID, in.StudentIDs = "Ciências", "usr_beto", []string{"s1"}
	})
	expect(t, "Ana, com intervenção conduzida pelo Beto", pending(t, f, ana, interventions.PendingFilter{}),
		"clear 0/1 base 3/4 |  |  | hip EF07CI02=s2")

	ctx := context.Background()
	for name, who := range map[string]lessonplan.Actor{"administração": admin, "aluno": actor("s1", lessonplan.RoleStudent),
		"responsável": actor("usr_mae", lessonplan.RoleGuardian)} {
		if _, err := f.svc.Pending(ctx, who, interventions.PendingFilter{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s: quer forbidden, veio %v", name, err)
		}
	}
	for name, who := range map[string]lessonplan.Actor{"professor de outra turma": caio, "coordenação de outra turma": only8} {
		if _, err := f.svc.Pending(ctx, who, interventions.PendingFilter{ClassID: "cls_7a"}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("%s: quer not_found, veio %v", name, err)
		}
	}
	other := director
	other.TenantID = "sch_b"
	expect(t, "outra escola", pending(t, f, other, interventions.PendingFilter{}), "insufficient_data 0/0 base 0/0 |  |  | hip ")
}

// Falta de evidência não é boa notícia: uma prova só não conclui nada.
func TestPendingInsufficientIsNotClear(t *testing.T) {
	f := newFixture(t)
	exam(t, f, "oit", "usr_caio", "Ciências", "cls_8a", "EF08CI01", map[string][]float64{"s9": {0, 0}})
	expect(t, "uma prova só", pending(t, f, caio, interventions.PendingFilter{}), "insufficient_data 0/0 base 0/1 |  |  | hip ")
	// Com evidência e tudo certo, aí sim.
	exam(t, f, "oit2", "usr_caio", "Ciências", "cls_8a", "EF08CI02", map[string][]float64{"s9": {1, 1}})
	exam(t, f, "oit3", "usr_caio", "Ciências", "cls_8a", "EF08CI02", map[string][]float64{"s9": {1, 1}})
	expect(t, "adequado em outra", pending(t, f, caio, interventions.PendingFilter{}), "clear 0/0 base 1/1 |  |  | hip ")
}

// Fora da lista e da base: anonimizado, quem saiu da turma e turma encerrada.
func TestPendingOnlyCurrentStudents(t *testing.T) {
	ctx := context.Background()
	const gone = "clear 0/0 base 2/4 |  |  | hip EF07CI02=s2"
	t.Run("anonimizado", func(t *testing.T) {
		f := newFixture(t)
		st, err := f.mem.FindStudent(ctx, tenant, "s1")
		if err != nil {
			t.Fatal(err)
		}
		st.Name = "Aluno removido 7F3A"
		if err := f.mem.UpdateStudent(ctx, st); err != nil {
			t.Fatal(err)
		}
		expect(t, "anonimizado", pending(t, f, director, interventions.PendingFilter{}), gone)
	})
	t.Run("saiu da turma", func(t *testing.T) {
		f := newFixture(t)
		list, err := f.mem.ListEnrollmentsByStudent(ctx, tenant, "s1")
		if err != nil || len(list) != 1 {
			t.Fatalf("matrículas = %d, %v", len(list), err)
		}
		if err := list[0].End(student.ReasonTransferred, "usr_dir", f.clock.Now()); err != nil {
			t.Fatal(err)
		}
		if err := f.mem.UpdateEnrollment(ctx, list[0]); err != nil {
			t.Fatal(err)
		}
		expect(t, "saiu", pending(t, f, director, interventions.PendingFilter{}), gone)
	})
	t.Run("turma encerrada", func(t *testing.T) {
		f := newFixture(t)
		c, err := f.mem.FindClassByID(ctx, tenant, "cls_7a")
		if err != nil {
			t.Fatal(err)
		}
		if err := c.SetStatus(classroom.StatusEnded, f.clock.Now()); err != nil {
			t.Fatal(err)
		}
		if err := f.mem.UpdateClass(ctx, c); err != nil {
			t.Fatal(err)
		}
		// Mesmo pedida pelo nome.
		expect(t, "encerrada", pending(t, f, director, interventions.PendingFilter{ClassID: "cls_7a"}), "insufficient_data 0/0 base 0/0 |  |  | hip ")
	})
}
