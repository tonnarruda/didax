package home

import (
	"context"
	"fmt"
	"strings"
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

	got, err := service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.PendingApprovals) != 0 {
		t.Fatalf("WIP sem envio não deve entrar na fila: %+v", got.PendingApprovals)
	}

	if _, err := plansSvc.SubmitForReview(ctx, ana, draft.ID); err != nil {
		t.Fatal(err)
	}
	got, err = service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.PendingApprovals) != 1 || got.PendingApprovals[0].ID != draft.ID {
		t.Fatalf("pending após envio = %+v", got.PendingApprovals)
	}

	if _, err := plansSvc.ReturnForRevision(ctx, coord, draft.ID, plans.ReviewInput{Comment: "inclua a BNCC"}); err != nil {
		t.Fatal(err)
	}
	got, err = service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.PendingApprovals) != 0 {
		t.Fatalf("após devolutiva o plano sai da fila: %+v", got.PendingApprovals)
	}

	if _, err := plansSvc.SubmitForReview(ctx, ana, draft.ID); err != nil {
		t.Fatal(err)
	}
	got, err = service.GetCoordinatorHome(ctx, coord)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.PendingApprovals) != 1 || got.PendingApprovals[0].ReviewComment != "inclua a BNCC" {
		t.Fatalf("reenvio mantém devolutiva anterior: %+v", got.PendingApprovals)
	}
}

func TestGetStudentHomeToday(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	classesSvc := classes.New(repo, clock, ids, nil)
	matSvc := materials.New(repo, &ai.Fake{}, clock, ids)
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)

	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "C", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()

	class, err := classesSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "9º A", Subject: "Mat", Grade: "9º"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classesSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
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
	if len(got.Materials) != 1 || got.Materials[0].ID != mat.ID {
		t.Fatalf("materials = %+v", got.Materials)
	}
	if len(got.Today.Assessments) != 1 || got.Today.Assessments[0].ID != asm.ID {
		t.Fatalf("today.assessments = %+v", got.Today.Assessments)
	}
}

func TestGetStudentHomeTodayExcludesOlderContent(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	cal := calendar.New(repo, clock, ids)
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	classesSvc := classes.New(repo, clock, ids, nil)
	service := New(repo, repo, repo, repo, repo, cal, reports.New(repo, repo, repo), aichat.New(repo, cal, &ai.Fake{}, clock, ids), appsettings.New(repo, clock), clock)

	prof := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Name: "C", Role: lessonplan.RoleCoordinator}
	ctx := context.Background()

	class, err := classesSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "9º A", Subject: "Mat", Grade: "9º"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classesSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID

	oldClock := &sys.FixedClock{T: time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)}
	oldPlans := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), oldClock, ids, plans.Options{})
	oldMats := materials.New(repo, &ai.Fake{}, oldClock, ids)
	oldAssess := assessments.New(repo, &ai.Fake{}, oldClock, ids, repo)

	plan, err := oldPlans.Create(ctx, prof, plans.CreateInput{
		Info: lessonplan.Info{Title: "Aula antiga", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID}, DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M", Homework: "Antiga",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := oldPlans.SubmitForReview(ctx, prof, plan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := oldPlans.Approve(ctx, coord, plan.ID); err != nil {
		t.Fatal(err)
	}
	mat, err := oldMats.Create(ctx, prof, material.Input{
		Title: "Slides antigos", Type: "slides", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID}, Body: "corpo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := oldMats.Publish(ctx, prof, mat.ID); err != nil {
		t.Fatal(err)
	}
	asm, err := oldAssess.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova antiga", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := oldAssess.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}

	fresh, err := plansSvc.Create(ctx, prof, plans.CreateInput{
		Info: lessonplan.Info{Title: "Aula de hoje", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID}, DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M", Homework: "De hoje",
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.SubmitForReview(ctx, prof, fresh.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.Approve(ctx, coord, fresh.ID); err != nil {
		t.Fatal(err)
	}

	stu := lessonplan.Actor{TenantID: "sch_a", UserID: stuID, Name: "Maria", Role: lessonplan.RoleStudent}
	got, err := service.GetStudentHome(ctx, stu)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Today.Plans) != 1 || got.Today.Plans[0].ID != fresh.ID {
		t.Fatalf("today.plans = %+v, quer só a aula de hoje", got.Today.Plans)
	}
	if len(got.Today.Homework) != 1 || got.Today.Homework[0].Homework != "De hoje" {
		t.Fatalf("today.homework = %+v", got.Today.Homework)
	}
	// Material publicado não depende do dia: o de ontem continua visível.
	if len(got.Materials) != 1 || got.Materials[0].ID != mat.ID {
		t.Fatalf("materials = %+v, quer o material publicado ontem", got.Materials)
	}
	if len(got.Today.Assessments) != 0 {
		t.Fatalf("today.assessments = %+v, quer vazio", got.Today.Assessments)
	}
}

func TestSameSchoolDay(t *testing.T) {
	brt := time.FixedZone("BRT", -3*3600)
	base := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC) // 09h de Brasília
	cases := []struct {
		name string
		a, b time.Time
		want bool
	}{
		{name: "mesmo instante", a: base, b: base, want: true},
		{name: "dia anterior", a: base, b: base.Add(-24 * time.Hour), want: false},
		{name: "dia seguinte", a: base, b: base.Add(24 * time.Hour), want: false},
		// M4: 22h de Brasília ainda é dia 30 para a escola, embora em UTC
		// já seja dia 31.
		{name: "22h de Brasília é o mesmo dia", a: base, b: time.Date(2026, 7, 30, 22, 0, 0, 0, brt), want: true},
		{name: "23h59 de Brasília é o mesmo dia", a: base, b: time.Date(2026, 7, 30, 23, 59, 0, 0, brt), want: true},
		{name: "00h01 de Brasília já é o dia seguinte", a: base, b: time.Date(2026, 7, 31, 0, 1, 0, 0, brt), want: false},
		// 01h UTC do dia 30 = 22h de Brasília do dia 29.
		{name: "01h UTC é o dia anterior em Brasília", a: base, b: time.Date(2026, 7, 30, 1, 0, 0, 0, time.UTC), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sameSchoolDay(tc.a, tc.b); got != tc.want {
				t.Fatalf("sameSchoolDay(%v, %v) = %v, quer %v", tc.a, tc.b, got, tc.want)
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

// Só materiais publicados das turmas do aluno, do mais recente ao mais
// antigo, até MaxStudentMaterials.
func TestFilterPublishedMaterialsForClasses(t *testing.T) {
	base := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	all := []*material.Material{
		{ID: "rascunho", Status: material.StatusDraft, ClassIDs: []string{"c1"}, UpdatedAt: base},
		{ID: "outra_turma", Status: material.StatusPublished, ClassIDs: []string{"c9"}, UpdatedAt: base},
		{ID: "arquivado", Status: material.StatusArchived, ClassIDs: []string{"c1"}, UpdatedAt: base},
	}
	for i := 0; i < MaxStudentMaterials+2; i++ {
		all = append(all, &material.Material{
			ID: fmt.Sprintf("pub_%02d", i), Status: material.StatusPublished, ClassIDs: []string{"c1"},
			UpdatedAt: base.AddDate(0, 0, -i*30),
		})
	}
	got := filterPublishedMaterialsForClasses(all, []string{"c1"}, "stu_1")
	if len(got) != MaxStudentMaterials {
		t.Fatalf("len = %d; quer %d", len(got), MaxStudentMaterials)
	}
	if got[0].ID != "pub_00" || got[len(got)-1].ID != fmt.Sprintf("pub_%02d", MaxStudentMaterials-1) {
		t.Fatalf("ordem = %s ... %s", got[0].ID, got[len(got)-1].ID)
	}
	for _, card := range got {
		if !strings.HasPrefix(card.ID, "pub_") {
			t.Fatalf("material indevido: %s", card.ID)
		}
	}
}
