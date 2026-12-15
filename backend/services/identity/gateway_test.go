package identity

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

type probeModule struct{}

func (probeModule) Mount(r *gateway.Router) {
	echo := func(w http.ResponseWriter, r *http.Request) {
		rc, _ := reqctx.From(r.Context())
		httpx.WriteJSON(w, 200, map[string]any{"role": rc.Role, "school": rc.ActiveSchoolID})
	}
	r.HandleFunc("GET /api/v1/schools/current/members", echo)
	r.HandleFunc("GET /api/v1/backoffice/schools", echo)
}

type stack struct {
	m  *Module
	gw http.Handler
}

func newStack(t *testing.T) stack {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	m := newModule(t)
	return stack{m: m, gw: gateway.New(gateway.Config{Auth: m.Authenticator(), Memberships: m.MembershipVerifier()}, probeModule{})}
}

func (s stack) get(path, access, school string) int {
	r := httptest.NewRequest("GET", path, nil)
	if access != "" {
		r.Header.Set("Authorization", "Bearer "+access)
	}
	if school != "" {
		r.Header.Set(gateway.SchoolHeader, school)
	}
	rec := httptest.NewRecorder()
	s.gw.ServeHTTP(rec, r)
	return rec.Code
}

const members = "/api/v1/schools/current/members"

// AC-25: sem cabeçalho 422; sem vínculo 403; suspenso 403; ativo 200.
func TestIntegrationAC25ActiveSchool(t *testing.T) {
	s := newStack(t)
	ctx := context.Background()
	school := bson.NewObjectID().Hex()
	_, access := onboard(t, s.m, school, "prof@escola.com", "Prof Ativa", api.RoleTeacher)
	susp, suspAccess := onboard(t, s.m, school, "susp@escola.com", "Prof Suspensa", api.RoleTeacher)
	ops := domain.Actor{UserID: bson.NewObjectID().Hex(), IsPlatformAdmin: true}
	if _, err := s.m.svc.ChangeMember(ctx, ops, school, susp.UserID, domain.MemberChange{Status: ptr(domain.StatusSuspended)}); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		access, school string
		want           int
	}{
		"sem token":          {"", school, 401},
		"sem X-School-Id":    {access, "", 422},
		"escola sem vínculo": {access, bson.NewObjectID().Hex(), 403},
		"vínculo suspenso":   {suspAccess, school, 403},
		"vínculo ativo":      {access, school, 200},
	} {
		if got := s.get(members, c.access, c.school); got != c.want {
			t.Errorf("%s: %d, quero %d", name, got, c.want)
		}
	}
}

// AC-26: platform admin sem vínculo não entra na escola.
func TestIntegrationAC26PlatformAdminWithoutMembership(t *testing.T) {
	s := newStack(t)
	ops, access := onboard(t, s.m, bson.NewObjectID().Hex(), "ops@didax.com.br", "Ops Didax", api.RoleTeacher)
	if err := s.m.repo.SetPlatformAdmin(context.Background(), ops.UserID, true, t0); err != nil {
		t.Fatal(err)
	}
	if got := s.get(members, access, bson.NewObjectID().Hex()); got != 403 {
		t.Fatalf("platform admin numa escola sem vínculo: %d", got)
	}
	if got := s.get("/api/v1/backoffice/schools", access, ""); got != 200 {
		t.Fatalf("platform admin no backoffice: %d", got)
	}
}

// AC-27: suspender vale no request seguinte, com o mesmo token.
func TestIntegrationAC27SuspensionImmediate(t *testing.T) {
	s := newStack(t)
	school := bson.NewObjectID().Hex()
	prof, access := onboard(t, s.m, school, "prof@escola.com", "Prof Nova", api.RoleTeacher)
	if got := s.get(members, access, school); got != 200 {
		t.Fatalf("antes: %d", got)
	}
	ops := domain.Actor{UserID: bson.NewObjectID().Hex(), IsPlatformAdmin: true}
	if _, err := s.m.svc.ChangeMember(context.Background(), ops, school, prof.UserID, domain.MemberChange{Status: ptr(domain.StatusSuspended)}); err != nil {
		t.Fatal(err)
	}
	if got := s.get(members, access, school); got != 403 {
		t.Fatalf("depois de suspender, mesmo token: %d", got)
	}
}

// AC-36: tirar a flag de platform admin vale no request seguinte.
func TestIntegrationAC36PlatformAdminRevoked(t *testing.T) {
	s := newStack(t)
	ctx := context.Background()
	ops, access := onboard(t, s.m, bson.NewObjectID().Hex(), "ops@didax.com.br", "Ops Didax", api.RoleTeacher)
	_ = s.m.repo.SetPlatformAdmin(ctx, ops.UserID, true, t0)
	if got := s.get("/api/v1/backoffice/schools", access, ""); got != 200 {
		t.Fatalf("com a flag: %d", got)
	}
	_ = s.m.repo.SetPlatformAdmin(ctx, ops.UserID, false, t0)
	if got := s.get("/api/v1/backoffice/schools", access, ""); got != 403 {
		t.Fatalf("sem a flag, mesmo token: %d", got)
	}
}

func ptr(s domain.Status) *domain.Status { return &s }
