package guardians_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*guardians.Service, campus.Actor, campus.Actor, campus.Actor, string) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16", TenantID: st.TenantID, Email: "resp@escola.didax", Name: "Responsável", Role: identity.RoleGuardian, Status: identity.StatusActive})
	clock := sys.FixedClock{T: now}
	svc := guardians.New(store, campus.New(store, auth.New(store, clock), clock), clock)
	admin := campus.Actor{TenantID: st.TenantID, UserID: "u-admin", Role: identity.RoleAdmin, Name: "Admin"}
	guardianActor := campus.Actor{TenantID: st.TenantID, UserID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16", Role: identity.RoleGuardian, Name: "Responsável"}
	teacher := campus.Actor{TenantID: st.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	return svc, admin, guardianActor, teacher, st.ID
}

func TestGuardianLinkPortalAndPrivacy(t *testing.T) {
	svc, admin, guardianActor, teacher, studentID := setup(t)
	ctx := context.Background()
	link, err := svc.Link(ctx, admin, guardianActor.UserID, studentID)
	if err != nil {
		t.Fatal(err)
	}
	invite, err := svc.Invite(ctx, admin, "resp@escola.didax", studentID)
	if err != nil || invite.Token == "" {
		t.Fatalf("convite = %+v %v", invite, err)
	}
	portal, err := svc.Portal(ctx, guardianActor)
	if err != nil || len(portal.Students) != 1 {
		t.Fatalf("portal = %+v %v", portal, err)
	}
	if _, err := svc.Link(ctx, teacher, guardianActor.UserID, studentID); !errors.Is(err, guardians.ErrForbidden) {
		t.Fatalf("professor vinculou = %v", err)
	}
	exported, err := svc.Export(ctx, admin, studentID)
	if err != nil || exported.Name == "" {
		t.Fatalf("exportar = %+v %v", exported, err)
	}
	if err := svc.Anonymize(ctx, admin, studentID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Revoke(ctx, admin, link.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteStudent(ctx, admin, studentID); err != nil {
		t.Fatal(err)
	}
}
