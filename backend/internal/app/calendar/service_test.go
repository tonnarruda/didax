package calendar_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*calendar.Service, campus.Actor, campus.Actor, campus.Actor, campus.Actor, string) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive})
	class, err := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	_ = class.Assign("u-ana", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", student.Input{Name: "Aluno", Email: "aluno@escola.didax"}, now)
	st.UserID = "u-aluno"
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertEnrollment(ctx, student.Enrollment{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: st.TenantID, StudentID: st.ID, ClassID: class.ID, SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now})
	clock := sys.FixedClock{T: now}
	campusSvc := campus.New(store, auth.New(store, clock), clock)
	hist := history.New(store, campusSvc, clock)
	svc := calendar.New(store, campusSvc, hist, clock)
	teacher := campus.Actor{TenantID: class.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	director := campus.Actor{TenantID: class.TenantID, UserID: "u-dir", Role: identity.RoleDirector, Name: "Direção"}
	studentActor := campus.Actor{TenantID: class.TenantID, UserID: "u-aluno", Role: identity.RoleStudent, Name: "Aluno"}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleProfessor, Name: "Bruno"}
	return svc, teacher, director, studentActor, other, class.ID
}

func TestTeacherCreatesAndStudentSeesClassEvent(t *testing.T) {
	svc, teacher, director, aluno, other, classID := setup(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)
	event, err := svc.Create(ctx, teacher, calendar.CreateInput{Title: "Aula de frações", Kind: calevent.KindClass, StartsAt: start, EndsAt: start.Add(time.Hour), ClassID: classID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, director, calendar.CreateInput{Title: "X", Kind: calevent.KindMeeting, StartsAt: start, EndsAt: start.Add(time.Hour)}); !errors.Is(err, calendar.ErrForbidden) {
		t.Fatalf("diretor = %v", err)
	}
	list, err := svc.List(ctx, aluno, start.Add(-time.Hour), start.Add(2*time.Hour))
	if err != nil || len(list) != 1 || list[0].ID != event.ID {
		t.Fatalf("aluno = %+v %v", list, err)
	}
	if _, err := svc.Get(ctx, other, event.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	svc, teacher, _, _, _, classID := setup(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)
	event, err := svc.Create(ctx, teacher, calendar.CreateInput{Title: "Aula", Kind: calevent.KindClass, StartsAt: start, EndsAt: start.Add(time.Hour), ClassID: classID})
	if err != nil {
		t.Fatal(err)
	}
	title := "Aula revisada"
	updated, err := svc.Update(ctx, teacher, event.ID, calendar.Patch{Title: &title})
	if err != nil || updated.Title != "Aula revisada" {
		t.Fatalf("update = %+v %v", updated, err)
	}
	if err := svc.Delete(ctx, teacher, event.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, teacher, event.ID); !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("depois de apagar = %v", err)
	}
}
