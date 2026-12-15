package app

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

var (
	ops = domain.Actor{UserID: bson.NewObjectID().Hex(), IsPlatformAdmin: true}
)

func actor(userID string, role reqctx.Role) domain.Actor {
	return domain.Actor{UserID: userID, Role: role}
}

func (e env) invite(t *testing.T, a domain.Actor, school, email, name string, role reqctx.Role) InviteResult {
	t.Helper()
	r, err := e.svc.Invite(context.Background(), InviteInput{Actor: a, SchoolID: school, Email: email, Name: name, Role: role})
	if err != nil {
		t.Fatalf("convite de %s: %v", email, err)
	}
	return r
}

func tokenOf(link string) string { return link[strings.LastIndex(link, "/")+1:] }

func kind(err error) string {
	e, ok := errs.As(err)
	if !ok {
		if err == nil {
			return ""
		}
		return "?"
	}
	return e.Kind.String()
}

// AC-28: convite completo para e-mail novo.
func TestIntegrationAC28InviteNewEmail(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	coord := actor(bson.NewObjectID().Hex(), reqctx.RoleCoordinator)
	r := e.invite(t, coord, e.school, " Nova.Pessoa@Escola.com ", "  Nova   Pessoa ", reqctx.RoleTeacher)
	if !strings.HasPrefix(r.Link, "https://app.didax.test/convite/") || !r.ExpiresAt.Equal(t0.Add(336*time.Hour)) {
		t.Fatalf("link/validade: %+v", r)
	}
	if r.User.Email != "nova.pessoa@escola.com" || r.User.Name != "Nova Pessoa" || r.User.Username != "nova.pessoa" || r.User.PasswordHash != "" {
		t.Fatalf("usuário criado: %+v", r.User)
	}
	if r.Membership.Status != domain.StatusInvited || r.Membership.Role != reqctx.RoleTeacher || r.Membership.InvitedBy != coord.UserID {
		t.Fatalf("vínculo: %+v", r.Membership)
	}

	tok := tokenOf(r.Link)
	p, err := e.svc.PreviewInvite(ctx, tok)
	if err != nil || !p.NeedsPassword || p.Username != "nova.pessoa" || p.SchoolID != e.school || p.Role != reqctx.RoleTeacher {
		t.Fatalf("preview: %+v %v", p, err)
	}

	// Senha fraca: 422 e o convite continua valendo.
	if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tok, Password: "curta"}); kind(err) != "Invalid" {
		t.Fatalf("senha fraca: %v", err)
	}
	res, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tok, Password: pw, Name: "Nova Pessoa Silva"})
	if err != nil || res.Auth == nil || res.Membership.Status != domain.StatusActive {
		t.Fatalf("aceite: %+v %v", res, err)
	}
	if len(res.Auth.Memberships) != 1 || res.Auth.User.Name != "Nova Pessoa Silva" {
		t.Fatalf("login no aceite: %+v", res.Auth)
	}
	if role, err := e.repo.ActiveRole(ctx, r.User.ID, e.school); err != nil || role != reqctx.RoleTeacher {
		t.Fatalf("vínculo ativo: %q %v", role, err)
	}
	if _, err := e.login(t, "nova.pessoa", pw); err != nil {
		t.Fatalf("login com a senha definida no convite: %v", err)
	}
	// O mesmo token de novo → 404, para ver e para aceitar.
	if _, err := e.svc.PreviewInvite(ctx, tok); kind(err) != "NotFound" || message(err) != msgInvite {
		t.Fatalf("preview depois de usado: %v", err)
	}
	if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tok, Password: pw}); kind(err) != "NotFound" {
		t.Fatalf("aceite repetido: %v", err)
	}
}

// AC-29: convite para quem já tem senha.
func TestIntegrationAC29InviteExistingUser(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ana := e.user(t, "Ana Lima", "ana@escola.com", "ana.lima", true)
	bia := e.user(t, "Bia Souza", "bia@escola.com", "bia.souza", true)
	other := bson.NewObjectID().Hex()
	e.member(t, ana.ID, other, reqctx.RoleTeacher, domain.StatusActive)

	r := e.invite(t, ops, e.school, "ana@escola.com", "Ana Lima", reqctx.RoleCoordinator)
	if r.User.ID != ana.ID {
		t.Fatal("deveria reaproveitar o usuário do e-mail")
	}
	tok := tokenOf(r.Link)
	if p, _ := e.svc.PreviewInvite(ctx, tok); p.NeedsPassword {
		t.Fatal("quem já tem senha não precisa definir")
	}
	for name, actorID := range map[string]string{"sem token": "", "token de outro": bia.ID} {
		if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tok, ActorUserID: actorID}); kind(err) != "Forbidden" || message(err) != msgInviteLogin {
			t.Fatalf("%s: %v", name, err)
		}
	}
	res, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tok, ActorUserID: ana.ID, Password: "ignorada-ignorada"})
	if err != nil || res.Auth != nil || res.Membership.Status != domain.StatusActive || res.Membership.Role != reqctx.RoleCoordinator {
		t.Fatalf("aceite logado: %+v %v", res, err)
	}
	if _, err := e.login(t, "ana.lima", pw); err != nil {
		t.Fatal("a senha antiga não pode mudar no aceite")
	}
}

// AC-30 e D-16: quem convida, lista, revoga e altera.
func TestIntegrationAC30Permissions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	adminID := e.user(t, "Admin Escola", "admin@escola.com", "admin.escola", true).ID
	coordID := e.user(t, "Coord Escola", "coord@escola.com", "coord.escola", true).ID
	profID := e.user(t, "Prof Escola", "prof@escola.com", "prof.escola", true).ID
	e.member(t, adminID, e.school, reqctx.RoleSchoolAdmin, domain.StatusActive)
	admin, coord, prof := actor(adminID, reqctx.RoleSchoolAdmin), actor(coordID, reqctx.RoleCoordinator), actor(profID, reqctx.RoleTeacher)

	try := func(a domain.Actor, email string, role reqctx.Role) error {
		_, err := e.svc.Invite(ctx, InviteInput{Actor: a, SchoolID: e.school, Email: email, Name: "Pessoa Nova", Role: role})
		return err
	}
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"coordenador convida professor", try(coord, "p1@escola.com", reqctx.RoleTeacher), ""},
		{"admin convida professor", try(admin, "p2@escola.com", reqctx.RoleTeacher), ""},
		{"coordenador convida coordenador", try(coord, "c1@escola.com", reqctx.RoleCoordinator), "Forbidden"},
		{"admin convida coordenador", try(admin, "c2@escola.com", reqctx.RoleCoordinator), "Forbidden"},
		{"professor convida", try(prof, "p3@escola.com", reqctx.RoleTeacher), "Forbidden"},
	}
	for _, c := range cases {
		if kind(c.err) != c.want {
			t.Errorf("%s: %v", c.name, c.err)
		}
	}
	if _, err := e.svc.ListMembers(ctx, prof, e.school, store.MemberFilter{}); kind(err) != "Forbidden" {
		t.Errorf("professor lista membros: %v", err)
	}
	if _, err := e.svc.ListInvites(ctx, prof, e.school); kind(err) != "Forbidden" {
		t.Errorf("professor lista convites: %v", err)
	}
	// Convite de coordenador (só o backoffice emite) é invisível e irrevogável para o coordenador.
	cInv := e.invite(t, ops, e.school, "c3@escola.com", "Coord Nova", reqctx.RoleCoordinator)
	if err := e.svc.RevokeInvite(ctx, coord, e.school, cInv.InviteID); kind(err) != "NotFound" {
		t.Errorf("coordenador revoga convite de coordenador: %v", err)
	}
	visible, _ := e.svc.ListInvites(ctx, coord, e.school)
	for _, v := range visible {
		if v.Role != reqctx.RoleTeacher {
			t.Errorf("coordenador vê convite de %s", v.Role)
		}
	}
	all, _ := e.svc.ListInvites(ctx, admin, e.school)
	if len(visible) != 2 || len(all) != 3 {
		t.Errorf("convites visíveis: coordenador %d (quero 2), admin %d (quero 3)", len(visible), len(all))
	}
	if err := e.svc.RevokeInvite(ctx, admin, e.school, cInv.InviteID); err != nil {
		t.Errorf("admin revoga convite de coordenador: %v", err)
	}
	if _, err := e.svc.ChangeMember(ctx, admin, e.school, adminID, domain.MemberChange{Status: ptrStatus(domain.StatusSuspended)}); kind(err) != "Forbidden" {
		t.Errorf("admin altera a si: %v", err)
	}
}

// AC-31: admin da escola A não vê nem altera membro da escola B.
func TestIntegrationAC31OtherSchool(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	schoolB := bson.NewObjectID().Hex()
	adminA := e.user(t, "Admin A", "a@escola.com", "admin.a", true).ID
	profB := e.user(t, "Prof B", "b@escola.com", "prof.b", true).ID
	e.member(t, adminA, e.school, reqctx.RoleSchoolAdmin, domain.StatusActive)
	e.member(t, profB, schoolB, reqctx.RoleTeacher, domain.StatusActive)
	inviteB := e.invite(t, ops, schoolB, "x@escola.com", "Pessoa X", reqctx.RoleTeacher)
	admin := actor(adminA, reqctx.RoleSchoolAdmin)

	if _, err := e.svc.ChangeMember(ctx, admin, e.school, profB, domain.MemberChange{Status: ptrStatus(domain.StatusSuspended)}); kind(err) != "NotFound" {
		t.Errorf("alterar membro de outra escola: %v", err)
	}
	if err := e.svc.RevokeInvite(ctx, admin, e.school, inviteB.InviteID); kind(err) != "NotFound" {
		t.Errorf("revogar convite de outra escola: %v", err)
	}
	members, _ := e.svc.ListMembers(ctx, admin, e.school, store.MemberFilter{})
	for _, m := range members {
		if m.UserID == profB {
			t.Error("membro de outra escola listado")
		}
	}
	if role, _ := e.repo.ActiveRole(ctx, profB, schoolB); role != reqctx.RoleTeacher {
		t.Error("o membro da outra escola não pode ter mudado")
	}
}

// AC-38: nomes de usuário gerados nos convites.
func TestIntegrationAC38Usernames(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	schoolB := bson.NewObjectID().Hex()
	cases := []struct {
		school, email, name, want string
	}{
		{e.school, "ana.b@x.io", "Ana Beatriz Souza Lima", "ana.lima"},
		{schoolB, "ana.l@x.io", "Ana Lima", "ana.lima2"},
		{e.school, "maria@x.io", "Maria da Silva", "maria.silva"},
		{e.school, "celia@x.io", "Prof. Célia", "celia"},
		{e.school, "li@x.io", "Li", "li01"},
	}
	for _, c := range cases {
		r := e.invite(t, ops, c.school, c.email, c.name, reqctx.RoleTeacher)
		if r.User.Username != c.want {
			t.Errorf("%q: %q, quero %q", c.name, r.User.Username, c.want)
		}
		if p, _ := e.svc.PreviewInvite(ctx, tokenOf(r.Link)); p.Username != c.want {
			t.Errorf("preview de %q: %q", c.name, p.Username)
		}
	}
}

// AC-39: backoffice convida os três papéis e suspende um admin.
func TestIntegrationAC39Backoffice(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	admin := e.invite(t, ops, e.school, "admin@x.io", "Admin Nova", reqctx.RoleSchoolAdmin)
	e.invite(t, ops, e.school, "coord@x.io", "Coord Nova", reqctx.RoleCoordinator)
	e.invite(t, ops, e.school, "prof@x.io", "Prof Nova", reqctx.RoleTeacher)
	if _, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: e.school, Email: "s@x.io", Name: "Aluno", Role: "STUDENT"}); kind(err) != "Invalid" {
		t.Fatalf("papel STUDENT: %v", err)
	}
	if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tokenOf(admin.Link), Password: pw}); err != nil {
		t.Fatal(err)
	}
	if role, err := e.repo.ActiveRole(ctx, admin.User.ID, e.school); err != nil || role != reqctx.RoleSchoolAdmin {
		t.Fatalf("admin ativo: %q %v", role, err)
	}
	m, err := e.svc.ChangeMember(ctx, ops, e.school, admin.User.ID, domain.MemberChange{Status: ptrStatus(domain.StatusSuspended)})
	if err != nil || m.Status != domain.StatusSuspended {
		t.Fatalf("backoffice suspende admin: %+v %v", m, err)
	}
	if _, err := e.repo.ActiveRole(ctx, admin.User.ID, e.school); kind(err) != "Forbidden" {
		t.Fatalf("admin suspenso ainda acessa: %v", err)
	}
	members, _ := e.svc.ListMembers(ctx, ops, e.school, store.MemberFilter{Status: domain.StatusInvited})
	if len(members) != 2 {
		t.Fatalf("convidados: %d, quero 2", len(members))
	}
}

// FR-22: convidar de novo.
func TestIntegrationReinvite(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	first := e.invite(t, ops, e.school, "p@x.io", "Prof Nova", reqctx.RoleTeacher)
	second := e.invite(t, ops, e.school, "p@x.io", "Prof Nova", reqctx.RoleCoordinator)
	if second.Membership.ID != first.Membership.ID || second.Membership.Role != reqctx.RoleCoordinator {
		t.Fatalf("o vínculo deveria ser reaproveitado com o papel novo: %+v", second.Membership)
	}
	if _, err := e.svc.PreviewInvite(ctx, tokenOf(first.Link)); kind(err) != "NotFound" {
		t.Fatalf("o convite anterior deveria cair: %v", err)
	}
	if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tokenOf(second.Link), Password: pw}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: e.school, Email: "p@x.io", Name: "Prof Nova", Role: reqctx.RoleTeacher}); kind(err) != "Conflict" {
		t.Fatalf("convidar membro ativo: %v", err)
	}
	if _, err := e.svc.ChangeMember(ctx, ops, e.school, second.User.ID, domain.MemberChange{Status: ptrStatus(domain.StatusSuspended)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: e.school, Email: "p@x.io", Name: "Prof Nova", Role: reqctx.RoleTeacher}); kind(err) != "Conflict" {
		t.Fatalf("convidar suspenso: %v", err)
	}
}

func TestIntegrationInviteValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: e.school, Email: "sem-arroba", Name: "A", Role: reqctx.RoleTeacher})
	if ee, _ := errs.As(err); ee == nil || len(ee.Details) != 2 {
		t.Fatalf("e-mail e nome inválidos juntos: %v", err)
	}
	if _, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: "x", Email: "a@x.io", Name: "Ana", Role: reqctx.RoleTeacher}); kind(err) != "Invalid" {
		t.Fatalf("escola mal formada: %v", err)
	}
	ina := e.user(t, "Inativa", "inativa@x.io", "inativa", false)
	if _, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: e.school, Email: ina.Email, Name: "Inativa", Role: reqctx.RoleTeacher}); kind(err) != "Conflict" {
		t.Fatalf("conta desativada: %v", err)
	}
	if _, err := e.svc.ListMembers(ctx, ops, e.school, store.MemberFilter{Role: "STUDENT"}); kind(err) != "Invalid" {
		t.Fatalf("filtro inválido: %v", err)
	}
}

// Convite expirado e lixo são o mesmo 404.
func TestIntegrationInviteExpired(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	r := e.invite(t, ops, e.school, "p@x.io", "Prof Nova", reqctx.RoleTeacher)
	e.clock.Advance(336 * time.Hour)
	for name, tok := range map[string]string{"expirado": tokenOf(r.Link), "lixo": "abc", "vazio": ""} {
		if _, err := e.svc.PreviewInvite(ctx, tok); kind(err) != "NotFound" || message(err) != msgInvite {
			t.Errorf("preview %s: %v", name, err)
		}
		if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tok, Password: pw}); kind(err) != "NotFound" {
			t.Errorf("aceite %s: %v", name, err)
		}
	}
}

// Dez aceites simultâneos do mesmo convite: um vence, nenhum estado pela metade.
func TestIntegrationAcceptConcurrent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	r := e.invite(t, ops, e.school, "p@x.io", "Prof Nova", reqctx.RoleTeacher)
	var wg sync.WaitGroup
	results := make(chan error, 10)
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tokenOf(r.Link), Password: pw})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		if err == nil {
			won++
		} else if kind(err) != "NotFound" {
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if won != 1 {
		t.Fatalf("%d aceites venceram", won)
	}
	if role, err := e.repo.ActiveRole(ctx, r.User.ID, e.school); err != nil || role != reqctx.RoleTeacher {
		t.Fatalf("vínculo final: %q %v", role, err)
	}
}

func ptrStatus(s domain.Status) *domain.Status { return &s }
