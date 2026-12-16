package corrections_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F0-08: a correção guarda a questão e as habilidades da BNCC de cada item no
// momento em que é feita. Editar as habilidades da prova depois (permitido:
// não muda a correção, ver assessment.ItemsChangeGrading) não pode reescrever
// o histórico que o diagnóstico por habilidade vai ler.

type snapshotFixture struct {
	ctx    context.Context
	asmSvc *assessments.Service
	svc    *corrections.Service
	prof   lessonplan.Actor
	asm    *assessment.Assessment
	sub    *correction.Submission
}

func newSnapshotFixture(t *testing.T) snapshotFixture {
	t.Helper()
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := clsSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "5º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}

	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Frações", Subject: "Matemática", Grade: "5º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{
			{QuestionID: "q_1", Prompt: "1/2 = 2/4?", Type: "true_false", Answer: "true", Points: 1,
				SkillCodes: []string{"EF05MA03"}},
			{QuestionID: "q_2", Prompt: "Maior?", Type: "mcq", Choices: []string{"1/3", "1/2"}, Answer: "1/2", Points: 2,
				SkillCodes: []string{"EF05MA04", "EF05MA05"}},
			{Prompt: "Sem banco nem habilidade", Type: "true_false", Answer: "false", Points: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID,
		Answers: []correction.Answer{{ItemIndex: 0, Text: "Verdadeiro"}, {ItemIndex: 1, Text: "1/3"}, {ItemIndex: 2, Text: "Falso"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshotFixture{ctx: ctx, asmSvc: asmSvc, svc: svc, prof: prof, asm: asm, sub: sub}
}

func skillsOf(items []correction.ItemScore) map[int][]string {
	out := map[int][]string{}
	for _, it := range items {
		out[it.ItemIndex] = it.SkillCodes
	}
	return out
}

func TestGradingSnapshotsQuestionAndSkills(t *testing.T) {
	f := newSnapshotFixture(t)
	graded, err := f.svc.AutoGrade(f.ctx, f.prof, f.sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !graded.HasItemDetail() {
		t.Fatalf("prova só objetiva corrigida pelo gabarito deveria ter detalhe por questão: %+v", graded)
	}
	want := map[int][]string{0: {"EF05MA03"}, 1: {"EF05MA04", "EF05MA05"}, 2: nil}
	if got := skillsOf(graded.ItemScores); !reflect.DeepEqual(got, want) {
		t.Fatalf("habilidades copiadas = %v, quer %v", got, want)
	}
	if graded.ItemScores[0].QuestionID != "q_1" || graded.ItemScores[1].QuestionID != "q_2" || graded.ItemScores[2].QuestionID != "" {
		t.Fatalf("QuestionID copiado = %+v", graded.ItemScores)
	}
}

func TestEditingSkillsAfterGradingKeepsHistory(t *testing.T) {
	f := newSnapshotFixture(t)
	if _, err := f.svc.AutoGrade(f.ctx, f.prof, f.sub.ID); err != nil {
		t.Fatal(err)
	}

	// O professor troca as habilidades depois da correção (a correção em si
	// não muda, então a edição é aceita mesmo com submissão).
	items := append([]assessment.AssessmentItem(nil), f.asm.Items...)
	items[0].SkillCodes = []string{"EF05MA99"}
	items[1].SkillCodes = nil
	if _, err := f.asmSvc.Update(f.ctx, f.prof, f.asm.ID, assessments.UpdateInput{Items: &items}); err != nil {
		t.Fatalf("editar habilidades depois da correção deveria ser aceito: %v", err)
	}

	stored, err := f.svc.Get(f.ctx, f.prof, f.sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int][]string{0: {"EF05MA03"}, 1: {"EF05MA04", "EF05MA05"}, 2: nil}
	if got := skillsOf(stored.ItemScores); !reflect.DeepEqual(got, want) {
		t.Fatalf("histórico mudou com a edição da prova: %v, quer %v", got, want)
	}
}

func TestSnapshotDoesNotShareSliceWithAssessment(t *testing.T) {
	keys := []correction.ItemKey{{ItemIndex: 0, Points: 1, Answer: "true", Type: "true_false", SkillCodes: []string{"EF05MA03"}}}
	items := correction.ScoreItems(keys, []correction.Answer{{ItemIndex: 0, Text: "Verdadeiro"}}, nil, nil, nil)
	keys[0].SkillCodes[0] = "MUDOU"
	if items[0].SkillCodes[0] != "EF05MA03" {
		t.Fatalf("a cópia compartilha o slice da prova: %v", items[0].SkillCodes)
	}
}

func TestTotalGradeRefusedWhenAssessmentHasItems(t *testing.T) {
	f := newSnapshotFixture(t)
	if _, err := f.svc.AutoGrade(f.ctx, f.prof, f.sub.ID); err != nil {
		t.Fatal(err)
	}
	// Nota total digitada descartaria a nota por questão e a cópia das
	// habilidades: recusada em prova com questões (decisão de 2026-12-03).
	if _, err := f.svc.Grade(f.ctx, f.prof, f.sub.ID, 8, "ok"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("nota total em prova com questões: err=%v, quer conflict", err)
	}
	stored, err := f.svc.Get(f.ctx, f.prof, f.sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.HasItemDetail() || len(stored.ItemScores) != 3 {
		t.Fatalf("a recusa apagou o detalhe: %+v", stored.ItemScores)
	}
	// Nota fora da escala continua sendo erro de validação, antes da recusa.
	if _, err := f.svc.Grade(f.ctx, f.prof, f.sub.ID, 11, "ok"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("nota 11: err=%v, quer validation", err)
	}
}

func TestTotalGradeAllowedWhenAssessmentHasNoItems(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	clsSvc := classes.New(repo, clock, ids, nil)
	class, err := clsSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "5º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{Title: "Trabalho em papel", Subject: "Artes", Grade: "5º", ClassIDs: []string{class.ID}})
	if err != nil {
		t.Fatal(err)
	}
	sub, err := svc.Create(ctx, prof, correction.Input{AssessmentID: asm.ID, ClassID: class.ID, StudentID: class.Students[0].ID, StudentName: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	graded, err := svc.Grade(ctx, prof, sub.ID, 8, "ok")
	if err != nil || graded.HasItemDetail() {
		t.Fatalf("prova sem questões aceita nota total, sem detalhe: %+v, %v", graded, err)
	}
}

func TestDetailWithoutSnapshotVersionIsExcluded(t *testing.T) {
	// Correção anterior a F0-08: tem nota por questão, mas não tem a cópia das
	// habilidades (versão 0). Decisão de 2026-12-03: não é preenchida e fica
	// fora do diagnóstico.
	legacy := &correction.Submission{Status: correction.StatusGraded,
		ItemScores: []correction.ItemScore{{ItemIndex: 0, Points: 1, Max: 1, Source: correction.SourceAnswerKey}}}
	if legacy.HasItemDetail() {
		t.Fatal("correção antiga sem versão entrou como detalhe com cópia")
	}
	pending := &correction.Submission{Status: correction.StatusPending, DetailVersion: correction.DetailWithSnapshot,
		ItemScores: []correction.ItemScore{{ItemIndex: 0}}}
	if pending.HasItemDetail() {
		t.Fatal("submissão pendente (sugestão da IA) não é correção concluída")
	}
	total := &correction.Submission{DetailVersion: correction.DetailWithSnapshot, ItemScores: []correction.ItemScore{{ItemIndex: 0}}}
	if err := total.Grade(7, "", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if total.HasItemDetail() || total.DetailVersion != 0 {
		t.Fatalf("nota total no domínio deveria zerar o detalhe: %+v", total)
	}
}
