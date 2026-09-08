package home_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/home"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func baseHomeService(t *testing.T) (*home.Service, context.Context, lessonplan.Actor) {
	t.Helper()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	svc := home.New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo),
		aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	return svc, context.Background(), ana
}

func TestGetHomeInvalidActor(t *testing.T) {
	svc, ctx, _ := baseHomeService(t)
	bad := lessonplan.Actor{UserID: "u", Role: lessonplan.RoleProfessor}
	if _, err := svc.GetHome(ctx, bad); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("actor inválido: %v", err)
	}
}

type failPlansList struct {
	*memrepo.Repo
	err error
}

func (f failPlansList) List(context.Context, lessonplan.Actor, lessonplan.Query) (*lessonplan.Page, error) {
	return nil, f.err
}

type failAssessmentsList struct {
	ports.AssessmentRepository
	err error
}

func (f failAssessmentsList) ListAssessments(context.Context, string, string, ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	return nil, f.err
}

type failMaterialsList struct {
	ports.MaterialRepository
	err error
}

func (f failMaterialsList) ListMaterials(context.Context, string, string, ports.MaterialFilter) ([]*material.Material, error) {
	return nil, f.err
}

func TestGetHomePropagatesListErrors(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	ctx := context.Background()
	boom := errors.New("repo down")

	planFail := home.New(failPlansList{Repo: repo, err: boom}, repo, repo, repo, repo, cal,
		reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	if _, err := planFail.GetHome(ctx, ana); !errors.Is(err, boom) {
		t.Fatalf("plans fail: %v", err)
	}

	assessFail := home.New(repo, failAssessmentsList{AssessmentRepository: repo, err: boom}, repo, repo, repo, cal,
		reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	if _, err := assessFail.GetHome(ctx, ana); !errors.Is(err, boom) {
		t.Fatalf("assessments fail: %v", err)
	}

	matFail := home.New(repo, repo, failMaterialsList{MaterialRepository: repo, err: boom}, repo, repo, cal,
		reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	if _, err := matFail.GetHome(ctx, ana); !errors.Is(err, boom) {
		t.Fatalf("materials fail: %v", err)
	}
}

type failSettingsGet struct {
	ports.SettingsRepository
	err error
}

func (f failSettingsGet) GetSettings(context.Context, string, string) (*domainsettings.Settings, error) {
	return nil, f.err
}

func TestGetHomeSettingsError(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	boom := errors.New("settings down")
	svc := home.New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo),
		aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(failSettingsGet{SettingsRepository: repo, err: boom}, clock), clock)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	if _, err := svc.GetHome(context.Background(), ana); !errors.Is(err, boom) {
		t.Fatalf("settings fail: %v", err)
	}
}

func TestGetHomeMixedDraftsAndRecentLimit(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	svc := home.New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo),
		aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	ctx := context.Background()

	for i := 0; i < 7; i++ {
		clock.Advance(time.Minute)
		if _, err := plansSvc.Create(ctx, ana, plans.CreateInput{
			Info: lessonplan.Info{Title: "Plano", Subject: "História", Grade: "9º ano", DurationMinutes: 50},
			Content: lessonplan.Content{
				Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
				Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}

	got, err := svc.GetHome(ctx, ana)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ContinueItems) != 5 {
		t.Fatalf("continue_items = %d, quer no máximo 5", len(got.ContinueItems))
	}
	if len(got.Recent) != 5 {
		t.Fatalf("recent = %d, quer no máximo 5", len(got.Recent))
	}
}

func TestGetCoordinatorHomePlansListError(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	boom := errors.New("list down")
	svc := home.New(failPlansList{Repo: repo, err: boom}, repo, repo, repo, repo, cal,
		reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "c", Role: lessonplan.RoleCoordinator}
	if _, err := svc.GetCoordinatorHome(context.Background(), coord); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestGetCoordinatorHomeAssessmentsListError(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	boom := errors.New("assess down")
	svc := home.New(repo, failAssessmentsList{AssessmentRepository: repo, err: boom}, repo, repo, repo, cal,
		reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "c", Role: lessonplan.RoleCoordinator}
	if _, err := svc.GetCoordinatorHome(context.Background(), coord); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestGetCoordinatorHomeWithoutClassesRepo(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	svc := home.New(repo, repo, repo, nil, repo, cal, reports.New(repo, repo, repo),
		aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "c", Role: lessonplan.RoleCoordinator}
	got, err := svc.GetCoordinatorHome(context.Background(), coord)
	if err != nil {
		t.Fatal(err)
	}
	if got.Stats.Classes != 0 {
		t.Fatalf("classes = %d, quer 0 sem repo", got.Stats.Classes)
	}
}
