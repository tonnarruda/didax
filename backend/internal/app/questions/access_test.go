package questions_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F0-05: o banco de questões segue a mesma regra dos outros conteúdos. Antes,
// coordenação e administração não viam as questões dos professores.
func TestQuestionAccessFollowsContentRules(t *testing.T) {
	ctx := context.Background()
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{})
	ana := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	bia := lessonplan.Actor{UserID: "usr_bia", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	admin := lessonplan.Actor{UserID: "usr_adm", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
	other := lessonplan.Actor{UserID: "usr_x", Role: lessonplan.RoleCoordinator, TenantID: "sch_b"}

	q, err := svc.Create(ctx, ana, newQuestion())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, bia, newQuestion()); err != nil {
		t.Fatal(err)
	}

	count := func(actor lessonplan.Actor) int {
		t.Helper()
		items, err := svc.List(ctx, actor, questions.ListFilter{})
		if err != nil {
			t.Fatal(err)
		}
		return len(items)
	}
	if n := count(ana); n != 1 {
		t.Fatalf("professora vê só as dela: %d, quer 1", n)
	}
	if n := count(coord); n != 2 {
		t.Fatalf("coordenação vê o banco da escola: %d, quer 2", n)
	}
	if n := count(admin); n != 2 {
		t.Fatalf("administração vê o banco da escola: %d, quer 2", n)
	}
	if n := count(other); n != 0 {
		t.Fatalf("coordenação de outra escola: %d, quer 0", n)
	}

	if _, err := svc.Get(ctx, coord, q.ID); err != nil {
		t.Fatalf("coordenação abre a questão da Ana: %v", err)
	}
	if _, err := svc.Get(ctx, bia, q.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra professora: err=%v, quer not_found", err)
	}
	prompt := "Editado"
	if _, err := svc.Update(ctx, coord, q.ID, questions.UpdateInput{Prompt: &prompt}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação editando: err=%v, quer forbidden", err)
	}
	if _, err := svc.Update(ctx, admin, q.ID, questions.UpdateInput{Prompt: &prompt}); err != nil {
		t.Fatalf("administração edita questão da escola: %v", err)
	}
	if _, err := svc.Get(ctx, other, q.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola: err=%v, quer not_found", err)
	}
}
