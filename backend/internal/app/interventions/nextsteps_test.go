package interventions_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func nextSteps(t *testing.T, ctx context.Context, f *fixture, who lessonplan.Actor) *interventions.NextStepsResult {
	t.Helper()
	r, err := f.svc.NextSteps(ctx, who)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// stepLine resume a resposta: uma linha por turma e disciplina, com o passo,
// os números dele, as outras pendências e as adiadas.
func stepLine(r *interventions.NextStepsResult) string {
	one := func(s interventions.Step) string {
		out := string(s.Kind)
		switch s.Kind {
		case nextstep.Correct:
			out += fmt.Sprintf("(%d", s.Ungraded)
			for _, a := range s.Assessments {
				out += fmt.Sprintf(" %s:%d", a.ID, a.Ungraded)
			}
			out += ")"
		case nextstep.Assess:
			for _, a := range s.Assessments {
				out += " " + a.ID
			}
		case nextstep.Intervene:
			out += fmt.Sprintf("(%s:%d de %d", s.Skill.SkillCode, len(s.Skill.Students), s.StudentsTotal)
			for _, o := range s.OtherSkills {
				out += fmt.Sprintf(" %s:%d", o.SkillCode, o.Students)
			}
			out += ")"
		case nextstep.CheckResult, nextstep.CreateActivity:
			out += fmt.Sprintf("(%d/%d %s+%d)", s.Intervention.WithResult, s.Intervention.Students, s.Intervention.DraftID, s.OtherInterventions)
		}
		return out
	}
	var lines []string
	for _, it := range r.Items {
		l := fmt.Sprintf("%s %s: %s", it.ClassName, it.Subject, one(it.Step))
		for _, o := range it.Others {
			l += " +" + one(o)
		}
		for _, z := range it.Snoozed {
			l += " zz" + one(z)
		}
		if it.Waiting > 0 {
			l += fmt.Sprintf(" espera %d", it.Waiting)
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

func expectSteps(t *testing.T, name string, r *interventions.NextStepsResult, want string) {
	t.Helper()
	if got := stepLine(r); got != want {
		t.Fatalf("%s:\nveio %s\nquer %s", name, got, want)
	}
}

// handIn põe entregas sem correção numa avaliação publicada nova.
func handIn(t *testing.T, f *fixture, id, owner, subject, class, period string, students ...string) {
	t.Helper()
	ctx := context.Background()
	now := f.clock.Now()
	if err := f.mem.InsertAssessment(ctx, &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: owner, Title: "Prova " + id, Subject: subject,
		ClassIDs: []string{class}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: period, CreatedAt: now, UpdatedAt: now,
		Items: []assessment.AssessmentItem{{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}, {Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}}}); err != nil {
		t.Fatal(err)
	}
	for _, st := range students {
		if err := f.mem.InsertSubmission(ctx, &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: owner, AssessmentID: id,
			ClassID: class, StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
}

func gradeAll(t *testing.T, f *fixture, id string, points float64, students ...string) {
	t.Helper()
	ctx := context.Background()
	for _, st := range students {
		sub, err := f.mem.FindSubmissionByID(ctx, tenant, "sub_"+id+"_"+st)
		if err != nil {
			t.Fatal(err)
		}
		var items []correction.ItemScore
		for i := range 2 {
			items = append(items, correction.ItemScore{ItemIndex: i, Points: points, Max: 1, QuestionID: fmt.Sprintf("q_%s_%d", id, i), SkillCodes: []string{"EF07CI02"}})
		}
		if err := sub.GradeItems(items, "", true, f.clock.Now()); err != nil {
			t.Fatal(err)
		}
		if err := f.mem.UpdateSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
}

func setAssessment(t *testing.T, f *fixture, id string, mod func(*assessment.Assessment)) {
	t.Helper()
	ctx := context.Background()
	a, err := f.mem.FindAssessmentByID(ctx, tenant, id)
	if err != nil {
		t.Fatal(err)
	}
	mod(a)
	if err := f.mem.UpdateAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
}

// O ciclo inteiro de uma turma: o passo avança a cada coisa que o professor
// faz, na ordem da tabela do PRD.
func TestNextStepFollowsTheCycle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	step := func(name, want string) *interventions.NextStepsResult {
		t.Helper()
		f.clock.T = f.clock.T.Add(time.Hour)
		r := nextSteps(t, ctx, f, ana)
		expectSteps(t, name, r, "7º A Ciências: "+want)
		return r
	}

	handIn(t, f, "nova", "usr_ana", "Ciências", "cls_7a", "2026-2", "s1", "s3")
	step("há entregas e alunos sem intervenção", "correct(2 nova:2) +intervene(EF07CI02:1 de 1)")
	gradeAll(t, f, "nova", 1, "s3")
	step("falta uma", "correct(1 nova:1) +intervene(EF07CI02:1 de 1)")
	gradeAll(t, f, "nova", 0, "s1")
	r := step("correções terminadas", "intervene(EF07CI02:1 de 1)")
	it := r.Items[0]
	if it.Grade != "7º ano" || it.Students != 4 || it.GradedInPeriod != 4 || r.Period.ID != "2026-2" || r.Criteria == nil {
		t.Fatalf("linha = %+v, período %+v", it, r.Period)
	}
	if st := it.Step.Skill.Students[0]; st.StudentID != "s1" || st.StudentName != "Aluno s1" || st.Percent != 0 {
		t.Fatalf("aluno do passo = %+v", st)
	}
	// O número é o da F-02.
	if p := pending(t, f, ana, interventions.PendingFilter{}); p.Students != it.Step.StudentsTotal {
		t.Fatalf("F-02 diz %d, passo diz %d", p.Students, it.Step.StudentsTotal)
	}

	itv := create(t, f, ana, func(in *interventions.CreateInput) { in.StudentIDs = []string{"s1"} })
	step("intervenção sem atividade", "create_activity(0/1 +0)")
	f.clock.T = f.clock.T.Add(time.Hour)
	handIn(t, f, "rec", "usr_ana", "Ciências", "cls_7a", "2026-2")
	setAssessment(t, f, "rec", func(a *assessment.Assessment) { a.Status = assessment.StatusDraft })
	if _, err := f.svc.LinkActivity(ctx, ana, itv.ID, "rec"); err != nil {
		t.Fatal(err)
	}
	step("atividade em rascunho: ninguém recebeu", "create_activity(0/1 rec+0)")
	setAssessment(t, f, "rec", func(a *assessment.Assessment) { a.Status = assessment.StatusPublished })
	step("publicada, à espera dos alunos", "clear")

	now := f.clock.Now()
	if err := f.mem.InsertSubmission(ctx, &correction.Submission{ID: "sub_rec_s1", TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "rec",
		ClassID: "cls_7a", StudentID: "s1", StudentName: "Aluno s1", Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	step("o aluno entregou", "correct(1 rec:1)")
	gradeAll(t, f, "rec", 0, "s1")
	step("atividade corrigida", "check_result(1/1 +0)")
	setStatus(t, f, itv.ID, intervention.StatusDone)
	step("concluída, sem avaliação depois", "clear espera 1")
}

// 4.7: o professor só recebe as turmas e disciplinas dele.
func TestNextStepScope(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	const science = "7º A Ciências: intervene(EF07CI02:1 de 1)"
	expectSteps(t, "Ana", nextSteps(t, ctx, f, ana), science)
	expectSteps(t, "Beto não vê Ciências", nextSteps(t, ctx, f, beto), "7º A Matemática: assess")
	expectSteps(t, "Caio só vê a 8º A", nextSteps(t, ctx, f, caio), "8º A Ciências: assess")
	expectSteps(t, "professor sem turma", nextSteps(t, ctx, f, actor("usr_novo", lessonplan.RoleProfessor)), "")
	other := ana
	other.TenantID = "sch_b"
	expectSteps(t, "outra escola", nextSteps(t, ctx, f, other), "")
	for name, who := range map[string]lessonplan.Actor{"coordenação": coord, "direção": director, "administração": admin,
		"aluno": actor("s1", lessonplan.RoleStudent), "responsável": actor("usr_mae", lessonplan.RoleGuardian)} {
		if _, err := f.svc.NextSteps(ctx, who); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s: quer forbidden, veio %v", name, err)
		}
	}

	// O que o professor não consegue resolver não vira passo dele: prova
	// arquivada, prova do professor anterior e intervenção conduzida por outro.
	handIn(t, f, "arq", "usr_ana", "Ciências", "cls_7a", "2026-2", "s1")
	setAssessment(t, f, "arq", func(a *assessment.Assessment) { a.Status = assessment.StatusArchived })
	handIn(t, f, "antiga", "usr_saiu", "Ciências", "cls_7a", "2026-2", "s1")
	expectSteps(t, "sem o que não é dela", nextSteps(t, ctx, f, ana), science)
	create(t, f, coord, func(in *interventions.CreateInput) { in.Subject, in.StudentIDs = "Ciências", []string{"s1"} })
	expectSteps(t, "a coordenação conduz", nextSteps(t, ctx, f, ana), "7º A Ciências: clear")
}

// Uma linha por disciplina, as pendências primeiro e as turmas em dia no fim.
func TestNextStepOrder(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for id, subject := range map[string]string{"cls_7a": "História", "cls_8a": "Geografia"} {
		c, err := f.mem.FindClassByID(ctx, tenant, id)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Assign("usr_ana", subject, f.clock.Now()); err != nil {
			t.Fatal(err)
		}
		if err := f.mem.UpdateClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	handIn(t, f, "geo", "usr_ana", "Geografia", "cls_8a", "2026-2", "s9")
	exam(t, f, "his", "usr_ana", "História", "cls_7a", "EF07HI01", map[string][]float64{"s3": {1, 1}})
	expectSteps(t, "ordem", nextSteps(t, ctx, f, ana),
		"8º A Geografia: correct(1 geo:1)\n7º A Ciências: intervene(EF07CI02:1 de 1)\n7º A História: clear")
}

// Prova publicada sem entrega: o passo aponta para ela, em vez de pedir outra.
func TestNextStepAwaitingPhotos(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	handIn(t, f, "passada", "usr_beto", "Matemática", "cls_7a", "2026-1")
	handIn(t, f, "arquivada", "usr_beto", "Matemática", "cls_7a", "2026-2")
	setAssessment(t, f, "arquivada", func(a *assessment.Assessment) { a.Status = assessment.StatusArchived })
	handIn(t, f, "de_outro", "usr_saiu", "Matemática", "cls_7a", "2026-2")
	handIn(t, f, "lista", "usr_beto", "Matemática", "cls_7a", "2026-2")
	setAssessment(t, f, "lista", func(a *assessment.Assessment) { a.Kind = "atividade" })
	expectSteps(t, "nada que espere fotos", nextSteps(t, ctx, f, beto), "7º A Matemática: assess")
	handIn(t, f, "p1", "usr_beto", "Matemática", "cls_7a", "2026-2")
	f.clock.T = f.clock.T.Add(time.Hour)
	handIn(t, f, "p2", "usr_beto", "Matemática", "cls_7a", "2026-2")
	setAssessment(t, f, "p2", func(a *assessment.Assessment) { a.Kind = assessment.KindMock })
	expectSteps(t, "a mais antiga primeiro", nextSteps(t, ctx, f, beto), "7º A Matemática: assess p1 p2")
}

// F03-4: situação de recurso não contratado é ignorada, e vale a seguinte.
func TestNextStepModules(t *testing.T) {
	f := newFixture(t)
	handIn(t, f, "nova", "usr_ana", "Ciências", "cls_7a", "2026-2", "s1")
	with := func(mods ...school.Module) context.Context {
		return school.WithModules(context.Background(), school.School{Modules: mods})
	}
	r := nextSteps(t, with(school.ModuleAvaliacoes, school.ModuleCorrecao), f, ana)
	expectSteps(t, "sem intervenções", r, "7º A Ciências: correct(1 nova:1)")
	if r.Criteria != nil {
		t.Error("a régua do diagnóstico saiu sem o recurso")
	}
	expectSteps(t, "sem correção", nextSteps(t, with(school.ModuleAvaliacoes, school.ModuleIntervencoes), f, ana), "7º A Ciências: intervene(EF07CI02:1 de 1)")
}

// F03-5: adiar por sete dias, só para quem adiou.
func TestNextStepSnooze(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	in := interventions.SnoozeInput{ClassID: "cls_7a", Subject: "Ciências", Step: nextstep.Intervene}
	z, err := f.svc.Snooze(ctx, ana, in)
	if err != nil || !z.Until.Equal(f.clock.T.AddDate(0, 0, 7)) {
		t.Fatalf("adiar = %+v, %v", z, err)
	}
	const later = "7º A Ciências: snoozed zzintervene(EF07CI02:1 de 1)"
	r := nextSteps(t, ctx, f, ana)
	expectSteps(t, "adiado", r, later)
	if until := r.Items[0].Snoozed[0].Until; until == nil || !until.Equal(z.Until) {
		t.Fatalf("até = %v", until)
	}
	// O adiamento não esconde correção nova.
	handIn(t, f, "nova", "usr_ana", "Ciências", "cls_7a", "2026-2", "s3")
	expectSteps(t, "chegou entrega", nextSteps(t, ctx, f, ana), "7º A Ciências: correct(1 nova:1) zzintervene(EF07CI02:1 de 1)")
	gradeAll(t, f, "nova", 1, "s3")

	if err := f.svc.Resume(ctx, ana, in); err != nil {
		t.Fatal(err)
	}
	expectSteps(t, "retomado", nextSteps(t, ctx, f, ana), "7º A Ciências: intervene(EF07CI02:1 de 1)")
	if _, err := f.svc.Snooze(ctx, ana, in); err != nil {
		t.Fatal(err)
	}
	f.clock.T = f.clock.T.Add(7*24*time.Hour - time.Second)
	expectSteps(t, "um segundo antes", nextSteps(t, ctx, f, ana), later)
	f.clock.T = f.clock.T.Add(time.Second)
	expectSteps(t, "sete dias depois", nextSteps(t, ctx, f, ana), "7º A Ciências: intervene(EF07CI02:1 de 1)")

	for _, c := range []struct {
		name string
		who  lessonplan.Actor
		mod  func(*interventions.SnoozeInput)
		want lessonplan.Code
	}{
		{"correção pendente", ana, func(i *interventions.SnoozeInput) { i.Step = nextstep.Correct }, lessonplan.CodeValidation},
		{"em dia", ana, func(i *interventions.SnoozeInput) { i.Step = nextstep.Clear }, lessonplan.CodeValidation},
		{"sem turma", ana, func(i *interventions.SnoozeInput) { i.ClassID = " " }, lessonplan.CodeValidation},
		{"disciplina de outro professor", ana, func(i *interventions.SnoozeInput) { i.Subject = "Matemática" }, lessonplan.CodeNotFound},
		{"turma de outro professor", caio, nil, lessonplan.CodeNotFound},
		{"coordenação", coord, nil, lessonplan.CodeForbidden},
		{"aluno", actor("s1", lessonplan.RoleStudent), nil, lessonplan.CodeForbidden},
	} {
		x := in
		if c.mod != nil {
			c.mod(&x)
		}
		if _, err := f.svc.Snooze(ctx, c.who, x); lessonplan.CodeOf(err) != c.want {
			t.Errorf("%s: quer %s, veio %v", c.name, c.want, err)
		}
	}
}
