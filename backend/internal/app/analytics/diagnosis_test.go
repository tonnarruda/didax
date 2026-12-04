package analytics

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Escola do diagnóstico (hoje: 20/05/2026, 2º bimestre):
//
//	7º A: Ana dá Ciências, Beto dá Matemática; alunos s1, s2.
//	7º B: Ana, Ciências; aluno s3.
//
//	C1 (Ciências 7º A, 1º bim.): q0 CI01 peso 1, q1 CI01 peso 2
//	C2 (Ciências 7º A, 2º bim.): q0 CI01 peso 1, q1 CI02 peso 1
//	C3 (Ciências 7º B, 2º bim.): q0 CI01 peso 1
//	M1 (Matemática 7º A, 2º bim.): q0 MA01
//	C9 (Ciências 7º A, rascunho): fica fora
//
//	s1: C1 0/1 0/2; C2 0/1 1/1; M1 0/1   → CI01 0/4 (3 q, 2 aval.) dificuldade
//	s2: C1 1/1 2/2; C2 1/1 0/1; M1 1/1   → CI01 4/4 adequado
//	s3: C3 1/1                           → CI01 insuficiente
//
// Turma 7º A, CI01: 4/8 = 50% (3 q, 2 aval.) → hipótese.
// Escola, CI01: 5/9 = 55,6% (4 q, 3 aval.) → hipótese, confiança média.
func newDiagnosisFixture(t *testing.T, criteria diagnosis.Criteria) *Service {
	t.Helper()
	svc, _ := newDiagnosisFixtureRepo(t, criteria)
	return svc
}

func newDiagnosisFixtureRepo(t *testing.T, criteria diagnosis.Criteria) (*Service, *memrepo.Repo) {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	tm := term.Default(tenant, 2026)
	tm.Diagnosis = criteria
	if err := mem.UpsertTerm(ctx, tm); err != nil {
		t.Fatal(err)
	}
	class := func(id, name string, students []string, assign ...[2]string) {
		c, err := classroom.New(id, tenant, assign[0][0], name, "7º ano", assign[0][1], now)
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
	class("cls_7a", "7º A", []string{"s1", "s2"}, [2]string{"usr_ana", "Ciências"}, [2]string{"usr_beto", "Matemática"})
	class("cls_7b", "7º B", []string{"s3"}, [2]string{"usr_ana", "Ciências"})

	type q struct {
		code   string
		weight float64
	}
	items := map[string][]q{}
	asm := func(id, owner, subject, classID, period string, status assessment.Status, qs ...q) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: owner, Title: "Avaliação " + id, Subject: subject,
			ClassIDs: []string{classID}, Status: status, Kind: assessment.KindExam, PeriodID: period, CreatedAt: now, UpdatedAt: now}
		for _, it := range qs {
			a.Items = append(a.Items, assessment.AssessmentItem{Prompt: "q", Points: it.weight, SkillCodes: []string{it.code}})
		}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		items[id] = qs
	}
	pub := assessment.StatusPublished
	asm("C1", "usr_ana", "Ciências", "cls_7a", "2026-1", pub, q{"EF07CI01", 1}, q{"EF07CI01", 2})
	asm("C2", "usr_ana", "Ciências", "cls_7a", "2026-2", pub, q{"EF07CI01", 1}, q{"EF07CI02", 1})
	asm("C3", "usr_ana", "Ciências", "cls_7b", "2026-2", pub, q{"EF07CI01", 1})
	asm("M1", "usr_beto", "Matemática", "cls_7a", "2026-2", pub, q{"EF07MA01", 1})
	asm("C9", "usr_ana", "Ciências", "cls_7a", "2026-2", assessment.StatusDraft, q{"EF07CI01", 1})

	grade := func(asmID, classID, student string, points ...float64) {
		s := &correction.Submission{ID: "sub_" + asmID + "_" + student, TenantID: tenant, OwnerID: "x", AssessmentID: asmID,
			ClassID: classID, StudentID: student, StudentName: "Aluno " + student, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		var scores []correction.ItemScore
		for i, p := range points {
			it := items[asmID][i]
			scores = append(scores, correction.ItemScore{ItemIndex: i, Points: p, Max: it.weight,
				QuestionID: fmt.Sprintf("q_%s_%d", asmID, i), SkillCodes: []string{it.code}})
		}
		if err := s.GradeItems(scores, "", true, now); err != nil {
			t.Fatal(err)
		}
		if err := mem.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	grade("C1", "cls_7a", "s1", 0, 0)
	grade("C2", "cls_7a", "s1", 0, 1)
	grade("M1", "cls_7a", "s1", 0)
	grade("C1", "cls_7a", "s2", 1, 2)
	grade("C2", "cls_7a", "s2", 1, 0)
	grade("M1", "cls_7a", "s2", 1)
	grade("C3", "cls_7b", "s3", 1)
	grade("C9", "cls_7a", "s1", 0) // rascunho

	ts := terms.New(mem, mem, &sys.FixedClock{T: now})
	return New(mem, mem, mem, ts).WithClock(func() time.Time { return now }).WithSkillFacts(mem), mem
}

// line resume uma habilidade: "EF07CI01 hypothesis medium 55.6% 4q/3a 3al".
func line(r SkillDiagnosis) string {
	return fmt.Sprintf("%s %s %s %.1f%% %dq/%da %dal", r.SkillCode, r.Status, r.Confidence, r.Percent, r.Questions, r.Assessments, r.Students)
}

func lines(rs []SkillDiagnosis) string {
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, line(r))
	}
	return strings.Join(out, " | ")
}

func diagnose(t *testing.T, svc *Service, actor lessonplan.Actor, q DiagnosisQuery) *DiagnosisResult {
	t.Helper()
	r, err := svc.Diagnose(context.Background(), actor, q)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDiagnoseSchoolWholeYear(t *testing.T) {
	svc := newDiagnosisFixture(t, diagnosis.DefaultCriteria())
	r := diagnose(t, svc, director, DiagnosisQuery{})
	if r.Period.ID != "2026" || r.Criteria != diagnosis.DefaultCriteria() {
		t.Fatalf("recorte padrão = %+v, critérios %+v", r.Period, r.Criteria)
	}
	if got, want := lines(r.Skills),
		"EF07CI01 hypothesis medium 55.6% 4q/3a 3al | EF07CI02 insufficient_evidence low 50.0% 1q/1a 2al | EF07MA01 insufficient_evidence low 50.0% 1q/1a 2al"; got != want {
		t.Fatalf("escola:\n %s\nquer\n %s", got, want)
	}
	if len(r.Classes) != 2 || r.Classes[0].ClassName != "7º A" || r.Classes[1].ClassName != "7º B" {
		t.Fatalf("turmas = %+v", r.Classes)
	}
	if got := line(r.Classes[0].Skills[0]); got != "EF07CI01 hypothesis medium 50.0% 3q/2a 2al" {
		t.Fatalf("7º A, CI01 = %s", got)
	}
	if !r.StudentsOmitted || len(r.Students) != 0 {
		t.Fatalf("sem turma nem aluno, os alunos não vêm: %v %d", r.StudentsOmitted, len(r.Students))
	}
	// O rascunho não entra nem nas evidências nem nas avaliações citadas.
	var ids []string
	for _, a := range r.Assessments {
		ids = append(ids, a.ID)
	}
	if strings.Join(ids, ",") != "C1,C2,C3,M1" {
		t.Fatalf("avaliações citadas = %v", ids)
	}
	if !r.EvidenceOmitted || r.Skills[0].Evidence != nil {
		t.Fatalf("sem habilidade pedida, as evidências não vêm: %+v", r.Skills[0].Evidence)
	}
	rk := diagnose(t, svc, director, DiagnosisQuery{SkillCode: "EF07CI01"})
	if rk.EvidenceOmitted {
		t.Fatal("com a habilidade pedida, as evidências vêm")
	}
	ev := rk.Skills[0].Evidence
	if len(ev) != 4 || ev[0].AssessmentID != "C1" || ev[1].Max != 4 || ev[1].Students != 2 {
		t.Fatalf("evidências de CI01 = %+v", ev)
	}
}

func TestDiagnoseClassStudents(t *testing.T) {
	svc := newDiagnosisFixture(t, diagnosis.DefaultCriteria())
	r := diagnose(t, svc, ana, DiagnosisQuery{ClassID: "cls_7a"})
	if r.StudentsOmitted || len(r.Students) != 2 {
		t.Fatalf("alunos da turma = %+v", r.Students)
	}
	got := map[string]string{}
	for _, s := range r.Students {
		got[s.StudentID] = lines(s.Skills)
	}
	want := map[string]string{
		"s1": "EF07CI01 difficulty medium 0.0% 3q/2a 1al | EF07CI02 insufficient_evidence low 100.0% 1q/1a 1al",
		// Ordem de gravidade: insuficiente antes de adequado.
		"s2": "EF07CI02 insufficient_evidence low 0.0% 1q/1a 1al | EF07CI01 adequate medium 100.0% 3q/2a 1al",
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s:\n %s\nquer\n %s", id, got[id], w)
		}
	}
	// A Ana não vê a Matemática do Beto na mesma turma.
	for _, s := range r.Skills {
		if s.SkillCode == "EF07MA01" {
			t.Fatalf("professora de Ciências viu Matemática: %s", lines(r.Skills))
		}
	}
	rb := diagnose(t, svc, beto, DiagnosisQuery{})
	if got := lines(rb.Skills); got != "EF07MA01 insufficient_evidence low 50.0% 1q/1a 2al" {
		t.Fatalf("Beto vê só Matemática: %s", got)
	}
}

func TestDiagnosePeriodStudentAndSkillFilters(t *testing.T) {
	svc := newDiagnosisFixture(t, diagnosis.DefaultCriteria())
	// Só o 2º bimestre: a evidência de CI01 na 7º A cai para 1 questão.
	r := diagnose(t, svc, director, DiagnosisQuery{Period: "2026-2", ClassID: "cls_7a"})
	if got := line(r.Classes[0].Skills[0]); !strings.HasPrefix(got, "EF07CI01 insufficient_evidence low 50.0% 1q/1a") {
		t.Fatalf("2º bimestre, 7º A = %s", got)
	}
	rs := diagnose(t, svc, director, DiagnosisQuery{StudentID: "s1"})
	if len(rs.Students) != 1 || rs.Students[0].StudentID != "s1" || rs.Students[0].StudentName != "Aluno s1" || rs.FactsConsidered != 5 {
		t.Fatalf("aluno s1 = %+v, fatos %d", rs.Students, rs.FactsConsidered)
	}
	// Histórico: 1º bim. só C1 (CI01 0/3, 2 questões, 1 avaliação); 2º bim.
	// C2 e M1. Período a período quase tudo é evidência insuficiente: o ano
	// junta o que cada bimestre sozinho não tem.
	h := rs.Students[0].History
	if len(h) != 2 || h[0].Period.ID != "2026-1" || h[1].Period.ID != "2026-2" {
		t.Fatalf("histórico = %+v", h)
	}
	if got := lines(h[0].Skills); got != "EF07CI01 insufficient_evidence low 0.0% 2q/1a 1al" {
		t.Fatalf("1º bimestre = %s", got)
	}
	if got := lines(h[1].Skills); !strings.Contains(got, "EF07CI01 insufficient_evidence low 0.0% 1q/1a") || !strings.Contains(got, "EF07MA01") {
		t.Fatalf("2º bimestre = %s", got)
	}
	// Com turma (sem aluno), não há histórico: seria um por aluno.
	if rc := diagnose(t, svc, director, DiagnosisQuery{ClassID: "cls_7a"}); rc.Students[0].History != nil {
		t.Fatal("histórico só com o aluno pedido")
	}
	if len(rs.Options.Classes) != 2 || len(rs.Options.Subjects) != 2 {
		t.Fatalf("opções de filtro = %+v", rs.Options)
	}
	rk := diagnose(t, svc, director, DiagnosisQuery{SkillCode: "EF07CI02"})
	if got := lines(rk.Skills); got != "EF07CI02 insufficient_evidence low 50.0% 1q/1a 2al" {
		t.Fatalf("filtro de habilidade = %s", got)
	}
}

// Os critérios ajustados no ano letivo valem no diagnóstico.
func TestDiagnoseUsesSchoolCriteria(t *testing.T) {
	strict := diagnosis.Criteria{MinQuestions: 4, MinAssessments: 2, DifficultyBelow: 60, HypothesisBelow: 80, HighQuestions: 4, HighAssessments: 3}
	svc := newDiagnosisFixture(t, strict)
	r := diagnose(t, svc, director, DiagnosisQuery{})
	if r.Criteria != strict {
		t.Fatalf("critérios = %+v", r.Criteria)
	}
	// Escola: 4 q em 3 aval. → confiança alta; 55,6% < 60 → dificuldade.
	if got := line(r.Skills[0]); got != "EF07CI01 difficulty high 55.6% 4q/3a 3al" {
		t.Fatalf("escola com critérios da escola = %s", got)
	}
	// 7º A tem só 3 questões: abaixo do novo mínimo (4).
	if got := line(r.Classes[0].Skills[0]); got != "EF07CI01 insufficient_evidence low 50.0% 3q/2a 2al" {
		t.Fatalf("7º A com critérios da escola = %s", got)
	}
}

func TestDiagnoseAccess(t *testing.T) {
	svc := newDiagnosisFixture(t, diagnosis.DefaultCriteria())
	student := lessonplan.Actor{UserID: "s1", Name: "Aluno", Role: lessonplan.RoleStudent, TenantID: tenant}
	if _, err := svc.Diagnose(context.Background(), student, DiagnosisQuery{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno: quer forbidden, veio %v", err)
	}
	// Coordenação com só a 7º B atribuída não vê a 7º A.
	coord := lessonplan.Actor{UserID: "usr_coord", Name: "Coord.", Role: lessonplan.RoleCoordinator, TenantID: tenant,
		Scope: &lessonplan.ViewScope{Classes: map[string]bool{"cls_7b": true}}}
	r := diagnose(t, svc, coord, DiagnosisQuery{})
	if len(r.Classes) != 1 || r.Classes[0].ClassID != "cls_7b" {
		t.Fatalf("coordenação da 7º B viu %+v", r.Classes)
	}
	if _, err := svc.Diagnose(context.Background(), coord, DiagnosisQuery{ClassID: "cls_7a"}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação pedindo a 7º A: quer not_found, veio %v", err)
	}
	// Outra escola não enxerga nada desta.
	other := lessonplan.Actor{UserID: "usr_x", Name: "X", Role: lessonplan.RoleDirector, TenantID: "sch_outra"}
	if r := diagnose(t, svc, other, DiagnosisQuery{}); len(r.Skills) != 0 {
		t.Fatalf("outra escola viu %s", lines(r.Skills))
	}
}

func TestDiagnoseWithoutFactsReader(t *testing.T) {
	mem := memrepo.New()
	svc := New(mem, mem, mem, terms.New(mem, mem, &sys.FixedClock{T: time.Now()}))
	if _, err := svc.Diagnose(context.Background(), director, DiagnosisQuery{}); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("sem leitor de fatos: quer internal, veio %v", err)
	}
}

// Avaliação aplicada em duas turmas: quem vê só uma delas não recebe os
// fatos da outra, embora a consulta seja pela avaliação.
func TestDiagnoseSharedAssessmentKeepsClassScope(t *testing.T) {
	svc, mem := newDiagnosisFixtureRepo(t, diagnosis.DefaultCriteria())
	ctx := context.Background()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	a := &assessment.Assessment{ID: "C4", TenantID: tenant, OwnerID: "usr_ana", Title: "Avaliação C4", Subject: "Ciências",
		ClassIDs: []string{"cls_7a", "cls_7b"}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: "2026-2",
		Items: []assessment.AssessmentItem{{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI09"}}}, CreatedAt: now, UpdatedAt: now}
	if err := mem.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	for _, st := range [][2]string{{"cls_7a", "s1"}, {"cls_7a", "s2"}, {"cls_7b", "s3"}} {
		s := &correction.Submission{ID: "sub_C4_" + st[1], TenantID: tenant, OwnerID: "x", AssessmentID: "C4", ClassID: st[0],
			StudentID: st[1], Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		if err := s.GradeItems([]correction.ItemScore{{ItemIndex: 0, Points: 1, Max: 1, QuestionID: "q_C4", SkillCodes: []string{"EF07CI09"}}}, "", true, now); err != nil {
			t.Fatal(err)
		}
		if err := mem.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	students := func(actor lessonplan.Actor) int {
		t.Helper()
		r := diagnose(t, svc, actor, DiagnosisQuery{SkillCode: "EF07CI09"})
		if len(r.Skills) != 1 {
			t.Fatalf("%s: habilidades %s", actor.UserID, lines(r.Skills))
		}
		return r.Skills[0].Students
	}
	if n := students(director); n != 3 {
		t.Fatalf("direção: %d alunos, quer 3", n)
	}
	coord := lessonplan.Actor{UserID: "usr_coord", Name: "Coord.", Role: lessonplan.RoleCoordinator, TenantID: tenant,
		Scope: &lessonplan.ViewScope{Classes: map[string]bool{"cls_7b": true}}}
	if n := students(coord); n != 1 {
		t.Fatalf("coordenação da 7º B: %d alunos, quer 1 (só s3)", n)
	}
}

// F2-04. Sobre a escola do diagnóstico, mais duas provas de Ciências da 7º A
// no 2º bimestre com a EF07CI02:
//
//	C5: q0 CI02, q1 CI02   C6: q0 CI02   (todas peso 1)
//	s1: C5 0 0, C6 0 → CI02 com C2 (1/1): 1/4 = 25% (4 q, 3 aval.) dificuldade
//	s2: C5 1 1, C6 0 → CI02 com C2 (0/1): 2/4 = 50% → hipótese (50% exatos)
//
// s1 fica em dificuldade em CI01 (0%) e CI02 (25%): recorrência 2.
func newAttentionFixture(t *testing.T) *Service {
	t.Helper()
	svc, mem := newDiagnosisFixtureRepo(t, diagnosis.DefaultCriteria())
	ctx := context.Background()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	add := func(id string, n int, scores map[string][]float64) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Avaliação " + id, Subject: "Ciências",
			ClassIDs: []string{"cls_7a"}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: "2026-2", CreatedAt: now, UpdatedAt: now}
		for range n {
			a.Items = append(a.Items, assessment.AssessmentItem{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}})
		}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		for st, pts := range scores {
			s := &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: "x", AssessmentID: id, ClassID: "cls_7a",
				StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
			var items []correction.ItemScore
			for i, p := range pts {
				items = append(items, correction.ItemScore{ItemIndex: i, Points: p, Max: 1, QuestionID: fmt.Sprintf("q_%s_%d", id, i), SkillCodes: []string{"EF07CI02"}})
			}
			if err := s.GradeItems(items, "", true, now); err != nil {
				t.Fatal(err)
			}
			if err := mem.InsertSubmission(ctx, s); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("C5", 2, map[string][]float64{"s1": {0, 0}, "s2": {1, 1}})
	add("C6", 1, map[string][]float64{"s1": {0}, "s2": {0}})
	return svc
}

func attentionLines(r *AttentionResult) (groups, students string) {
	var g, st []string
	for _, x := range r.Groups {
		var names []string
		for _, s := range x.Students {
			names = append(names, fmt.Sprintf("%s:%s:%.0f%%:%d/%d", s.StudentID, s.Status, s.Percent, s.Difficulties, s.Hypotheses))
		}
		g = append(g, fmt.Sprintf("%s(%d/%d)[%s]", x.SkillCode, x.Difficulty, x.Hypothesis, strings.Join(names, " ")))
	}
	for _, s := range r.Students {
		st = append(st, fmt.Sprintf("%s %s %d/%d %s", s.StudentID, s.ClassName, s.Difficulties, s.Hypotheses, strings.Join(s.Skills, ",")))
	}
	return strings.Join(g, " | "), strings.Join(st, " | ")
}

func TestAttentionBySkill(t *testing.T) {
	svc := newAttentionFixture(t)
	r, err := svc.Attention(context.Background(), director, AttentionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	g, st := attentionLines(r)
	// CI02 vem antes: as duas têm 1 em dificuldade, e CI02 tem 1 em hipótese.
	if want := "EF07CI02(1/1)[s1:difficulty:25%:2/0 s2:hypothesis:50%:0/1] | EF07CI01(1/0)[s1:difficulty:0%:2/0]"; g != want {
		t.Fatalf("grupos:\n %s\nquer\n %s", g, want)
	}
	// As habilidades do aluno vêm da pior para a melhor (CI01 0%, CI02 25%).
	if want := "s1 7º A 2/0 EF07CI01,EF07CI02 | s2 7º A 0/1 EF07CI02"; st != want {
		t.Fatalf("recorrência:\n %s\nquer\n %s", st, want)
	}
	if r.StudentsConsidered != 3 || r.Students[0].StudentName != "Aluno s1" {
		t.Fatalf("alunos considerados %d, nome %q", r.StudentsConsidered, r.Students[0].StudentName)
	}
}

func TestAttentionFilters(t *testing.T) {
	svc := newAttentionFixture(t)
	ctx := context.Background()
	only, err := svc.Attention(ctx, director, AttentionQuery{OnlyDifficulty: true})
	if err != nil {
		t.Fatal(err)
	}
	if g, st := attentionLines(only); g != "EF07CI01(1/0)[s1:difficulty:0%:2/0] | EF07CI02(1/0)[s1:difficulty:25%:2/0]" || st != "s1 7º A 2/0 EF07CI01,EF07CI02" {
		t.Fatalf("só dificuldade:\n %s\n %s", g, st)
	}
	// O filtro de habilidade escolhe o grupo, mas a recorrência continua
	// contando as duas habilidades em dificuldade do s1.
	sk, err := svc.Attention(ctx, director, AttentionQuery{DiagnosisQuery: DiagnosisQuery{SkillCode: "EF07CI01"}})
	if err != nil {
		t.Fatal(err)
	}
	if g, _ := attentionLines(sk); g != "EF07CI01(1/0)[s1:difficulty:0%:2/0]" {
		t.Fatalf("filtro de habilidade: %s", g)
	}
	// 2º bimestre: CI02 do s1 fica 1/4 em C2, C5 e C6 (4 q, 3 aval.) e o CI01
	// cai para 1 questão (insuficiente).
	p2, err := svc.Attention(ctx, director, AttentionQuery{DiagnosisQuery: DiagnosisQuery{Period: "2026-2"}})
	if err != nil {
		t.Fatal(err)
	}
	if g, _ := attentionLines(p2); g != "EF07CI02(1/1)[s1:difficulty:25%:1/0 s2:hypothesis:50%:0/1]" {
		t.Fatalf("2º bimestre: %s", g)
	}
}

func TestAttentionAccess(t *testing.T) {
	svc := newAttentionFixture(t)
	ctx := context.Background()
	// Beto só vê Matemática, onde ninguém tem evidência suficiente.
	rb, err := svc.Attention(ctx, beto, AttentionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rb.Groups) != 0 || len(rb.Students) != 0 || rb.StudentsConsidered != 2 {
		t.Fatalf("Beto: %+v", rb)
	}
	coord := lessonplan.Actor{UserID: "usr_coord", Name: "Coord.", Role: lessonplan.RoleCoordinator, TenantID: tenant,
		Scope: &lessonplan.ViewScope{Classes: map[string]bool{"cls_7b": true}}}
	rc, err := svc.Attention(ctx, coord, AttentionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rc.Groups) != 0 || rc.StudentsConsidered != 1 {
		t.Fatalf("coordenação da 7º B: %+v", rc)
	}
	student := lessonplan.Actor{UserID: "s1", Name: "Aluno", Role: lessonplan.RoleStudent, TenantID: tenant}
	if _, err := svc.Attention(ctx, student, AttentionQuery{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno: quer forbidden, veio %v", err)
	}
}

// Decisão de 2026-12-04: o aluno anonimizado (F4-03) sai da lista de
// atenção (e, com ela, da recuperação e da intervenção).
func TestAttentionHidesAnonymized(t *testing.T) {
	svc, mem := newDiagnosisFixtureRepo(t, diagnosis.DefaultCriteria())
	ctx := context.Background()
	before, err := svc.Attention(ctx, director, AttentionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := mem.FindClassByID(ctx, tenant, "cls_7a")
	if err != nil {
		t.Fatal(err)
	}
	for i := range c.Students {
		if c.Students[i].ID == "s1" {
			c.Students[i].Name = "Aluno removido 7F3A"
		}
	}
	if err := mem.UpdateClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	after, err := svc.Attention(ctx, director, AttentionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range after.Groups {
		for _, st := range g.Students {
			if st.StudentID == "s1" {
				t.Fatalf("anonimizado na lista: %+v", st)
			}
		}
	}
	for _, st := range after.Students {
		if st.StudentID == "s1" {
			t.Fatal("anonimizado na recorrência")
		}
	}
	if after.StudentsConsidered != before.StudentsConsidered-1 {
		t.Fatalf("considerados %d → %d", before.StudentsConsidered, after.StudentsConsidered)
	}
	// O diagnóstico da turma (registro escolar) continua com as notas dele.
	d, err := svc.Diagnose(ctx, director, DiagnosisQuery{ClassID: "cls_7a"})
	if err != nil || d.FactsConsidered == 0 {
		t.Fatalf("diagnóstico da turma = %+v, %v", d, err)
	}
}
