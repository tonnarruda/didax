package analytics

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Escola de exemplo (2º bimestre de 2026, corte 6,0):
//
//	7º A: Ana dá Ciências, Beto dá Matemática; alunos s1, s2, s3.
//	7º B: Ana, Ciências; aluno s4.   8º A (encerrada): Ana, Ciências; aluno s5.
//
//	A1 prova peso 1 (Ciências 7º A): s1 8, s2 4, s3 pendente
//	A2 trabalho peso 3 (Ciências 7º A): s1 5, s2 7
//	A3 simulado (Matemática 7º A): s1 2, s3 3 — fora da média
//	A4 prova (Matemática 7º A): s3 9
//	A5 prova (Ciências 7º B): s4 10
//	A6 prova (Ciências 8º A, encerrada): s5 1
//	A7 prova (Ciências 7º A, 1º bimestre): s1 10
//	A8 rascunho (7º A): s1 0 — não conta
//
// Médias (I-01, ponderadas): s1 = (8·1+5·3)/4 = 5,75 → 5,8; s2 = (4+21)/4 =
// 6,25 → 6,3; s3 = 9,0; s4 = 10,0. Escola (I-02) = (5,8+6,3+9+10)/4 = 7,8.
type fixture struct {
	svc  *Service
	mem  *memrepo.Repo
	term *term.Term
}

const tenant = "sch_a"

var (
	director = lessonplan.Actor{UserID: "usr_dir", Name: "Dir.", Role: lessonplan.RoleDirector, TenantID: tenant}
	ana      = lessonplan.Actor{UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: tenant}
	beto     = lessonplan.Actor{UserID: "usr_beto", Name: "Beto", Role: lessonplan.RoleProfessor, TenantID: tenant}
)

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	tm := term.Default(tenant, 2026)
	if err := mem.UpsertTerm(ctx, tm); err != nil {
		t.Fatal(err)
	}
	class := func(id, name, grade string, students []string, assign ...[2]string) {
		c, err := classroom.New(id, tenant, assign[0][0], name, grade, assign[0][1], now)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range assign[1:] {
			if err := c.Assign(a[0], a[1], now); err != nil {
				t.Fatal(err)
			}
		}
		for _, s := range students {
			c.Students = append(c.Students, classroom.Student{ID: s, Name: "Aluno " + s})
		}
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	class("cls_7a", "7º A", "7º ano", []string{"s1", "s2", "s3"}, [2]string{"usr_ana", "Ciências"}, [2]string{"usr_beto", "Matemática"})
	class("cls_7b", "7º B", "7º ano", []string{"s4"}, [2]string{"usr_ana", "Ciências"})
	class("cls_8a", "8º A", "8º ano", []string{"s5"}, [2]string{"usr_ana", "Ciências"})
	c8, _ := mem.FindClassByID(ctx, tenant, "cls_8a")
	_ = c8.SetStatus(classroom.StatusEnded, now)
	if err := mem.UpdateClass(ctx, c8); err != nil {
		t.Fatal(err)
	}

	asm := func(id, owner, subject, classID, period string, kind assessment.Kind, points float64, status assessment.Status) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: owner, Title: "Avaliação " + id, Subject: subject,
			ClassIDs: []string{classID}, Status: status, Kind: kind, PeriodID: period, CreatedAt: now, UpdatedAt: now}
		if points > 0 {
			a.Items = []assessment.AssessmentItem{{Prompt: "q", Points: points}}
		}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	pub := assessment.StatusPublished
	asm("A1", "usr_ana", "Ciências", "cls_7a", "2026-2", assessment.KindExam, 0, pub)
	asm("A2", "usr_ana", "Ciências", "cls_7a", "2026-2", assessment.KindAssignment, 3, pub)
	asm("A3", "usr_beto", "Matemática", "cls_7a", "2026-2", assessment.KindMock, 0, pub)
	asm("A4", "usr_beto", "Matemática", "cls_7a", "2026-2", assessment.KindExam, 0, pub)
	asm("A5", "usr_ana", "Ciências", "cls_7b", "2026-2", assessment.KindExam, 0, pub)
	asm("A6", "usr_ana", "Ciências", "cls_8a", "2026-2", assessment.KindExam, 0, pub)
	asm("A7", "usr_ana", "Ciências", "cls_7a", "2026-1", assessment.KindExam, 0, pub)
	asm("A8", "usr_ana", "Ciências", "cls_7a", "2026-2", assessment.KindExam, 0, assessment.StatusDraft)

	n := 0
	sub := func(asmID, classID, student string, score float64, graded bool) {
		n++
		s := &correction.Submission{ID: "sub_" + asmID + "_" + student, TenantID: tenant, OwnerID: "x", AssessmentID: asmID, ClassID: classID,
			StudentID: student, StudentName: "Aluno " + student, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		if graded {
			s.Status, s.Score = correction.StatusGraded, &score
		}
		if err := mem.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	sub("A1", "cls_7a", "s1", 8, true)
	sub("A1", "cls_7a", "s2", 4, true)
	sub("A1", "cls_7a", "s3", 0, false)
	sub("A2", "cls_7a", "s1", 5, true)
	sub("A2", "cls_7a", "s2", 7, true)
	sub("A3", "cls_7a", "s1", 2, true)
	sub("A3", "cls_7a", "s3", 3, true)
	sub("A4", "cls_7a", "s3", 9, true)
	sub("A5", "cls_7b", "s4", 10, true)
	sub("A6", "cls_8a", "s5", 1, true)
	sub("A7", "cls_7a", "s1", 10, true)
	sub("A8", "cls_7a", "s1", 0, true)

	ts := terms.New(mem, mem, &sys.FixedClock{T: now})
	svc := New(mem, mem, mem, ts).WithClock(func() time.Time { return now })
	return &fixture{svc: svc, mem: mem, term: tm}
}

func (f *fixture) run(t *testing.T, actor lessonplan.Actor, q Query) *Result {
	t.Helper()
	r, err := f.svc.Compute(context.Background(), actor, q)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func avg(p *float64) float64 {
	if p == nil {
		return -1
	}
	return *p
}

func group(t *testing.T, gs []Group, key string) Group {
	t.Helper()
	for _, g := range gs {
		if g.Key == key {
			return g
		}
	}
	t.Fatalf("grupo %q ausente em %+v", key, gs)
	return Group{}
}

func TestSchoolOverviewFollowsCatalog(t *testing.T) {
	f := newFixture(t)
	r := f.run(t, director, Query{})
	if r.Period.ID != "2026-2" || r.Year != 2026 || r.MinGrade != 6 {
		t.Fatalf("período = %+v, ano %d, corte %v", r.Period, r.Year, r.MinGrade)
	}
	o := r.Overview
	// Falsificação: a média de todas as notas seria 43/6 = 7,2; sem peso,
	// s1 teria 6,5 e sairia da atenção.
	if avg(o.Average) != 7.8 || o.Students != 4 || o.Attention != 1 {
		t.Fatalf("média %v, alunos %d, atenção %d; quer 7,8 / 4 / 1", avg(o.Average), o.Students, o.Attention)
	}
	if o.Assessments != 5 || o.Exams != 4 || o.Activities != 1 {
		t.Fatalf("avaliações %d (provas %d, atividades %d); quer 5 (4, 1)", o.Assessments, o.Exams, o.Activities)
	}
	if o.Graded != 8 || o.Pending != 1 || avg(o.CorrectionRate) != 88.9 {
		t.Fatalf("corrigidos %d, pendentes %d, taxa %v", o.Graded, o.Pending, avg(o.CorrectionRate))
	}
	if o.Classes != 2 || o.Enrolled != 4 || o.Teachers != 2 {
		t.Fatalf("turmas %d, matriculados %d, professores %d; quer 2/4/2", o.Classes, o.Enrolled, o.Teachers)
	}
	if r.Empty {
		t.Fatal("não está vazio")
	}
	wantBands := []int{0, 0, 1, 1, 2}
	for i, b := range r.Distribution {
		if b.Count != wantBands[i] {
			t.Fatalf("faixa %s = %d, quer %d", b.Label, b.Count, wantBands[i])
		}
	}
	if len(r.Attention) != 1 || r.Attention[0].ID != "s1" || r.Attention[0].Average != 5.8 {
		t.Fatalf("atenção = %+v", r.Attention)
	}
	if g := group(t, r.ByClass, "cls_7a"); avg(g.Average) != 7 || g.Attention != 1 || g.Students != 3 || g.Pending != 1 {
		t.Fatalf("7º A = %+v", g)
	}
	if _, has := map[string]bool{"cls_8a": true}[r.ByClass[len(r.ByClass)-1].Key]; has || len(r.ByClass) != 2 {
		t.Fatalf("turma encerrada entrou: %+v", r.ByClass)
	}
	if g := group(t, r.BySubject, "Ciências"); avg(g.Average) != 7.4 || g.Students != 3 {
		t.Fatalf("Ciências = %+v", g)
	}
	// s1 só tem simulado em Matemática: fora da média da disciplina.
	if g := group(t, r.BySubject, "Matemática"); avg(g.Average) != 9 || g.Students != 1 || g.Assessments != 2 {
		t.Fatalf("Matemática = %+v", g)
	}
	if g := group(t, r.ByTeacher, "usr_beto"); avg(g.Average) != 9 {
		t.Fatalf("Beto = %+v", g)
	}
	if g := group(t, r.ByGrade, "7º ano"); avg(g.Average) != 7.8 {
		t.Fatalf("7º ano = %+v", g)
	}
	// O simulado A3 tem média 2,5, mas só 2 notas: abaixo da amostra mínima
	// (5), não vira conteúdo difícil. Ele continua na lista por avaliação.
	if len(r.Difficult) != 0 {
		t.Fatalf("difíceis = %+v, quer nenhum (amostra pequena)", r.Difficult)
	}
	if r.Overview.WithoutGrade != 0 {
		t.Fatalf("sem nota = %d, quer 0", r.Overview.WithoutGrade)
	}
	if len(r.Evolution) != 4 || avg(r.Evolution[0].Average) != 10 || avg(r.Evolution[1].Average) != 7.8 || r.Evolution[2].Average != nil {
		t.Fatalf("evolução = %+v", r.Evolution)
	}
	if len(r.Periods) != 5 || r.Periods[4].ID != "2026" {
		t.Fatalf("períodos = %+v", r.Periods)
	}
}

func TestWholeYearAndSpecificPeriod(t *testing.T) {
	f := newFixture(t)
	year := f.run(t, director, Query{Period: "2026"})
	// s1 no ano: (8 + 15 + 10) / 5 = 6,6.
	for _, s := range year.Students {
		if s.ID == "s1" && s.Average != 6.6 {
			t.Fatalf("s1 no ano = %v, quer 6,6", s.Average)
		}
	}
	if year.Period.Name != "Ano todo" || year.Overview.Attention != 0 {
		t.Fatalf("ano = %+v, atenção %d", year.Period, year.Overview.Attention)
	}
	first := f.run(t, director, Query{Period: "2026-1"})
	if avg(first.Overview.Average) != 10 || first.Overview.Students != 1 {
		t.Fatalf("1º bimestre = %+v", first.Overview)
	}
	third := f.run(t, director, Query{Period: "2026-3"})
	if !third.Empty || third.Overview.Average != nil {
		t.Fatalf("3º bimestre deveria vir vazio: %+v", third.Overview)
	}
	if _, err := f.svc.Compute(context.Background(), director, Query{Period: "2026-9"}); err == nil {
		t.Fatal("período inexistente aceito")
	}
}

func TestTeacherSeesOnlyOwnSubjects(t *testing.T) {
	f := newFixture(t)
	r := f.run(t, beto, Query{})
	if avg(r.Overview.Average) != 9 || r.Overview.Students != 1 || r.Overview.Assessments != 2 {
		t.Fatalf("Beto = %+v", r.Overview)
	}
	if r.Overview.Classes != 1 || r.Overview.Enrolled != 3 || r.Overview.Teachers != 1 {
		t.Fatalf("contagens do Beto = %+v", r.Overview)
	}
	for _, a := range r.ByAssessment {
		if a.Subject != "Matemática" {
			t.Fatalf("Beto viu avaliação de %s", a.Subject)
		}
	}
	r = f.run(t, ana, Query{})
	if avg(r.Overview.Average) != 7.4 || r.Overview.Students != 3 {
		t.Fatalf("Ana = %+v", r.Overview)
	}
	// Filtros: só os vínculos dela, e não Matemática do Beto na 7º A.
	if len(r.Options.Subjects) != 1 || r.Options.Subjects[0] != "Ciências" || len(r.Options.Teachers) != 1 || r.Options.Teachers[0].ID != "usr_ana" {
		t.Fatalf("opções da Ana = %+v", r.Options)
	}
}

func TestCoordinatorScopeAndFilters(t *testing.T) {
	f := newFixture(t)
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: tenant,
		Scope: &lessonplan.ViewScope{Classes: map[string]bool{"cls_7b": true}}}
	r := f.run(t, coord, Query{})
	if avg(r.Overview.Average) != 10 || r.Overview.Students != 1 || len(r.ByClass) != 1 {
		t.Fatalf("coordenação com recorte = %+v", r.Overview)
	}
	if _, err := f.svc.Compute(context.Background(), coord, Query{ClassID: "cls_7a"}); err == nil {
		t.Fatal("coordenação abriu turma fora do recorte")
	}
	r = f.run(t, director, Query{Subject: "matemática"})
	if avg(r.Overview.Average) != 9 || r.Overview.Classes != 1 || r.Overview.Teachers != 1 {
		t.Fatalf("filtro de disciplina = %+v", r.Overview)
	}
	r = f.run(t, director, Query{StudentID: "s1"})
	if r.Overview.Students != 1 || avg(r.Overview.Average) != 5.8 || len(r.ByAssessment) != 3 {
		t.Fatalf("filtro de aluno = %+v / %d avaliações", r.Overview, len(r.ByAssessment))
	}
	// A turma encerrada aparece quando pedida pelo nome.
	r = f.run(t, director, Query{ClassID: "cls_8a"})
	if avg(r.Overview.Average) != 1 || r.Overview.Attention != 1 {
		t.Fatalf("8º A = %+v", r.Overview)
	}
}

func TestCutoffIsTheTermMinGrade(t *testing.T) {
	f := newFixture(t)
	f.term.MinGrade = 7
	if err := f.mem.UpsertTerm(context.Background(), f.term); err != nil {
		t.Fatal(err)
	}
	r := f.run(t, director, Query{})
	if r.MinGrade != 7 || r.Overview.Attention != 2 {
		t.Fatalf("com corte 7: atenção %d, quer 2 (s1 5,8 e s2 6,3)", r.Overview.Attention)
	}
}

func TestStudentIsForbidden(t *testing.T) {
	f := newFixture(t)
	student := lessonplan.Actor{UserID: "s1", Role: lessonplan.RoleStudent, TenantID: tenant}
	_, err := f.svc.Compute(context.Background(), student, Query{})
	var e *lessonplan.Error
	if !errors.As(err, &e) || e.Code != lessonplan.CodeForbidden {
		t.Fatalf("aluno: err = %v", err)
	}
}

func TestRound1HalfUpDespiteFloatError(t *testing.T) {
	// 7,5 + 5,3 + 8 + 5 = 25,8; ÷ 4 = 6,45 → 6,5 (sem a folga, 6,4).
	if got := round1((7.5 + 5.3 + 8 + 5) / 4); got != 6.5 {
		t.Fatalf("round1(6,45) = %v, quer 6,5", got)
	}
	if got := round1(6.25); got != 6.3 {
		t.Fatalf("round1(6,25) = %v", got)
	}
}

// I-09 com amostra mínima e I-11: alunos matriculados sem nenhuma nota.
func TestDifficultNeedsSampleAndStudentsWithoutGrade(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	c, _ := f.mem.FindClassByID(ctx, tenant, "cls_7b")
	for i := range 5 {
		c.Students = append(c.Students, classroom.Student{ID: fmt.Sprintf("n%d", i), Name: fmt.Sprintf("Novo %d", i)})
	}
	c.Students = append(c.Students, classroom.Student{ID: "semnota", Name: "Sem Nota"})
	if err := f.mem.UpdateClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	a := &assessment.Assessment{ID: "A9", TenantID: tenant, OwnerID: "usr_ana", Title: "Avaliação A9", Subject: "Ciências",
		ClassIDs: []string{"cls_7b"}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: "2026-2"}
	if err := f.mem.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		score := 4.0
		if err := f.mem.InsertSubmission(ctx, &correction.Submission{ID: fmt.Sprintf("sub_A9_%d", i), TenantID: tenant, AssessmentID: "A9", ClassID: "cls_7b",
			StudentID: fmt.Sprintf("n%d", i), Status: correction.StatusGraded, Score: &score}); err != nil {
			t.Fatal(err)
		}
	}
	r := f.run(t, director, Query{})
	if len(r.Difficult) != 1 || r.Difficult[0].ID != "A9" {
		t.Fatalf("difíceis = %+v, quer A9 (5 notas, média 4)", r.Difficult)
	}
	if r.Overview.WithoutGrade != 1 || r.Overview.Enrolled != 10 {
		t.Fatalf("sem nota = %d de %d, quer 1 de 10", r.Overview.WithoutGrade, r.Overview.Enrolled)
	}
	if one := f.run(t, director, Query{StudentID: "semnota"}); one.Overview.WithoutGrade != 1 || one.Overview.Enrolled != 1 {
		t.Fatalf("filtro do aluno sem nota = %+v", one.Overview)
	}
}

// Turma ativa sem avaliação nenhuma aparece no recorte por turma, sem média.
func TestClassWithoutAssessmentsIsListed(t *testing.T) {
	f := newFixture(t)
	c, err := classroom.New("cls_9a", tenant, "usr_beto", "9º A", "9º ano", "História", time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	c.Students = append(c.Students, classroom.Student{ID: "s9", Name: "Nove"})
	if err := f.mem.InsertClass(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	r := f.run(t, director, Query{})
	g := group(t, r.ByClass, "cls_9a")
	if g.Average != nil || g.Students != 0 || len(r.ByClass) != 3 {
		t.Fatalf("9º A = %+v (%d turmas)", g, len(r.ByClass))
	}
	if r.Overview.WithoutGrade != 1 {
		t.Fatalf("sem nota = %d, quer 1 (o aluno do 9º A)", r.Overview.WithoutGrade)
	}
}
