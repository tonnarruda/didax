package notifications

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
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
	if len(items) != 1 || items[0].ID != "pending-corrections" {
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
	if len(items) != 1 || items[0].ID != "plan-returned-lp_1" {
		t.Fatalf("items = %#v", items)
	}
	if items[0].Body != "inclua a BNCC" {
		t.Fatalf("body = %q", items[0].Body)
	}
}
