package settings_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestGetDefaultsAndUpdate(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	got, err := svc.Get(context.Background(), actor)
	if err != nil || got.Locale != "pt-BR" {
		t.Fatalf("Get() = %+v, %v", got, err)
	}
	locale := "en-US"
	got, err = svc.Update(context.Background(), actor, settings.Patch{Locale: &locale})
	if err != nil || got.Locale != locale {
		t.Fatalf("Update() = %+v, %v", got, err)
	}
}

func TestUpdateRejectsInvalidLocale(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	bad := "invalid"
	if _, err := svc.Update(context.Background(), actor, settings.Patch{Locale: &bad}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestUpdateQuickActionsAndNotifications(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	actions := []string{"create_plan", "view_calendar"}
	notifyEvents := false
	notifyGrades := false
	got, err := svc.Update(context.Background(), actor, settings.Patch{
		QuickActions: &actions, NotifyEvents: &notifyEvents, NotifyGrades: &notifyGrades,
	})
	if err != nil || len(got.QuickActions) != 2 || got.NotifyEvents || got.NotifyGrades {
		t.Fatalf("Update() = %+v, %v", got, err)
	}
}

func TestGetRejectsInvalidActor(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Now()})
	if _, err := svc.Get(context.Background(), lessonplan.Actor{TenantID: "sch_1", Role: lessonplan.RoleProfessor}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Get() = %v", err)
	}
}

func TestUpdateRejectsEmptyDisplayName(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	empty := "  "
	if _, err := svc.Update(context.Background(), actor, settings.Patch{DisplayName: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestUpdateRejectsDuplicateQuickActions(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	actions := []string{"create_plan", "create_plan"}
	if _, err := svc.Update(context.Background(), actor, settings.Patch{QuickActions: &actions}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestUpdateRejectsInvalidActor(t *testing.T) {
	svc := appsettings.New(memrepo.New(), &sys.FixedClock{T: time.Now()})
	locale := "pt-BR"
	if _, err := svc.Update(context.Background(), lessonplan.Actor{TenantID: "sch_1", Role: lessonplan.RoleProfessor}, settings.Patch{Locale: &locale}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}
