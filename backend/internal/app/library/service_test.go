package library_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestSearchFindsPlanAndHidesOtherSchool(t *testing.T) {
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	class, _ := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	_ = class.Assign("u-ana", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	clock := sys.FixedClock{T: now}
	campusSvc := campus.New(store, auth.New(store, clock), clock)
	catalog, err := bncc.LoadFirst("data/bncc.json", "../../data/bncc.json", "../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	planSvc := plans.New(store, campusSvc, catalog, ai.Fake{}, clock)
	assessmentSvc := assessments.New(store, campusSvc, planSvc, catalog, ai.Fake{}, clock)
	materialSvc := materials.New(store, campusSvc, planSvc, ai.Fake{}, clock)
	svc := library.New(planSvc, assessmentSvc, materialSvc)
	teacher := campus.Actor{TenantID: class.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	if _, err := planSvc.Create(ctx, teacher, lessonplan.Info{Title: "Frações na pizza", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{class.ID}}, lessonplan.Content{Objectives: []string{"Somar"}}); err != nil {
		t.Fatal(err)
	}
	items, err := svc.Search(ctx, teacher, library.Query{Text: "pizza"})
	if err != nil || len(items) != 1 || items[0].Type != "plan" {
		t.Fatalf("busca = %+v %v", items, err)
	}
	aluno := campus.Actor{TenantID: class.TenantID, UserID: "u-aluno", Role: identity.RoleStudent, Name: "Aluno"}
	if _, err := svc.Search(ctx, aluno, library.Query{}); !errors.Is(err, library.ErrForbidden) {
		t.Fatalf("aluno = %v", err)
	}
}
