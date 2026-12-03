package reports

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// countingRepo conta as leituras do banco que o resumo faz.
type countingRepo struct {
	*memrepo.Repo
	classes, submissions, assessments int
}

func (c *countingRepo) ListClasses(ctx context.Context, t, o string) ([]*classroom.Class, error) {
	c.classes++
	return c.Repo.ListClasses(ctx, t, o)
}
func (c *countingRepo) ListSubmissions(ctx context.Context, t, o string, f ports.CorrectionFilter) ([]*correction.Submission, error) {
	c.submissions++
	return c.Repo.ListSubmissions(ctx, t, o, f)
}
func (c *countingRepo) ListAssessments(ctx context.Context, t, o string, f ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	c.assessments++
	return c.Repo.ListAssessments(ctx, t, o, f)
}

// F1-01: a tela da direção lê o banco uma vez, não importa quantas turmas; e
// o resumo de cada turma é idêntico ao que Relatórios mostra para ela.
func TestSchoolBreakdownReadsOnceAndMatchesSummary(t *testing.T) {
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	const classes = 40
	for i := range classes {
		c, _ := classroom.New(fmt.Sprintf("cls_%02d", i), "sch_a", "usr_ana", fmt.Sprintf("Turma %02d", i), "7º ano", "Ciências", now)
		if i == 0 {
			_ = c.SetStatus(classroom.StatusEnded, now)
		}
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
		asm := &assessment.Assessment{ID: fmt.Sprintf("asm_%02d", i), TenantID: "sch_a", OwnerID: "usr_ana", Title: fmt.Sprintf("Prova %02d", i),
			ClassIDs: []string{c.ID}, Status: assessment.StatusPublished, CreatedAt: now, UpdatedAt: now}
		if err := mem.InsertAssessment(ctx, asm); err != nil {
			t.Fatal(err)
		}
		for j := range 3 {
			score := float64((i+j)%10) + 0.5
			sub := &correction.Submission{ID: fmt.Sprintf("sub_%02d_%d", i, j), TenantID: "sch_a", OwnerID: "usr_ana", AssessmentID: asm.ID,
				ClassID: c.ID, StudentID: fmt.Sprintf("stu_%02d_%d", i, j), StudentName: "Aluno", Status: correction.StatusGraded, Score: &score,
				CreatedAt: now, UpdatedAt: now.Add(time.Duration(i*3+j) * time.Minute)}
			if err := mem.InsertSubmission(ctx, sub); err != nil {
				t.Fatal(err)
			}
		}
	}
	repo := &countingRepo{Repo: mem}
	svc := New(repo, repo, repo)
	director := lessonplan.Actor{UserID: "usr_dir", Name: "Dir.", Role: lessonplan.RoleDirector, TenantID: "sch_a"}

	school, perClass, list, err := svc.SchoolBreakdown(ctx, director)
	if err != nil {
		t.Fatal(err)
	}
	if repo.classes != 1 || repo.submissions != 1 || repo.assessments != 1 {
		t.Fatalf("leituras com %d turmas: turmas %d, envios %d, avaliações %d; quer 1 de cada", classes, repo.classes, repo.submissions, repo.assessments)
	}
	if len(list) != classes || len(perClass) != classes {
		t.Fatalf("turmas = %d, resumos = %d", len(list), len(perClass))
	}
	// Mesmos números de Relatórios: escola (sem a encerrada) e cada turma.
	want, _ := svc.Summary(ctx, director, "")
	if !reflect.DeepEqual(school, want) {
		t.Fatalf("escola: %+v, Relatórios: %+v", school, want)
	}
	for _, c := range list {
		one, _ := svc.Summary(ctx, director, c.ID)
		if !reflect.DeepEqual(perClass[c.ID], one) {
			t.Fatalf("turma %s: %+v, Relatórios: %+v", c.ID, perClass[c.ID], one)
		}
	}
}
