package reqctx

import (
	"context"
	"testing"
)

func TestWithAndFrom(t *testing.T) {
	want := RequestContext{
		UserID:          "u1",
		ActiveSchoolID:  "s1",
		Role:            RoleTeacher,
		IsPlatformAdmin: false,
		RequestID:       "req-1",
	}
	ctx := With(context.Background(), want)

	got, ok := From(ctx)
	if !ok {
		t.Fatal("From não achou o RequestContext gravado")
	}
	if got != want {
		t.Fatalf("From = %+v, quero %+v", got, want)
	}
}

func TestFromWithoutValue(t *testing.T) {
	rc, ok := From(context.Background())
	if ok {
		t.Fatal("From achou RequestContext num contexto vazio")
	}
	if rc != (RequestContext{}) || rc.Authenticated() {
		t.Fatalf("From devolveu %+v, quero o valor zero", rc)
	}
}

func TestWithDoesNotLeakToParent(t *testing.T) {
	parent := With(context.Background(), RequestContext{UserID: "pai"})
	child := With(parent, RequestContext{UserID: "filho"})

	if rc, _ := From(parent); rc.UserID != "pai" {
		t.Fatalf("pai virou %q", rc.UserID)
	}
	if rc, _ := From(child); rc.UserID != "filho" {
		t.Fatalf("filho = %q", rc.UserID)
	}
}

func TestReturnedValueIsACopy(t *testing.T) {
	ctx := With(context.Background(), RequestContext{UserID: "u1", Role: RoleTeacher})
	rc, _ := From(ctx)
	rc.Role = RolePlatformAdmin
	rc.IsPlatformAdmin = true

	again, _ := From(ctx)
	if again.Role != RoleTeacher || again.IsPlatformAdmin {
		t.Fatalf("alterar a cópia mudou o contexto: %+v", again)
	}
}

func TestAuthenticated(t *testing.T) {
	if (RequestContext{}).Authenticated() {
		t.Fatal("valor zero não pode estar autenticado")
	}
	if !(RequestContext{UserID: "u1"}).Authenticated() {
		t.Fatal("com UserID deveria estar autenticado")
	}
}

func TestRoleValid(t *testing.T) {
	for _, r := range []Role{RolePlatformAdmin, RoleSchoolAdmin, RoleCoordinator, RoleTeacher} {
		if !r.Valid() {
			t.Errorf("%q deveria ser válido", r)
		}
	}
	for _, r := range []Role{"", "teacher", "ADMIN", "STUDENT"} {
		if r.Valid() {
			t.Errorf("%q não deveria ser válido", r)
		}
	}
}
