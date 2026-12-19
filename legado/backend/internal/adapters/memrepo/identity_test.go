package memrepo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestUserDirectory(t *testing.T) {
	repo := memrepo.New()
	u := &identity.User{
		ID: "usr_ana", Email: "Ana@Escola.Didax", Name: "Ana",
		Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}
	if err := repo.InsertUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindUserByEmail(context.Background(), "ana@escola.didax")
	if err != nil || got.ID != "usr_ana" {
		t.Fatalf("FindUserByEmail = %+v, %v", got, err)
	}
	if _, err := repo.FindUserByID(context.Background(), "usr_ana"); err != nil {
		t.Fatal(err)
	}
	n, err := repo.CountUsers(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("Count = %d, %v", n, err)
	}
	u.Name = "Prof. Ana"
	if err := repo.UpdateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertUser(context.Background(), u); err == nil {
		t.Fatal("duplicata deveria falhar")
	}
}

func TestRefreshStore(t *testing.T) {
	repo := memrepo.New()
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	s := ports.RefreshSession{TokenHash: "h1", UserID: "usr_ana", FamilyID: "fam_1", ExpiresAt: now.Add(time.Hour)}
	if err := repo.InsertRefresh(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindRefresh(context.Background(), "h1")
	if err != nil || got.UserID != "usr_ana" {
		t.Fatalf("FindRefresh = %+v, %v", got, err)
	}
	if err := repo.RevokeRefresh(context.Background(), "h1", now); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.FindRefresh(context.Background(), "h1")
	if got.RevokedAt == nil {
		t.Fatal("deveria estar revogado")
	}
	if err := repo.RevokeAccess(context.Background(), "jti_1", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	ok, err := repo.AccessRevoked(context.Background(), "jti_1")
	if err != nil || !ok {
		t.Fatalf("denylist = %v, %v", ok, err)
	}
}
