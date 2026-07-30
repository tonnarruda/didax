package library

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestSearchReturnsEmptyUnifiedList(t *testing.T) {
	repo := memrepo.New()
	items, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, LibraryQuery{Limit: 10})
	if err != nil {
		t.Fatalf("Search() erro = %v", err)
	}
	if items == nil || len(items) != 0 {
		t.Fatalf("items = %#v", items)
	}
}

func TestSearchRejectsInvalidLimit(t *testing.T) {
	repo := memrepo.New()
	if _, err := New(repo, repo, repo).Search(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, LibraryQuery{Limit: 101}); err == nil {
		t.Fatal("Search() deveria rejeitar limite inválido")
	}
}
