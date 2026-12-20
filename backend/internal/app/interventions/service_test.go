package interventions_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*interventions.Service, campus.Actor, campus.Actor, campus.Actor, string, string) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	class, _ := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	_ = class.Assign("u-ana", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", class.TenantID, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	_ = store.InsertStudent(ctx, *st)
	clock := sys.FixedClock{T: now}
	svc := interventions.New(store, campus.New(store, auth.New(store, clock), clock), clock)
	teacher := campus.Actor{TenantID: class.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	director := campus.Actor{TenantID: class.TenantID, UserID: "u-dir", Role: identity.RoleDirector, Name: "Direção"}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleProfessor, Name: "Bruno"}
	return svc, teacher, director, other, class.ID, st.ID
}

func TestCreateListAndDirectorCannotWrite(t *testing.T) {
	svc, teacher, director, other, classID, studentID := setup(t)
	ctx := context.Background()
	item, err := svc.Create(ctx, teacher, interventions.CreateInput{ClassID: classID, Subject: "Matemática", Title: "Reforço de frações", SkillCodes: []string{"EF05MA03"}, StudentIDs: []string{studentID}})
	if err != nil {
		t.Fatal(err)
	}
	list, err := svc.List(ctx, teacher, interventions.Filter{Status: intervention.StatusActive})
	if err != nil || len(list) != 1 {
		t.Fatalf("lista = %+v %v", list, err)
	}
	if _, err := svc.Create(ctx, director, interventions.CreateInput{ClassID: classID, Title: "X", SkillCodes: []string{"EF05MA03"}, StudentIDs: []string{studentID}}); !errors.Is(err, interventions.ErrForbidden) {
		t.Fatalf("diretor = %v", err)
	}
	if _, err := svc.Get(ctx, other, item.ID); !errors.Is(err, interventions.ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
	if err := svc.LinkActivity(ctx, teacher, item.ID, "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a99"); err != nil {
		t.Fatal(err)
	}
	done := intervention.StatusDone
	updated, err := svc.Update(ctx, teacher, item.ID, interventions.Patch{Status: &done})
	if err != nil || updated.Status != intervention.StatusDone {
		t.Fatalf("update = %+v %v", updated, err)
	}
}
