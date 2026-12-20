package seed

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
)

func TestEnsureDemoCampusLinksStudentUser(t *testing.T) {
	store := memory.New()
	ctx := context.Background()
	if err := Demo(ctx, store); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDemoCampus(ctx, store); err != nil {
		t.Fatal(err)
	}
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	aluno, err := store.FindUserByTenantEmail(ctx, demo.ID, "aluno@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	students, err := store.ListStudents(ctx, demo.ID)
	if err != nil {
		t.Fatal(err)
	}
	linked := false
	for _, item := range students {
		if item.UserID == aluno.ID {
			linked = true
		}
	}
	if !linked {
		t.Fatal("aluno demo precisa estar ligado ao cadastro da turma")
	}
	if err := EnsureDemoCampus(ctx, store); err != nil {
		t.Fatal(err)
	}
}
