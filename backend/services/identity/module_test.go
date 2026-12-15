package identity

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/app"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newModule(t *testing.T) *Module {
	t.Helper()
	m := New(mongotest.Database(t), sys.NewFixedClock(t0), Config{
		Issuer: "didax", Audience: "didax-api", AccessTTL: 15 * time.Minute, RefreshTTL: 168 * time.Hour,
		InviteTTL: 336 * time.Hour, BcryptCost: 4, AppBaseURL: "https://app.didax.test",
	})
	if err := m.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return m
}

// Convida pelo client e aceita, devolvendo o access token da pessoa.
func onboard(t *testing.T, m *Module, school, email, name, role string) (api.Invite, string) {
	t.Helper()
	ctx := context.Background()
	inv, err := m.Client().InviteMember(ctx, api.InviteRequest{SchoolID: school, Email: email, Name: name, Role: role, InvitedBy: bson.NewObjectID().Hex()})
	if err != nil {
		t.Fatal(err)
	}
	res, err := m.svc.AcceptInvite(ctx, app.AcceptInput{Token: inv.Link[strings.LastIndex(inv.Link, "/")+1:], Password: "Senha-forte-1"})
	if err != nil || res.Auth == nil {
		t.Fatalf("aceite: %v", err)
	}
	return inv, res.Auth.AccessToken
}

func TestIntegrationClient(t *testing.T) {
	m := newModule(t)
	ctx := context.Background()
	school := bson.NewObjectID().Hex()
	c := m.Client()

	inv, err := c.InviteMember(ctx, api.InviteRequest{SchoolID: school, Email: "diretora@escola.com", Name: "Ana Lima", Role: api.RoleSchoolAdmin, InvitedBy: bson.NewObjectID().Hex()})
	if err != nil || inv.Username != "ana.lima" || !strings.HasPrefix(inv.Link, "https://app.didax.test/convite/") || !inv.ExpiresAt.Equal(t0.Add(336*time.Hour)) {
		t.Fatalf("InviteMember: %+v %v", inv, err)
	}
	ms, err := c.VerifyMembership(ctx, inv.UserID, school)
	if err != nil || ms != (api.Membership{UserID: inv.UserID, SchoolID: school, Role: api.RoleSchoolAdmin, Status: api.StatusInvited}) {
		t.Fatalf("VerifyMembership: %+v %v", ms, err)
	}
	if _, err := c.VerifyMembership(ctx, inv.UserID, bson.NewObjectID().Hex()); !errs.Is(err, errs.NotFound) {
		t.Fatalf("sem vínculo: %v", err)
	}
	for _, bad := range [][2]string{{"x", school}, {inv.UserID, "x"}} {
		if _, err := c.VerifyMembership(ctx, bad[0], bad[1]); !errs.Is(err, errs.Invalid) {
			t.Errorf("IDs %v: %v", bad, err)
		}
	}
	users, err := c.GetUsersByIDs(ctx, []string{inv.UserID, inv.UserID, "lixo"})
	if err != nil || len(users) != 1 || users[inv.UserID] != (api.User{ID: inv.UserID, Name: "Ana Lima", Email: "diretora@escola.com", Username: "ana.lima", IsActive: true}) {
		t.Fatalf("GetUsersByIDs: %+v %v", users, err)
	}
	if _, err := c.InviteMember(ctx, api.InviteRequest{SchoolID: school, Email: "a@x.io", Name: "Aluno", Role: "STUDENT", InvitedBy: bson.NewObjectID().Hex()}); !errs.Is(err, errs.Invalid) {
		t.Fatalf("papel inválido: %v", err)
	}
	if _, err := c.InviteMember(ctx, api.InviteRequest{SchoolID: school, Email: "a@x.io", Name: "Ana", Role: api.RoleTeacher}); !errs.Is(err, errs.Invalid) {
		t.Fatalf("sem InvitedBy: %v", err)
	}
}

// Porta gateway.Authenticator: cabeçalho Authorization Bearer.
func TestIntegrationBearerAuthenticator(t *testing.T) {
	m := newModule(t)
	school := bson.NewObjectID().Hex()
	inv, access := onboard(t, m, school, "prof@escola.com", "Prof Nova", api.RoleTeacher)
	auth := m.Authenticator()

	for name, header := range map[string]string{
		"Bearer":           "Bearer " + access,
		"bearer minúsculo": "bearer " + access,
		"espaços":          "Bearer   " + access + "  ",
	} {
		r := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
		r.Header.Set("Authorization", header)
		rc, err := auth.Authenticate(r)
		if err != nil || rc.UserID != inv.UserID || rc.IsPlatformAdmin {
			t.Errorf("%s: %+v %v", name, rc, err)
		}
	}
	for name, header := range map[string]string{
		"ausente": "", "Basic": "Basic dXNlcjpzZW5oYQ==", "sem token": "Bearer ", "só o token": access, "token ruim": "Bearer abc",
		// Token válido com esquema errado: só a checagem do esquema recusa.
		"Basic com token válido": "Basic " + access, "Token com token válido": "Token " + access,
	} {
		r := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
		if header != "" {
			r.Header.Set("Authorization", header)
		}
		if _, err := auth.Authenticate(r); !errs.Is(err, errs.Unauthenticated) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Porta gateway.MembershipVerifier.
func TestIntegrationMembershipVerifier(t *testing.T) {
	m := newModule(t)
	ctx := context.Background()
	school := bson.NewObjectID().Hex()
	active, _ := onboard(t, m, school, "prof@escola.com", "Prof Nova", api.RoleTeacher)
	invited, err := m.Client().InviteMember(ctx, api.InviteRequest{SchoolID: school, Email: "c@escola.com", Name: "Coord Nova", Role: api.RoleCoordinator, InvitedBy: bson.NewObjectID().Hex()})
	if err != nil {
		t.Fatal(err)
	}
	v := m.MembershipVerifier()
	if role, err := v.ActiveRole(ctx, active.UserID, school); err != nil || role != reqctx.RoleTeacher {
		t.Fatalf("ativo: %q %v", role, err)
	}
	for name, ids := range map[string][2]string{
		"convidado": {invited.UserID, school}, "outra escola": {active.UserID, bson.NewObjectID().Hex()},
	} {
		if _, err := v.ActiveRole(ctx, ids[0], ids[1]); !errs.Is(err, errs.Forbidden) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Sem chave configurada, o módulo gera uma efêmera e o login funciona.
func TestIntegrationEphemeralKey(t *testing.T) {
	m := newModule(t)
	if m.svc == nil {
		t.Fatal("módulo sem serviço")
	}
	_, access := onboard(t, m, bson.NewObjectID().Hex(), "x@escola.com", "Pessoa X", api.RoleTeacher)
	if strings.Count(access, ".") != 2 {
		t.Fatalf("token: %q", access)
	}
	// Outra instância gera outra chave: o token da primeira não vale nela.
	other := newModule(t)
	r := httptest.NewRequest("GET", "/x", nil)
	r.Header.Set("Authorization", "Bearer "+access)
	if _, err := other.Authenticator().Authenticate(r); !errs.Is(err, errs.Unauthenticated) {
		t.Fatalf("token de outra chave: %v", err)
	}
}
