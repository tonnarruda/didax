package credits_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*credits.Service, campus.Actor, campus.Actor, campus.Actor, campus.Actor) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive,
		CreditQuota: 20, CreditMode: "active",
	})
	clock := sys.FixedClock{T: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)}
	svc := credits.New(store, campus.New(store, auth.New(store, clock), clock), clock)
	teacher := campus.Actor{TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	coord := campus.Actor{TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", UserID: "u-celia", Role: identity.RoleCoordinator, Name: "Célia"}
	director := campus.Actor{TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", UserID: "u-dir", Role: identity.RoleDirector, Name: "Direção"}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleCoordinator, Name: "Bruno"}
	_ = store.InsertSchool(ctx, school.School{ID: other.TenantID, Slug: "outra", Name: "Outra", Status: school.StatusActive, CreditQuota: 5, CreditMode: "shadow"})
	return svc, teacher, coord, director, other
}

func TestCreditsCapConsumeAndTeacherBlind(t *testing.T) {
	svc, teacher, coord, director, other := setup(t)
	ctx := context.Background()
	if _, err := svc.View(ctx, teacher); !errors.Is(err, credits.ErrForbidden) {
		t.Fatalf("professor viu saldo = %v", err)
	}
	view, err := svc.View(ctx, coord)
	if err != nil || view.Quota != 20 {
		t.Fatalf("coordenação = %+v %v", view, err)
	}
	if err := svc.SetCap(ctx, coord, teacher.UserID, 3); err != nil {
		t.Fatal(err)
	}
	if err := svc.Consume(ctx, teacher, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.Consume(ctx, teacher, 2); !errors.Is(err, credits.ErrBlocked) {
		t.Fatalf("teto = %v", err)
	}
	if err := svc.Transfer(ctx, coord, teacher.UserID, "u-bia", 1); err != nil {
		t.Fatal(err)
	}
	dir, err := svc.View(ctx, director)
	if err != nil || dir.Used == 0 {
		t.Fatalf("diretor = %+v %v", dir, err)
	}
	if err := svc.SetCap(ctx, director, teacher.UserID, 10); !errors.Is(err, credits.ErrForbidden) {
		t.Fatalf("diretor geriu crédito = %v", err)
	}
	hidden, err := svc.View(ctx, other)
	if err != nil || hidden.Used != 0 {
		t.Fatalf("outra escola = %+v %v", hidden, err)
	}
}
