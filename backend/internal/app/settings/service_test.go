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
