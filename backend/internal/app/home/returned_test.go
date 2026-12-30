package home

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// O plano devolvido fica na tela inicial até o professor reenviar (F-03).
func TestHomeReturnedPlans(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	svc := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	beto := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_beto", Name: "Beto", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()
	count := func(ctx context.Context, who lessonplan.Actor) []ReturnedPlan {
		t.Helper()
		r, err := svc.GetHome(ctx, who)
		if err != nil {
			t.Fatal(err)
		}
		return r.ReturnedPlans
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	p, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Frações", Subject: "Matemática", Grade: "5º ano", DurationMinutes: 50},
		Content: lessonplan.Content{Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}}},
	})
	must(err)
	if got := count(ctx, ana); got == nil || len(got) != 0 {
		t.Fatalf("rascunho nunca enviado = %+v", got)
	}
	_, err = plansSvc.SubmitForReview(ctx, ana, p.ID)
	must(err)
	_, err = plansSvc.ReturnForRevision(ctx, coord, p.ID, plans.ReviewInput{Comment: "Faltou a avaliação"})
	must(err)
	got := count(ctx, ana)
	if len(got) != 1 || got[0].ID != p.ID || got[0].Title != "Frações" || got[0].Comment != "Faltou a avaliação" || !got[0].ReturnedAt.Equal(clock.T) {
		t.Fatalf("devolvido = %+v", got)
	}
	if n := len(count(ctx, beto)); n != 0 {
		t.Fatalf("outro professor vê %d", n)
	}
	off := school.WithModules(ctx, school.School{Modules: []school.Module{school.ModuleCorrecao}})
	if n := len(count(off, ana)); n != 0 {
		t.Fatalf("sem o recurso de planos = %d", n)
	}
	_, err = plansSvc.SubmitForReview(ctx, ana, p.ID)
	must(err)
	if n := len(count(ctx, ana)); n != 0 {
		t.Fatalf("reenviado = %d", n)
	}
}
