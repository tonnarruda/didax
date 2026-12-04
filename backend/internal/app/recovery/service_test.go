package recovery_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/recovery"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const tenant = "sch_a"

func actor(id string, role lessonplan.Role) lessonplan.Actor {
	return lessonplan.Actor{UserID: id, Name: "Pessoa " + id, Role: role, TenantID: tenant}
}

var (
	ana   = actor("usr_ana", lessonplan.RoleProfessor)  // Ciências na 7º A
	beto  = actor("usr_beto", lessonplan.RoleProfessor) // Matemática na 7º A
	caio  = actor("usr_caio", lessonplan.RoleProfessor) // só a 8º A
	coord = actor("usr_coord", lessonplan.RoleCoordinator)
)

type fixture struct {
	svc  *recovery.Service
	asm  *assessments.Service
	mem  *memrepo.Repo
	fake *countingAI
}

// countingAI conta as gerações: recusa nenhuma pode chegar à IA.
type countingAI struct {
	*ai.Fake
	calls int
}

func (c *countingAI) GenerateQuestions(ctx context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	c.calls++
	return c.Fake.GenerateQuestions(ctx, in)
}

// 7º A (Ana, Ciências; Beto, Matemática): s1..s4. Três provas de Ciências
// publicadas no 2º bimestre, cada uma com 2 questões de EF07CI02 e 1 de
// EF07CI03:
//
//	s1: CI02 0/6 → dificuldade (0%)
//	s2: CI02 3/6 → hipótese (50%: não é "abaixo de 50")
//	s3: CI02 6/6 → adequado
//	s4: sem correção
//	todos: CI03 3/3 → adequado (ninguém sinalizado)
func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	clock := &sys.FixedClock{T: now}
	if err := mem.UpsertTerm(ctx, term.Default(tenant, 2026)); err != nil {
		t.Fatal(err)
	}
	mk := func(id, name, teacher, subject string, students ...string) *classroom.Class {
		c, err := classroom.New(id, tenant, teacher, name, "7º ano", subject, now)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range students {
			c.Students = append(c.Students, classroom.Student{ID: s, Name: "Aluno " + s})
		}
		return c
	}
	a7 := mk("cls_7a", "7º A", "usr_ana", "Ciências", "s1", "s2", "s3", "s4")
	if err := a7.Assign("usr_beto", "Matemática", now); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*classroom.Class{a7, mk("cls_8a", "8º A", "usr_caio", "Ciências", "s9")} {
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	codes := []string{"EF07CI02", "EF07CI02", "EF07CI03"}
	scores := map[string][]float64{"s1": {0, 0, 1}, "s2": {1, 0, 1}, "s3": {1, 1, 1}}
	for n := 1; n <= 3; n++ {
		id := fmt.Sprintf("asm_c%d", n)
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Prova " + id, Subject: "Ciências",
			Grade: "7º ano", ClassIDs: []string{"cls_7a"}, Status: assessment.StatusPublished, Kind: assessment.KindExam,
			PeriodID: "2026-2", CreatedAt: now, UpdatedAt: now}
		for _, code := range codes {
			a.Items = append(a.Items, assessment.AssessmentItem{Prompt: "q", Points: 1, SkillCodes: []string{code}})
		}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		for st, pts := range scores {
			sub := &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: id,
				ClassID: "cls_7a", StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
			var items []correction.ItemScore
			for i, p := range pts {
				items = append(items, correction.ItemScore{ItemIndex: i, Points: p, Max: 1,
					QuestionID: fmt.Sprintf("q_%s_%d", id, i), SkillCodes: []string{codes[i]}})
			}
			if err := sub.GradeItems(items, "", true, now); err != nil {
				t.Fatal(err)
			}
			if err := mem.InsertSubmission(ctx, sub); err != nil {
				t.Fatal(err)
			}
		}
	}
	ts := terms.New(mem, mem, clock)
	diag := analytics.New(mem, mem, mem, ts).WithClock(clock.Now).WithSkillFacts(mem)
	fake := &countingAI{Fake: &ai.Fake{}}
	asm := assessments.New(mem, fake, clock, &sys.SeqIDGen{}, mem).WithPeriods(ts)
	return &fixture{svc: recovery.New(diag, asm, mem), asm: asm, mem: mem, fake: fake}
}

func TestRecoveryForFlaggedStudents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	got, err := f.svc.Generate(ctx, ana, recovery.Input{ClassID: "cls_7a", SkillCodes: []string{"ef07ci02"}})
	if err != nil {
		t.Fatal(err)
	}
	// Rascunho, atividade, fora da média, só para os sinalizados.
	if got.Status != assessment.StatusDraft || got.Kind != assessment.KindActivity || got.CountsTowardGrade() {
		t.Fatalf("status %s, tipo %s, conta %v", got.Status, got.Kind, got.CountsTowardGrade())
	}
	if strings.Join(got.StudentIDs, ",") != "s1,s2" || strings.Join(got.ClassIDs, ",") != "cls_7a" {
		t.Fatalf("alunos %v, turmas %v", got.StudentIDs, got.ClassIDs)
	}
	if got.Subject != "Ciências" || got.Grade != "7º ano" || got.Title != "Recuperação · EF07CI02" {
		t.Fatalf("disciplina %q, série %q, título %q", got.Subject, got.Grade, got.Title)
	}
	if len(got.Items) != recovery.DefaultCount {
		t.Fatalf("questões = %d", len(got.Items))
	}
	for _, it := range got.Items {
		if strings.Join(it.SkillCodes, ",") != "EF07CI02" {
			t.Fatalf("habilidade da questão = %v", it.SkillCodes)
		}
		if it.Difficulty != question.DifficultyEasy && it.Difficulty != question.DifficultyMedium {
			t.Fatalf("dificuldade = %s", it.Difficulty)
		}
	}
	// A foto do diagnóstico: quem, em que situação, com que critérios.
	r := got.Recovery
	if r == nil || r.ClassID != "cls_7a" || r.Subject != "Ciências" || r.Criteria != diagnosis.DefaultCriteria() || r.Period == "" {
		t.Fatalf("recovery = %+v", r)
	}
	var lines []string
	for _, st := range r.Students {
		lines = append(lines, fmt.Sprintf("%s:%s:%s:%.0f:%d/%d", st.StudentID, st.SkillCode, st.Status, st.Percent, st.Questions, st.Assessments))
	}
	if want := "s1:EF07CI02:difficulty:0:6/3 s2:EF07CI02:hypothesis:50:6/3"; strings.Join(lines, " ") != want {
		t.Fatalf("foto = %s\nquer %s", strings.Join(lines, " "), want)
	}
	// Gravada, e o aluno fora da lista não a vê (F2-06).
	stored, err := f.mem.FindAssessmentByID(ctx, tenant, got.ID)
	if err != nil || stored.Recovery == nil || len(stored.Recovery.Students) != 2 {
		t.Fatalf("gravada = %+v, %v", stored, err)
	}
	if !stored.VisibleTo("s1") || stored.VisibleTo("s3") {
		t.Fatal("direcionamento errado")
	}
}

func TestRecoveryChosenStudentsAndOptions(t *testing.T) {
	f := newFixture(t)
	got, err := f.svc.Generate(context.Background(), ana, recovery.Input{ClassID: "cls_7a", Subject: "Ciências",
		SkillCodes: []string{"EF07CI02"}, StudentIDs: []string{"s2"}, Count: 3, Difficulties: []question.Difficulty{question.DifficultyEasy}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.StudentIDs, ",") != "s2" || len(got.Items) != 3 || len(got.Recovery.Students) != 1 {
		t.Fatalf("alunos %v, questões %d, foto %+v", got.StudentIDs, len(got.Items), got.Recovery.Students)
	}
	// O aluno não recebe a foto (traz a situação dos colegas).
	if _, err := f.asm.Publish(context.Background(), ana, got.ID); err != nil {
		t.Fatal(err)
	}
	student := lessonplan.Actor{UserID: "s2", Role: lessonplan.RoleStudent, TenantID: tenant, Name: "Aluno s2", ClassIDs: []string{"cls_7a"}}
	seen, err := f.asm.Get(context.Background(), student, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if seen.Recovery != nil || seen.StudentIDs != nil {
		t.Fatalf("o aluno recebeu recovery=%+v student_ids=%v", seen.Recovery, seen.StudentIDs)
	}
}

// O servidor recalcula o diagnóstico: o que a tela manda não basta.
func TestRecoveryRefusals(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	in := func(mod func(*recovery.Input)) recovery.Input {
		v := recovery.Input{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}
		mod(&v)
		return v
	}
	cases := []struct {
		name   string
		who    lessonplan.Actor
		input  recovery.Input
		code   lessonplan.Code
		reason string
	}{
		{"habilidade sem ninguém sinalizado", ana, in(func(v *recovery.Input) { v.SkillCodes = []string{"EF07CI03"} }), lessonplan.CodeValidation, "not_flagged"},
		{"aluno adequado", ana, in(func(v *recovery.Input) { v.StudentIDs = []string{"s1", "s3"} }), lessonplan.CodeValidation, "not_flagged"},
		{"aluno sem correção", ana, in(func(v *recovery.Input) { v.StudentIDs = []string{"s4"} }), lessonplan.CodeValidation, "not_flagged"},
		{"aluno de outra turma", ana, in(func(v *recovery.Input) { v.StudentIDs = []string{"s9"} }), lessonplan.CodeValidation, "not_flagged"},
		{"disciplina que a turma não tem", ana, in(func(v *recovery.Input) { v.Subject = "Geografia" }), lessonplan.CodeValidation, "invalid"},
		// Beto dá Matemática na turma: em Matemática ninguém está em CI02.
		{"professor de outra disciplina", beto, in(func(v *recovery.Input) {}), lessonplan.CodeValidation, "not_flagged"},
		{"sem turma", ana, in(func(v *recovery.Input) { v.ClassID = "" }), lessonplan.CodeValidation, "required"},
		{"habilidades demais", ana, in(func(v *recovery.Input) { v.SkillCodes = []string{"A", "B", "C", "D"} }), lessonplan.CodeValidation, "invalid"},
		{"questões demais", ana, in(func(v *recovery.Input) { v.Count = 21 }), lessonplan.CodeValidation, "invalid"},
		{"coordenação não gera", coord, in(func(v *recovery.Input) {}), lessonplan.CodeForbidden, ""},
	}
	for _, c := range cases {
		_, err := f.svc.Generate(ctx, c.who, c.input)
		if lessonplan.CodeOf(err) != c.code {
			t.Errorf("%s: código %v, quer %v (%v)", c.name, lessonplan.CodeOf(err), c.code, err)
			continue
		}
		if c.reason != "" && !hasReason(err, c.reason) {
			t.Errorf("%s: motivo errado: %v", c.name, err)
		}
	}
	// Professor de outra turma não enxerga a turma no diagnóstico.
	if _, err := f.svc.Generate(ctx, caio, in(func(v *recovery.Input) { v.Subject = "Ciências" })); err == nil {
		t.Fatal("Caio (8º A) gerou recuperação na 7º A")
	}
	// Nenhuma recusa chegou à IA nem gravou avaliação.
	if f.fake.calls != 0 {
		t.Fatalf("a IA foi chamada %d vezes nas recusas", f.fake.calls)
	}
	all, err := f.mem.ListAssessments(ctx, tenant, "", ports.AssessmentFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("avaliações gravadas = %d, quer só as 3 provas", len(all))
	}
}

func hasReason(err error, reason string) bool {
	e, ok := err.(*lessonplan.Error)
	if !ok {
		return false
	}
	for _, f := range e.Fields {
		if f.Reason == reason {
			return true
		}
	}
	return false
}
