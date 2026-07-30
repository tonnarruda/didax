package home

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestGetHomeReturnsInitializedCollections(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	cal := calendar.New(repo, clock, &sys.SeqIDGen{})
	service := New(repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(cal, clock, &sys.SeqIDGen{}), appsettings.New(repo, clock), clock)

	got, err := service.GetHome(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Name: "Ana", Role: lessonplan.RoleProfessor})
	if err != nil {
		t.Fatalf("GetHome() erro = %v", err)
	}
	if got.ContinueItems == nil || got.Recent == nil || got.UpcomingEvents == nil || got.QuickActions == nil {
		t.Fatalf("GetHome() = %#v", got)
	}
}

func TestGetCoordinatorHome(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	cal := calendar.New(repo, clock, &sys.SeqIDGen{})
	service := New(repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(cal, clock, &sys.SeqIDGen{}), appsettings.New(repo, clock), clock)

	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	got, err := service.GetCoordinatorHome(context.Background(), coord)
	if err != nil {
		t.Fatalf("GetCoordinatorHome() = %v", err)
	}
	if got.Stats.Plans < 0 || got.RecentPlans == nil || got.RecentAssessments == nil || got.Analytics == nil {
		t.Fatalf("GetCoordinatorHome() = %#v", got)
	}

	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	if _, err := service.GetCoordinatorHome(context.Background(), prof); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor deveria receber forbidden, veio %v", err)
	}
}
