package classes_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-18: virada interrompida (a turma nova gravada, a antiga não marcada)
// é completada ao rodar de novo, sem criar a turma duas vezes.
func TestRolloverResumesWithoutDuplicating(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	svc := classes.New(repo, &sys.FixedClock{T: now}, &sys.SeqIDGen{}, nil)
	admin := lessonplan.Actor{UserID: "usr_adm", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}

	old, _ := classroom.New("cls_7a", "sch_a", "usr_ana", "7º A", "7º ano", "Ciências", now)
	_ = repo.InsertClass(ctx, old)
	half, _ := old.Promote("cls_8a", "8º A", "8º ano", 2027, classroom.PromoteOptions{Teachers: true}, now)
	_ = repo.InsertClass(ctx, half) // a antiga não foi gravada: a virada parou aqui

	res, err := svc.Rollover(ctx, admin, classes.RolloverInput{FromYear: 2026,
		Classes: []classes.RolloverClass{{ClassID: "cls_7a", Name: "8º A", Grade: "8º ano"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 1 || res.Created[0].ID != "cls_8a" {
		t.Fatalf("retomada = %+v", res.Created)
	}
	all, _ := repo.ListClasses(ctx, "sch_a", "")
	if len(all) != 2 {
		t.Fatalf("turmas = %d, quer 2 (sem duplicar)", len(all))
	}
	got, _ := repo.FindClassByID(ctx, "sch_a", "cls_7a")
	if got.PromotedTo != "cls_8a" {
		t.Fatalf("antiga não marcada: %+v", got)
	}
}
