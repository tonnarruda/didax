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

func TestAvatarCicloCompleto(t *testing.T) {
	repo := memrepo.New()
	svc := appsettings.New(repo, &sys.FixedClock{T: time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)}).WithAvatars(repo)
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	celia := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_1", Name: "Célia", Role: lessonplan.RoleCoordinator}
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 1}

	if _, err := svc.Avatar(ctx, ana); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("sem foto: quer NotFound, veio %v", err)
	}
	if _, err := svc.SetAvatar(ctx, ana, jpeg); err != nil {
		t.Fatalf("SetAvatar() = %v", err)
	}
	got, err := svc.Avatar(ctx, ana)
	if err != nil || got.ContentType != "image/jpeg" {
		t.Fatalf("Avatar() = %+v, %v", got, err)
	}
	// A foto é de cada um: a coordenadora não vê a da Ana como sua.
	if _, err := svc.Avatar(ctx, celia); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro usuário: quer NotFound, veio %v", err)
	}
	if _, err := svc.SetAvatar(ctx, celia, jpeg); err != nil {
		t.Fatalf("coordenador também troca a foto: %v", err)
	}
	if err := svc.RemoveAvatar(ctx, ana); err != nil {
		t.Fatalf("RemoveAvatar() = %v", err)
	}
	if _, err := svc.Avatar(ctx, ana); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("depois de remover: quer NotFound, veio %v", err)
	}
	if err := svc.RemoveAvatar(ctx, ana); err != nil {
		t.Fatalf("remover de novo deve ser idempotente: %v", err)
	}
}

func TestAvatarRecusaAluno(t *testing.T) {
	repo := memrepo.New()
	svc := appsettings.New(repo, &sys.FixedClock{T: time.Now()}).WithAvatars(repo)
	aluno := lessonplan.Actor{UserID: "stu_1", TenantID: "sch_1", Name: "Maria", Role: lessonplan.RoleStudent}
	if _, err := svc.SetAvatar(context.Background(), aluno, []byte{0xFF, 0xD8, 0xFF}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno: quer Forbidden, veio %v", err)
	}
}
