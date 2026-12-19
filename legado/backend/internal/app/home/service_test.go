package home

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestGetHomeReturnsInitializedCollections(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	ana := lessonplan.Actor{TenantID: "t", UserID: "u", Name: "Ana", Role: lessonplan.RoleProfessor}
	ctx := context.Background()

	draft, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Rascunho", Subject: "História", Grade: "9º ano", DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	published, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Publicado", Subject: "História", Grade: "9º ano", DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	coord := lessonplan.Actor{TenantID: "t", UserID: "c", Name: "C", Role: lessonplan.RoleCoordinator}
	if _, err := plansSvc.SubmitForReview(ctx, ana, published.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.Approve(ctx, coord, published.ID); err != nil {
		t.Fatal(err)
	}

	got, err := service.GetHome(ctx, ana)
	if err != nil {
		t.Fatalf("GetHome() erro = %v", err)
	}
	if got.ContinueItems == nil || got.Recent == nil || got.UpcomingEvents == nil || got.QuickActions == nil {
		t.Fatalf("GetHome() = %#v", got)
	}
	if len(got.ContinueItems) != 1 || got.ContinueItems[0].ID != draft.ID {
		t.Fatalf("continue_items = %+v, quer só rascunho", got.ContinueItems)
	}
	foundPublished := false
	for _, item := range got.Recent {
		if item.ID == published.ID {
			foundPublished = true
		}
	}
	if !foundPublished {
		t.Fatalf("recent deveria incluir publicado: %+v", got.Recent)
	}
}

func TestGetCoordinatorHome(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, nil)
	classesSvc := classes.New(repo, clock, ids, slog.New(slog.NewTextHandler(io.Discard, nil)))
	matSvc := materials.New(repo, &ai.Fake{}, clock, ids)
	corrSvc := corrections.New(repo, &ai.Fake{}, clock, ids, nil, nil, nil)
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo).WithClock(clock.Now), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)

	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_bruno", Name: "Bruno", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	admin := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_root", Name: "Admin", Role: lessonplan.RoleAdmin}
	ctx := context.Background()

	plan, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Plano Ana", Subject: "História", Grade: "9º ano", DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatalf("Create plan: %v", err)
	}
	// Enviado para aprovação: rascunho não enviado fica oculto da coordenação.
	if _, err := plansSvc.SubmitForReview(ctx, ana, plan.ID); err != nil {
		t.Fatalf("SubmitForReview: %v", err)
	}
	cls, err := classesSvc.Create(ctx, classestest.Admin(ana), classes.CreateInput{TeacherID: ana.UserID, Name: "9º A"})
	if err != nil {
		t.Fatalf("Create class: %v", err)
	}
	// Indicadores (F1-08): só avaliação publicada de uma turma conta.
	assessmentDoc, err := assessSvc.Create(ctx, bruno, assessments.CreateInput{
		Title: "Prova Bruno", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{cls.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Explique.", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatalf("Create assessment: %v", err)
	}
	if _, err := assessSvc.Publish(ctx, bruno, assessmentDoc.ID); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if _, err := matSvc.Create(ctx, ana, material.Input{Title: "Slides Ana", Type: material.TypeSlides}); err != nil {
		t.Fatalf("Create material: %v", err)
	}
	sub, err := corrSvc.Create(ctx, bruno, correction.Input{
		AssessmentID: assessmentDoc.ID, ClassID: cls.ID, StudentID: "s1", StudentName: "Aluno",
	})
	if err != nil {
		t.Fatalf("Create submission: %v", err)
	}
	if _, err := corrSvc.Grade(ctx, bruno, sub.ID, 8, "ok"); err != nil {
		t.Fatalf("Grade: %v", err)
	}

	got, err := service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatalf("GetCoordinatorHome() = %v", err)
	}
	if got.Stats.Plans != 1 || got.Stats.Assessments != 1 || got.Stats.Materials == nil || *got.Stats.Materials != 1 {
		t.Fatalf("stats = %+v, quer plans=1 assessments=1 materials=1", got.Stats)
	}
	if len(got.RecentPlans) != 1 || got.RecentPlans[0].ID != plan.ID || got.RecentPlans[0].Title != "Plano Ana" {
		t.Fatalf("recent_plans = %+v", got.RecentPlans)
	}
	if got.RecentPlans[0].OwnerID != ana.UserID {
		t.Fatalf("recent plan owner = %q", got.RecentPlans[0].OwnerID)
	}
	if len(got.RecentAssessments) != 1 || got.RecentAssessments[0].ID != assessmentDoc.ID {
		t.Fatalf("recent_assessments = %+v", got.RecentAssessments)
	}
	if got.RecentAssessments[0].OwnerID != bruno.UserID || got.RecentAssessments[0].Title != "Prova Bruno" {
		t.Fatalf("recent assessment = %+v", got.RecentAssessments[0])
	}

	if _, err := service.GetCoordinatorHome(ctx, admin); err != nil {
		t.Fatalf("admin deveria acessar home do coordenador: %v", err)
	}

	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	if _, err := service.GetCoordinatorHome(ctx, prof); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor deveria receber forbidden, veio %v", err)
	}
}

func TestGetCoordinatorHomeRecentLimitIsFive(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, nil)
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)

	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()

	for i := 0; i < 6; i++ {
		title := "Plano " + string(rune('A'+i))
		p, err := plansSvc.Create(ctx, ana, plans.CreateInput{
			Info: lessonplan.Info{Title: title, Subject: "História", Grade: "9º ano", DurationMinutes: 50},
			Content: lessonplan.Content{
				Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
				Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
			},
		})
		if err != nil {
			t.Fatalf("Create plan %d: %v", i, err)
		}
		// Enviado: rascunho não enviado fica oculto da coordenação.
		if _, err := plansSvc.SubmitForReview(ctx, ana, p.ID); err != nil {
			t.Fatalf("SubmitForReview %d: %v", i, err)
		}
		if _, err := assessSvc.Create(ctx, ana, assessments.CreateInput{
			Title: "Prova " + string(rune('A'+i)), Subject: "Matemática", Grade: "5º ano",
			Items: []assessment.AssessmentItem{{Prompt: "Explique.", Type: "open", Points: 1}},
		}); err != nil {
			t.Fatalf("Create assessment %d: %v", i, err)
		}
	}

	got, err := service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatalf("GetCoordinatorHome: %v", err)
	}
	if got.Stats.Plans != 6 || got.Stats.Assessments != 6 {
		t.Fatalf("stats = %+v, quer 6/6", got.Stats)
	}
	if len(got.RecentPlans) != 5 {
		t.Fatalf("recent_plans len = %d, quer 5", len(got.RecentPlans))
	}
	if len(got.RecentAssessments) != 5 {
		t.Fatalf("recent_assessments len = %d, quer 5", len(got.RecentAssessments))
	}
}

type failMaterials struct {
	ports.MaterialRepository
	err error
}

func (f failMaterials) ListMaterials(context.Context, string, string, ports.MaterialFilter) ([]*material.Material, error) {
	return nil, f.err
}

type failClasses struct {
	ports.ClassRepository
	err error
}

func (f failClasses) ListClasses(context.Context, string, string) ([]*classroom.Class, error) {
	return nil, f.err
}

func TestGetCoordinatorHomePropagatesListErrors(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()
	boom := errors.New("repo down")

	matFail := New(repo, repo, failMaterials{MaterialRepository: repo, err: boom}, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	if _, err := matFail.GetCoordinatorHome(ctx, coord); !errors.Is(err, boom) {
		t.Fatalf("materials fail: err = %v", err)
	}
}

func TestGetStudentHome(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	classesSvc := classes.New(repo, clock, ids, slog.New(slog.NewTextHandler(io.Discard, nil)))
	corrSvc := corrections.New(repo, &ai.Fake{}, clock, ids, nil, nil, nil)
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)

	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	ctx := context.Background()

	class, err := classesSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "9º A", Subject: "Mat", Grade: "9º"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classesSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID

	asm, err := assessSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova 1", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := assessSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}
	sub, err := corrSvc.Create(ctx, prof, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID, StudentID: stuID, StudentName: "Maria",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := corrSvc.Grade(ctx, prof, sub.ID, 8.5, "Bom"); err != nil {
		t.Fatal(err)
	}
	if _, err := cal.Create(ctx, prof, calendar.CreateInput{
		Title: "Prova amanhã", Kind: "avaliacao",
		StartsAt: clock.Now().Add(24 * time.Hour), EndsAt: clock.Now().Add(25 * time.Hour),
		ClassID: class.ID,
	}); err != nil {
		t.Fatal(err)
	}
	_ = plansSvc

	stu := lessonplan.Actor{TenantID: "sch_a", UserID: stuID, Name: "Maria", Role: lessonplan.RoleStudent}
	got, err := service.GetStudentHome(ctx, stu)
	if err != nil {
		t.Fatalf("GetStudentHome() = %v", err)
	}
	if got.Stats.Classes != 1 || got.Stats.Assessments != 1 || got.Stats.Grades != 1 {
		t.Fatalf("stats = %+v, quer classes=1 assessments=1 grades=1", got.Stats)
	}
	if len(got.RecentAssessments) != 1 || got.RecentAssessments[0].ID != asm.ID {
		t.Fatalf("recent_assessments = %+v", got.RecentAssessments)
	}
	if len(got.RecentGrades) != 1 || got.RecentGrades[0].ID != sub.ID {
		t.Fatalf("recent_grades = %+v", got.RecentGrades)
	}
	if got.RecentGrades[0].AssessmentTitle != "Prova 1" {
		t.Fatalf("assessment_title = %q, quer Prova 1", got.RecentGrades[0].AssessmentTitle)
	}
	if got.UpcomingEvents == nil {
		t.Fatal("upcoming_events não deveria ser nil")
	}

	if _, err := service.GetStudentHome(ctx, prof); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor deveria receber forbidden, veio %v", err)
	}
}

// avgOf lê a média, que é nula quando não há nota.
func avgOf(v *float64) float64 {
	if v == nil {
		return -1
	}
	return *v
}

func TestCoordinatorQueueIgnoresRecencyWindowAndTrash(t *testing.T) {
	// M2: a fila era filtrada dentro dos 50 planos editados mais recentemente
	// (um plano enviado sumia depois de 50 edições na escola), e lixeira e
	// arquivados entravam em "recentes" e no total.
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()

	newPlan := func(title string) *lessonplan.Plan {
		p, err := plansSvc.Create(ctx, ana, plans.CreateInput{
			Info: lessonplan.Info{Title: title, Subject: "História", Grade: "9º ano", DurationMinutes: 50},
			Content: lessonplan.Content{
				Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
				Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	submitted := newPlan("Enviado primeiro")
	if _, err := plansSvc.SubmitForReview(ctx, ana, submitted.ID); err != nil {
		t.Fatal(err)
	}
	// Rascunho não enviado é oculto da coordenação; para os 55 continuarem
	// visíveis a ela (e pressionarem a janela de recência) sem entrar na fila,
	// são enviados e aprovados.
	approve := func(p *lessonplan.Plan) {
		if _, err := plansSvc.SubmitForReview(ctx, ana, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := plansSvc.Approve(ctx, coord, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 55; i++ {
		clock.T = clock.T.Add(time.Minute) // editados depois do enviado
		approve(newPlan(fmt.Sprintf("Rascunho %02d", i)))
	}
	clock.T = clock.T.Add(time.Minute)
	trashed := newPlan("Vai para a lixeira")
	approve(trashed) // visível à coordenação, para só a lixeira o excluir
	if _, err := plansSvc.Trash(ctx, ana, trashed.ID); err != nil {
		t.Fatal(err)
	}

	got, err := service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.PendingApprovals) != 1 || got.PendingApprovals[0].ID != submitted.ID {
		t.Fatalf("fila = %+v; quer só %q", got.PendingApprovals, submitted.Info.Title)
	}
	for _, r := range got.RecentPlans {
		if r.ID == trashed.ID {
			t.Fatal("plano na lixeira apareceu em recentes")
		}
	}
	if got.Stats.Plans != 56 {
		t.Fatalf("total de planos = %d; quer 56 (sem a lixeira)", got.Stats.Plans)
	}
}
