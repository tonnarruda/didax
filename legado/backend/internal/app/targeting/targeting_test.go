// Package targeting testa a atividade direcionada (F2-06) através dos
// serviços que decidem o que o aluno vê: avaliações, materiais, envio,
// lançamento pelo professor, início do aluno e boletim.
package targeting

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/gradebook"
	"github.com/tonnarruda/didax/backend/internal/app/home"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const tenant = "sch_a"

var (
	now  = time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	ana  = lessonplan.Actor{UserID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: tenant}
	stu1 = lessonplan.Actor{UserID: "s1", Name: "Lia", Role: lessonplan.RoleStudent, TenantID: tenant}
	stu2 = lessonplan.Actor{UserID: "s2", Name: "Rui", Role: lessonplan.RoleStudent, TenantID: tenant}
)

type fixture struct {
	mem   *memrepo.Repo
	asms  *assessments.Service
	mats  *materials.Service
	corrs *corrections.Service
	home  *home.Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	for _, c := range []struct {
		id       string
		students []string
	}{{"cls_7a", []string{"s1", "s2"}}, {"cls_7b", []string{"s9"}}} {
		k, err := classroom.New(c.id, tenant, "usr_ana", c.id, "7º ano", "Ciências", now)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range c.students {
			k.Students = append(k.Students, classroom.Student{ID: s, Name: "Aluno " + s})
		}
		if err := mem.InsertClass(ctx, k); err != nil {
			t.Fatal(err)
		}
	}
	clock := &sys.FixedClock{T: now}
	return &fixture{
		mem:   mem,
		asms:  assessments.New(mem, &ai.Fake{}, clock, &sys.SeqIDGen{}, mem),
		mats:  materials.New(mem, &ai.Fake{}, clock, &sys.SeqIDGen{}).WithClasses(mem),
		corrs: corrections.New(mem, &ai.Fake{}, clock, &sys.SeqIDGen{}, mem, mem, nil),
		home:  home.New(mem, mem, mem, mem, mem, calendar.New(mem, clock, &sys.SeqIDGen{}), nil, nil, nil, clock),
	}
}

func (f *fixture) publishedAssessment(t *testing.T, students []string) *assessment.Assessment {
	t.Helper()
	ctx := context.Background()
	a, err := f.asms.Create(ctx, ana, assessments.CreateInput{Title: "Recuperação de frações", Subject: "Ciências", ClassIDs: []string{"cls_7a"},
		StudentIDs: students, Items: []assessment.AssessmentItem{{Prompt: "q", Type: question.TypeOpen, Points: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	pub := assessment.StatusPublished
	a, err = f.asms.Update(ctx, ana, a.ID, assessments.UpdateInput{Status: &pub})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTargetedAssessmentOnlyForChosenStudents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a := f.publishedAssessment(t, []string{"s1"})

	// s1 vê, na lista e aberta, e sem a lista de quem mais recebeu.
	l1, err := f.asms.List(ctx, stu1, assessments.ListFilter{})
	if err != nil || len(l1) != 1 || l1[0].ID != a.ID || l1[0].StudentIDs != nil {
		t.Fatalf("s1 lista = %+v, %v", l1, err)
	}
	if got, err := f.asms.Get(ctx, stu1, a.ID); err != nil || got.StudentIDs != nil {
		t.Fatalf("s1 abre = %+v, %v", got, err)
	}
	// s2, da mesma turma, não vê, não abre e não envia.
	if l2, err := f.asms.List(ctx, stu2, assessments.ListFilter{}); err != nil || len(l2) != 0 {
		t.Fatalf("s2 lista = %+v, %v", l2, err)
	}
	if _, err := f.asms.Get(ctx, stu2, a.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("s2 abre: %v", err)
	}
	if _, err := f.corrs.Create(ctx, stu2, correction.Input{AssessmentID: a.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "x"}}}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("s2 envia: %v", err)
	}
	if _, err := f.corrs.Create(ctx, stu1, correction.Input{AssessmentID: a.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "x"}}}); err != nil {
		t.Fatalf("s1 envia: %v", err)
	}
	// A professora não lança nota para quem não recebeu.
	if _, err := f.corrs.Create(ctx, ana, correction.Input{AssessmentID: a.ID, ClassID: "cls_7a", StudentID: "s2", StudentName: "Aluno s2"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("professora lança para s2: %v", err)
	}
	// A professora vê a lista inteira.
	if got, err := f.asms.Get(ctx, ana, a.ID); err != nil || len(got.StudentIDs) != 1 || got.StudentIDs[0] != "s1" {
		t.Fatalf("professora abre = %+v, %v", got, err)
	}
	// Início do aluno: só para quem recebeu.
	h1, err := f.home.GetStudentHome(ctx, stu1)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := f.home.GetStudentHome(ctx, stu2)
	if err != nil {
		t.Fatal(err)
	}
	if h1.Stats.Assessments != 1 || h2.Stats.Assessments != 0 {
		t.Fatalf("início: s1 %d, s2 %d avaliações", h1.Stats.Assessments, h2.Stats.Assessments)
	}
	// Voltar para a turma inteira: s2 passa a ver.
	all := []string{}
	if _, err := f.asms.Update(ctx, ana, a.ID, assessments.UpdateInput{StudentIDs: &all}); err != nil {
		t.Fatal(err)
	}
	if l2, _ := f.asms.List(ctx, stu2, assessments.ListFilter{}); len(l2) != 1 {
		t.Fatalf("turma inteira: s2 vê %d", len(l2))
	}
}

func TestTargetsMustBeEnrolled(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	in := assessments.CreateInput{Title: "R", ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s9"},
		Items: []assessment.AssessmentItem{{Prompt: "q", Type: question.TypeOpen, Points: 1}}}
	if _, err := f.asms.Create(ctx, ana, in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("aluno de outra turma: %v", err)
	}
	a := f.publishedAssessment(t, []string{"s1"})
	// Trocar a turma sem trocar os alunos deixaria a atividade para ninguém.
	other := []string{"cls_7b"}
	if _, err := f.asms.Update(ctx, ana, a.ID, assessments.UpdateInput{ClassIDs: &other}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("trocar a turma: %v", err)
	}
	if _, err := f.mats.Create(ctx, ana, material.Input{Title: "Lista", Type: material.TypeWorksheet, ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s9"}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("material para aluno de outra turma: %v", err)
	}
}

func TestTargetedMaterial(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	m, err := f.mats.Create(ctx, ana, material.Input{Title: "Revisão de frações", Type: material.TypeWorksheet, Body: "texto",
		ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s1"}})
	if err != nil {
		t.Fatal(err)
	}
	pub := material.StatusPublished
	if _, err := f.mats.Update(ctx, ana, m.ID, material.Patch{Status: &pub}); err != nil {
		t.Fatal(err)
	}
	if l1, err := f.mats.List(ctx, stu1, materials.ListFilter{}); err != nil || len(l1) != 1 || l1[0].StudentIDs != nil {
		t.Fatalf("s1 = %+v, %v", l1, err)
	}
	if l2, err := f.mats.List(ctx, stu2, materials.ListFilter{}); err != nil || len(l2) != 0 {
		t.Fatalf("s2 lista = %+v, %v", l2, err)
	}
	if _, err := f.mats.Get(ctx, stu2, m.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("s2 abre: %v", err)
	}
	h2, err := f.home.GetStudentHome(ctx, stu2)
	if err != nil || len(h2.Materials) != 0 {
		t.Fatalf("início de s2 = %+v, %v", h2.Materials, err)
	}
}

// Boletim: a atividade direcionada não aparece para quem não a recebeu, e a
// média dele não muda (já ignorava avaliação sem envio, BL-04).
func TestGradebookHidesTargetedFromOthers(t *testing.T) {
	score := 4.0
	other := 8.0
	class := &classroom.Class{ID: "cls_7a", Name: "7º A", Students: []classroom.Student{{ID: "s1", Name: "Lia"}, {ID: "s2", Name: "Rui"}}}
	tm := term.Default(tenant, 2026)
	asms := []*assessment.Assessment{
		{ID: "asm_all", Title: "Prova", ClassIDs: []string{"cls_7a"}, Status: assessment.StatusPublished, Kind: assessment.KindExam,
			Items: []assessment.AssessmentItem{{Points: 10}}, CreatedAt: now},
		{ID: "asm_rec", Title: "Recuperação", ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s1"}, Status: assessment.StatusPublished,
			Kind: assessment.KindExam, Items: []assessment.AssessmentItem{{Points: 10}}, CreatedAt: now.Add(time.Hour)},
	}
	subs := []*correction.Submission{
		{AssessmentID: "asm_all", ClassID: "cls_7a", StudentID: "s1", Status: correction.StatusGraded, Score: &score},
		{AssessmentID: "asm_all", ClassID: "cls_7a", StudentID: "s2", Status: correction.StatusGraded, Score: &other},
		{AssessmentID: "asm_rec", ClassID: "cls_7a", StudentID: "s1", Status: correction.StatusGraded, Score: &other},
	}
	res := gradebook.Compute(gradebook.Input{Class: class, Term: tm, Period: tm.Periods[1], Assessments: asms, Submissions: subs})
	items := map[string][]string{}
	avg := map[string]float64{}
	for _, row := range res.Students {
		for _, it := range row.Items {
			items[row.ID] = append(items[row.ID], it.AssessmentID)
		}
		if row.Average != nil {
			avg[row.ID] = *row.Average
		}
	}
	if len(items["s1"]) != 2 || len(items["s2"]) != 1 || items["s2"][0] != "asm_all" {
		t.Fatalf("itens por aluno = %v", items)
	}
	if avg["s1"] != 6 || avg["s2"] != 8 {
		t.Fatalf("médias = %v (quer s1 6 e s2 8)", avg)
	}
	if len(res.Assessments) != 2 {
		t.Fatalf("colunas da turma = %d (a professora vê as duas)", len(res.Assessments))
	}
}
