package home

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestGetCoordinatorHomePendingApprovals(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "Coord", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()

	draft, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Pendente", Subject: "História", Grade: "9º ano", DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	queue := func() []CoordinatorPendingPlan {
		t.Helper()
		got, err := service.GetCoordinatorHome(ctx, coord)
		if err != nil {
			t.Fatal(err)
		}
		return got.PendingApprovals
	}

	// BACKLOG P0-4: rascunho que o professor ainda escreve não está na fila.
	if q := queue(); len(q) != 0 {
		t.Fatalf("rascunho não enviado entrou na fila: %+v", q)
	}
	// Enviado: entra.
	if _, err := plansSvc.SubmitForReview(ctx, ana, draft.ID); err != nil {
		t.Fatal(err)
	}
	if q := queue(); len(q) != 1 || q[0].ID != draft.ID {
		t.Fatalf("enviado = %+v", q)
	}
	// Devolvido: sai até o professor reenviar, e a devolutiva fica no plano.
	if _, err := plansSvc.ReturnForRevision(ctx, coord, draft.ID, plans.ReviewInput{Comment: "inclua a BNCC"}); err != nil {
		t.Fatal(err)
	}
	if q := queue(); len(q) != 0 {
		t.Fatalf("devolvido continuou na fila: %+v", q)
	}
	if _, err := plansSvc.SubmitForReview(ctx, ana, draft.ID); err != nil {
		t.Fatalf("reenviar após devolutiva = %v", err)
	}
	q := queue()
	if len(q) != 1 || q[0].ReviewComment != "inclua a BNCC" {
		t.Fatalf("reenviado = %+v", q)
	}
	// Aprovado: publica e sai da fila.
	if _, err := plansSvc.Approve(ctx, coord, draft.ID); err != nil {
		t.Fatal(err)
	}
	if q := queue(); len(q) != 0 {
		t.Fatalf("aprovado continuou na fila: %+v", q)
	}
}

func TestGetStudentHomeToday(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	matSvc := materials.New(repo, &ai.Fake{}, clock, ids)
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)

	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "C", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()

	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A", Subject: "Mat", Grade: "9º"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID

	plan, err := plansSvc.Create(ctx, prof, plans.CreateInput{
		Info: lessonplan.Info{Title: "Aula de hoje", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID}, DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M", Homework: "Exercícios 1 a 5",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.SubmitForReview(ctx, prof, plan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.Approve(ctx, coord, plan.ID); err != nil {
		t.Fatal(err)
	}
	mat, err := matSvc.Create(ctx, prof, material.Input{
		Title: "Slides", Type: "slides", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID}, Body: "corpo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := matSvc.Publish(ctx, prof, mat.ID); err != nil {
		t.Fatal(err)
	}
	asm, err := assessSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova rápida", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := assessSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}

	stu := lessonplan.Actor{TenantID: "sch_a", UserID: stuID, Name: "Maria", Role: lessonplan.RoleStudent}
	got, err := service.GetStudentHome(ctx, stu)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Today.Plans) != 1 || got.Today.Plans[0].ID != plan.ID {
		t.Fatalf("today.plans = %+v", got.Today.Plans)
	}
	if len(got.Today.Homework) != 1 || got.Today.Homework[0].Homework != "Exercícios 1 a 5" {
		t.Fatalf("today.homework = %+v", got.Today.Homework)
	}
	if len(got.Today.Materials) != 1 || got.Today.Materials[0].ID != mat.ID {
		t.Fatalf("today.materials = %+v", got.Today.Materials)
	}
	if len(got.Today.Assessments) != 1 || got.Today.Assessments[0].ID != asm.ID {
		t.Fatalf("today.assessments = %+v", got.Today.Assessments)
	}
}

func TestSameUTCDay(t *testing.T) {
	base := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		a, b time.Time
		want bool
	}{
		{name: "mesmo instante", a: base, b: base, want: true},
		{name: "mesmo dia UTC extremos", a: time.Date(2026, 7, 30, 0, 0, 0, 0, time.UTC), b: time.Date(2026, 7, 30, 23, 59, 59, 0, time.UTC), want: true},
		{name: "dia anterior", a: base, b: base.Add(-24 * time.Hour), want: false},
		{name: "dia seguinte", a: base, b: base.Add(24 * time.Hour), want: false},
		{name: "timezone diferente mesmo dia UTC", a: base, b: time.Date(2026, 7, 30, 9, 0, 0, 0, time.FixedZone("BRT", -3*3600)), want: true},
		{name: "timezone cruza meia-noite UTC", a: base, b: time.Date(2026, 7, 30, 22, 0, 0, 0, time.FixedZone("BRT", -3*3600)), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sameUTCDay(tc.a, tc.b); got != tc.want {
				t.Fatalf("sameUTCDay(%v, %v) = %v, quer %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestEventsToday(t *testing.T) {
	now := time.Date(2026, 7, 30, 15, 0, 0, 0, time.UTC)
	today := &calevent.Event{ID: "evt_today", Title: "Hoje", StartsAt: now.Add(-2 * time.Hour)}
	tomorrow := &calevent.Event{ID: "evt_tomorrow", Title: "Amanhã", StartsAt: now.Add(24 * time.Hour)}
	yesterday := &calevent.Event{ID: "evt_yesterday", Title: "Ontem", StartsAt: now.Add(-24 * time.Hour)}

	got := eventsToday([]*calevent.Event{nil, yesterday, today, tomorrow}, now)
	if len(got) != 1 || got[0].ID != "evt_today" {
		t.Fatalf("eventsToday = %+v, quer só evt_today", got)
	}
	if got := eventsToday(nil, now); len(got) != 0 {
		t.Fatalf("eventsToday(nil) = %+v", got)
	}
}
