package notifications

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type correctionRepo struct{ pending []*correction.Submission }

func (*correctionRepo) InsertSubmission(context.Context, *correction.Submission) error { return nil }
func (*correctionRepo) UpdateSubmission(context.Context, *correction.Submission) error { return nil }
func (*correctionRepo) FindSubmissionByID(context.Context, string, string) (*correction.Submission, error) {
	return nil, nil
}
func (r *correctionRepo) ListSubmissions(context.Context, string, string, ports.CorrectionFilter) ([]*correction.Submission, error) {
	return r.pending, nil
}

func TestListIncludesPendingCorrections(t *testing.T) {
	repo := &correctionRepo{pending: []*correction.Submission{{ID: "sub_1"}, {ID: "sub_2"}}}
	items, err := New(nil, repo, nil, &sys.FixedClock{T: time.Now()}).List(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor})
	if err != nil {
		t.Fatalf("List() erro = %v", err)
	}
	if len(items) != 1 || !strings.HasPrefix(items[0].ID, "pending-corrections-") {
		t.Fatalf("items = %#v", items)
	}
}

func TestListWithoutPendingCorrections(t *testing.T) {
	repo := &correctionRepo{pending: nil}
	items, err := New(nil, repo, nil, &sys.FixedClock{T: time.Now()}).List(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("items = %#v", items)
	}
}

func TestListIncludesCalendarEvents(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	calSvc := calendar.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Role: lessonplan.RoleProfessor}
	_, err := calSvc.Create(context.Background(), actor, calendar.CreateInput{
		Title: "Reunião", Kind: calevent.KindMeeting, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := New(calSvc, &correctionRepo{}, nil, &sys.FixedClock{T: now}).List(context.Background(), actor)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "event-evt_1" {
		t.Fatalf("items = %#v", items)
	}
}

func TestListRejectsInvalidActor(t *testing.T) {
	_, err := New(nil, &correctionRepo{}, nil, &sys.FixedClock{T: time.Now()}).List(context.Background(), lessonplan.Actor{TenantID: "t", Role: lessonplan.RoleProfessor})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("List() = %v", err)
	}
}

func TestListIncludesReturnedPlans(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	repo := memrepo.New()
	actor := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	plan, err := lessonplan.NewPlan("lp_1", actor, lessonplan.OriginManual,
		lessonplan.Info{Title: "Aula", Subject: "História", Grade: "9º", DurationMinutes: 50},
		lessonplan.Content{Objectives: []string{"O"}, Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}}},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.ReturnForRevision("inclua a BNCC", nil, "usr_coord", now); err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(context.Background(), plan); err != nil {
		t.Fatal(err)
	}

	items, err := New(nil, &correctionRepo{}, repo, &sys.FixedClock{T: now}).List(context.Background(), actor)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !strings.HasPrefix(items[0].ID, "plan-returned-lp_1-") {
		t.Fatalf("items = %#v", items)
	}
	if items[0].Body != "inclua a BNCC" {
		t.Fatalf("body = %q", items[0].Body)
	}
}

func TestPendingCorrectionsLightsUpAgainAfterNewSubmission(t *testing.T) {
	// M5: com ID fixo, ler "Correções pendentes" uma vez apagava o aviso para
	// sempre; envios novos não acendiam mais o sino.
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	repo := memrepo.New()
	actor := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	subs := &correctionRepo{pending: []*correction.Submission{{ID: "sub_1", CreatedAt: now}}}
	svc := New(nil, subs, nil, &sys.FixedClock{T: now})
	svc.reads = repo

	items, _ := svc.List(context.Background(), actor)
	if err := svc.MarkRead(context.Background(), actor, items[0].ID); err != nil {
		t.Fatal(err)
	}
	if items, _ := svc.List(context.Background(), actor); !items[0].Read {
		t.Fatal("marcar como lida não valeu")
	}

	subs.pending = append(subs.pending, &correction.Submission{ID: "sub_2", CreatedAt: now.Add(time.Hour)})
	items, _ = svc.List(context.Background(), actor)
	if len(items) != 1 || items[0].Read {
		t.Fatalf("envio novo deveria acender o sino: %#v", items)
	}
}

func TestSecondReturnArrivesUnreadAndResubmitClearsIt(t *testing.T) {
	// M5: a segunda devolutiva do mesmo plano chegava já lida, e a antiga
	// continuava no sino depois do reenvio.
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	repo := memrepo.New()
	ctx := context.Background()
	actor := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	plan, err := lessonplan.NewPlan("lp_1", actor, lessonplan.OriginManual,
		lessonplan.Info{Title: "Aula", Subject: "História", Grade: "9º", DurationMinutes: 50},
		lessonplan.Content{Objectives: []string{"O"}, Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}}},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.ReturnForRevision("A: inclua a BNCC", nil, "usr_coord", now); err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(ctx, plan); err != nil {
		t.Fatal(err)
	}
	svc := New(nil, &correctionRepo{}, repo, &sys.FixedClock{T: now})
	svc.reads = repo

	items, _ := svc.List(ctx, actor)
	if err := svc.MarkRead(ctx, actor, items[0].ID); err != nil {
		t.Fatal(err)
	}

	// Reenvio: a devolutiva A sai do sino.
	stored, _ := repo.FindByID(ctx, "sch_a", "lp_1")
	rev := stored.Revision
	if err := stored.SubmitForReview(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, stored, rev); err != nil {
		t.Fatal(err)
	}
	if items, _ := svc.List(ctx, actor); len(items) != 0 {
		t.Fatalf("devolutiva antiga continua depois do reenvio: %#v", items)
	}

	// Segunda devolutiva: chega como não lida.
	stored, _ = repo.FindByID(ctx, "sch_a", "lp_1")
	rev = stored.Revision
	if err := stored.ReturnForRevision("B: falta avaliação", nil, "usr_coord", now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, stored, rev); err != nil {
		t.Fatal(err)
	}
	items, _ = svc.List(ctx, actor)
	if len(items) != 1 || items[0].Read || items[0].Body != "B: falta avaliação" {
		t.Fatalf("segunda devolutiva = %#v; quer não lida com o texto B", items)
	}
}

func TestPreferencesSilenceEventsAndGrades(t *testing.T) {
	// B6: desmarcar "Notificar sobre eventos/notas" não tinha efeito.
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	repo := memrepo.New()
	ctx := context.Background()
	actor := lessonplan.Actor{TenantID: "sch_1", UserID: "usr_1", Name: "Ana", Role: lessonplan.RoleProfessor}
	clock := &sys.FixedClock{T: now}
	calSvc := calendar.New(repo, clock, &sys.SeqIDGen{})
	if _, err := calSvc.Create(ctx, actor, calendar.CreateInput{
		Title: "Reunião", Kind: calevent.KindMeeting, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	prefs := appsettings.New(repo, clock)
	subs := &correctionRepo{pending: []*correction.Submission{{ID: "sub_1", CreatedAt: now}}}
	svc := New(calSvc, subs, nil, clock).WithPreferences(prefs)

	if items, _ := svc.List(ctx, actor); len(items) != 2 {
		t.Fatalf("com o padrão (tudo ligado) = %d itens, quer 2", len(items))
	}
	off := false
	if _, err := prefs.Update(ctx, actor, domainsettings.Patch{NotifyEvents: &off}); err != nil {
		t.Fatal(err)
	}
	items, _ := svc.List(ctx, actor)
	if len(items) != 1 || !strings.HasPrefix(items[0].ID, "pending-corrections-") {
		t.Fatalf("sem eventos = %#v", items)
	}
	if _, err := prefs.Update(ctx, actor, domainsettings.Patch{NotifyGrades: &off}); err != nil {
		t.Fatal(err)
	}
	if items, _ := svc.List(ctx, actor); len(items) != 0 {
		t.Fatalf("tudo desligado = %#v", items)
	}
}

func (r *correctionRepo) RelinkSubmissionsStudent(context.Context, string, string, string, string) error {
	return nil
}
