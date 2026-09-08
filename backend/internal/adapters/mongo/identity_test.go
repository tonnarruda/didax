package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestUserDirectoryAndSessions(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	u := &identity.User{
		ID: "usr_ana", Email: "ana@escola.didax", Name: "Ana",
		Role: lessonplan.RoleProfessor, TenantID: "sch_a", PasswordHash: "x",
		CreatedAt: t0,
	}
	if err := repo.InsertUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindUserByEmail(ctx, "Ana@Escola.Didax")
	if err != nil || got.ID != "usr_ana" {
		t.Fatalf("FindUserByEmail = %+v, %v", got, err)
	}
	n, err := repo.CountUsers(ctx)
	if err != nil || n != 1 {
		t.Fatalf("Count = %d %v", n, err)
	}
	s := ports.RefreshSession{TokenHash: "h1", UserID: "usr_ana", FamilyID: "f1", ExpiresAt: t0.Add(time.Hour)}
	if err := repo.InsertRefresh(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err := repo.RevokeAccess(ctx, "jti_1", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	ok, err := repo.AccessRevoked(ctx, "jti_1")
	if err != nil || !ok {
		t.Fatalf("denylist = %v %v", ok, err)
	}
}
