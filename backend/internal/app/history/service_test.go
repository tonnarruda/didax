package history_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestDirectorReadsAndTeacherIsRefused(t *testing.T) {
	store := memory.New()
	clock := sys.FixedClock{T: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)}
	svc := history.New(store, campus.New(store, auth.New(store, clock), clock), clock)
	ctx := context.Background()
	actor := campus.Actor{TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	if err := svc.Record(ctx, actor, "calendario.alterar", "Aula de frações", []string{"c1"}, nil); err != nil {
		t.Fatal(err)
	}
	director := campus.Actor{TenantID: actor.TenantID, UserID: "u-dir", Role: identity.RoleDirector, Name: "Direção"}
	items, err := svc.List(ctx, director, history.Filter{Days: 30})
	if err != nil || len(items) != 1 {
		t.Fatalf("diretor = %+v %v", items, err)
	}
	if _, err := svc.List(ctx, actor, history.Filter{Days: 30}); !errors.Is(err, history.ErrForbidden) {
		t.Fatalf("professor = %v", err)
	}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleDirector, Name: "Bruno"}
	hidden, err := svc.List(ctx, other, history.Filter{Days: 30})
	if err != nil || len(hidden) != 0 {
		t.Fatalf("outra escola = %+v %v", hidden, err)
	}
}
