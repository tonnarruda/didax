package identity_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// fixture de SPEC-015: serviço com memrepo, convites e escolas.
type fixture struct {
	svc   *identity.Service
	repo  *memrepo.Repo
	clock *sys.FixedClock
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	priv, _, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	svc := identity.New(identity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Signer: identity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{}),
		Hasher: identity.NewHasher(identity.MinCost),
		Clock:  clock, IDs: &sys.SeqIDGen{},
	})
	sc, _ := school.New("sch_a", "Escola A", clock.Now())
	if err := repo.InsertSchool(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	return fixture{svc: svc, repo: repo, clock: clock}
}

func (f fixture) pendingStudent(t *testing.T) *domainid.User {
	t.Helper()
	u, err := f.svc.CreatePendingUser(context.Background(), domainid.User{
		Username: "Ana.Souza.5a", Name: "Ana Souza", Role: lessonplan.RoleStudent, TenantID: "sch_a",
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func codeOf(err error) lessonplan.Code { return lessonplan.CodeOf(err) }

// US-05: importado nasce pendente, sem senha, com ID de aluno.
func TestCreatePendingUser(t *testing.T) {
	f := newFixture(t)
	u := f.pendingStudent(t)
	if u.Status != domainid.StatusPending || u.PasswordHash != "" {
		t.Fatalf("pendente = %+v", u)
	}
	if u.Username != "ana.souza.5a" {
		t.Errorf("usuário não normalizado: %q", u.Username)
	}
	if len(u.ID) < 4 || u.ID[:4] != "stu_" {
		t.Errorf("ID do aluno = %q", u.ID)
	}
	stored, _ := f.repo.FindUserByID(context.Background(), u.ID)
	if stored.PasswordHash != "" || stored.Status != domainid.StatusPending {
		t.Fatalf("gravado = %+v", stored)
	}
}

// US-04: pendente não entra, mesmo que alguém adivinhe uma senha.
func TestPendingUserCannotLogin(t *testing.T) {
	f := newFixture(t)
	f.pendingStudent(t)
	_, err := f.svc.Login(context.Background(), identity.Credentials{Login: "ana.souza.5a", Password: ""})
	if err == nil {
		t.Fatal("senha vazia deveria falhar")
	}
	_, err = f.svc.Login(context.Background(), identity.Credentials{Login: "ana.souza.5a", Password: "qualquer123"})
	if !identity.IsUnauthorized(err) {
		t.Fatalf("pendente = %v, quer não autorizado", err)
	}
}

// IV-01, IV-06, IV-07, US-04, LG-02: ciclo completo do convite.
func TestInviteLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)

	inv, err := f.svc.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Token) < 40 {
		t.Fatalf("token curto demais: %d", len(inv.Token))
	}
	if !inv.ExpiresAt.Equal(f.clock.Now().Add(domainid.InviteTTLDefault)) {
		t.Errorf("expira em %v", inv.ExpiresAt)
	}
	if _, err := f.repo.FindInvite(ctx, inv.Token); err == nil {
		t.Fatal("o token cru não pode ser a chave gravada (IV-01)")
	}

	p, err := f.svc.InspectInvite(ctx, inv.Token)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ana Souza" || p.Login != "ana.souza.5a" || p.SchoolName != "Escola A" {
		t.Fatalf("preview = %+v", p)
	}

	if err := f.svc.AcceptInvite(ctx, inv.Token, "minhasenha1"); err != nil {
		t.Fatal(err)
	}
	stored, _ := f.repo.FindUserByID(ctx, u.ID)
	if stored.Status != domainid.StatusActive || stored.PasswordHash == "" {
		t.Fatalf("depois de aceitar = %+v", stored)
	}

	sess, err := f.svc.Login(ctx, identity.Credentials{Login: "ANA.SOUZA.5A", Password: "minhasenha1"})
	if err != nil {
		t.Fatalf("login por usuário: %v", err)
	}
	if sess.User.ID != u.ID || sess.User.Role != lessonplan.RoleStudent {
		t.Errorf("sessão = %+v", sess.User)
	}
}

// IV-03: uso único.
func TestInviteIsSingleUse(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	inv, _ := f.svc.IssueInvite(ctx, u.ID, 0)
	if err := f.svc.AcceptInvite(ctx, inv.Token, "primeira123"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AcceptInvite(ctx, inv.Token, "segunda1234"); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("reuso = %v, quer not_found", err)
	}
	if _, err := f.svc.InspectInvite(ctx, inv.Token); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("inspect após uso = %v", err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "ana.souza.5a", Password: "segunda1234"}); err == nil {
		t.Fatal("a segunda senha não pode ter sido gravada")
	}
}

// IV-03: corrida entre dois aceites do mesmo token.
func TestInviteConcurrentAcceptOnlyOneWins(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	inv, _ := f.svc.IssueInvite(ctx, u.ID, 0)

	const n = 8
	var wg sync.WaitGroup
	results := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- f.svc.AcceptInvite(ctx, inv.Token, "concorrente1")
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for err := range results {
		if err == nil {
			ok++
		} else if codeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("%d aceites venceram, quer exatamente 1", ok)
	}
}

// IV-02: expirado não vale.
func TestInviteExpires(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	inv, _ := f.svc.IssueInvite(ctx, u.ID, time.Hour)
	f.clock.T = f.clock.T.Add(time.Hour)
	if _, err := f.svc.InspectInvite(ctx, inv.Token); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("expirado = %v", err)
	}
	if err := f.svc.AcceptInvite(ctx, inv.Token, "minhasenha1"); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aceite expirado = %v", err)
	}
}

// IV-04: convite novo revoga o anterior.
func TestReissueRevokesPreviousInvite(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	first, _ := f.svc.IssueInvite(ctx, u.ID, 0)
	second, err := f.svc.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if first.Token == second.Token {
		t.Fatal("tokens iguais")
	}
	if err := f.svc.AcceptInvite(ctx, first.Token, "minhasenha1"); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("convite antigo = %v, quer revogado", err)
	}
	if err := f.svc.AcceptInvite(ctx, second.Token, "minhasenha1"); err != nil {
		t.Fatalf("convite novo: %v", err)
	}
}

// US-07 + IV-07: senha fraca não queima o convite.
func TestWeakPasswordKeepsInviteUsable(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	inv, _ := f.svc.IssueInvite(ctx, u.ID, 0)
	if err := f.svc.AcceptInvite(ctx, inv.Token, "curta"); codeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("senha curta = %v, quer validation", err)
	}
	if err := f.svc.AcceptInvite(ctx, inv.Token, "agora-sim-1"); err != nil {
		t.Fatalf("convite deveria continuar válido: %v", err)
	}
}

// IV-05: convite para usuário ativo redefine a senha.
func TestInviteResetsPasswordOfActiveUser(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.CreateUser(ctx, domainid.User{
		ID: "usr_prof", Email: "prof@escola.com", Name: "Prof", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}, "antiga-123"); err != nil {
		t.Fatal(err)
	}
	inv, err := f.svc.IssueInvite(ctx, "usr_prof", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AcceptInvite(ctx, inv.Token, "nova-senha-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "prof@escola.com", Password: "antiga-123"}); err == nil {
		t.Fatal("senha antiga ainda funciona")
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Email: "prof@escola.com", Password: "nova-senha-1"}); err != nil {
		t.Fatalf("senha nova (campo email legado): %v", err)
	}
}

// IV-05, IV-08, US-06: desativado não recebe nem usa convite, e não entra.
func TestDisabledUser(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	inv, _ := f.svc.IssueInvite(ctx, u.ID, 0)
	if _, err := f.svc.SetUserStatus(ctx, u.ID, domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AcceptInvite(ctx, inv.Token, "minhasenha1"); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aceite de desativado = %v", err)
	}
	if _, err := f.svc.IssueInvite(ctx, u.ID, 0); codeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("convite para desativado = %v", err)
	}

	// Reativar quem nunca definiu senha volta para pendente, não para ativo.
	back, err := f.svc.SetUserStatus(ctx, u.ID, domainid.StatusActive)
	if err != nil {
		t.Fatal(err)
	}
	if back.Status != domainid.StatusPending {
		t.Fatalf("reativado sem senha = %s, quer pending", back.Status)
	}

	// Ativo com senha, desativado, não entra.
	if err := f.svc.CreateUser(ctx, domainid.User{
		ID: "usr_x", Email: "x@escola.com", Name: "X", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}, "senha-xxx-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.SetUserStatus(ctx, "usr_x", domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	// Senha certa: o motivo é dito. Senha errada: resposta genérica (não revela a conta).
	_, err = f.svc.Login(ctx, identity.Credentials{Login: "x@escola.com", Password: "senha-xxx-1"})
	if reason, ok := identity.AccessDeniedReason(err); !ok || reason != identity.ReasonAccountDisabled {
		t.Fatalf("desativado com senha certa = %v", err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "x@escola.com", Password: "errada-123"}); !identity.IsUnauthorized(err) {
		t.Fatalf("desativado com senha errada = %v, quer genérico", err)
	}
	if _, err := f.svc.SetUserStatus(ctx, "usr_x", "pending"); codeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("status pending pelo operador = %v", err)
	}
}

// SC-03, IV-08: escola suspensa bloqueia login, refresh e convite.
func TestSuspendedSchoolBlocksAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.CreateUser(ctx, domainid.User{
		ID: "usr_p", Email: "p@escola.com", Name: "P", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}, "senha-ppp-1"); err != nil {
		t.Fatal(err)
	}
	sess, err := f.svc.Login(ctx, identity.Credentials{Login: "p@escola.com", Password: "senha-ppp-1"})
	if err != nil {
		t.Fatal(err)
	}
	u := f.pendingStudent(t)
	inv, _ := f.svc.IssueInvite(ctx, u.ID, 0)

	sc, _ := f.repo.FindSchool(ctx, "sch_a")
	_ = sc.SetStatus(school.StatusSuspended, f.clock.Now())
	if err := f.repo.UpdateSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}

	_, err = f.svc.Login(ctx, identity.Credentials{Login: "p@escola.com", Password: "senha-ppp-1"})
	if reason, ok := identity.AccessDeniedReason(err); !ok || reason != identity.ReasonSchoolSuspended {
		t.Fatalf("login com escola suspensa = %v", err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "p@escola.com", Password: "errada-123"}); !identity.IsUnauthorized(err) {
		t.Fatalf("escola suspensa com senha errada = %v, quer genérico", err)
	}
	if _, err := f.svc.Refresh(ctx, sess.RefreshToken); !identity.IsUnauthorized(err) {
		t.Fatalf("refresh com escola suspensa = %v", err)
	}
	if _, err := f.svc.InspectInvite(ctx, inv.Token); codeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("convite com escola suspensa = %v", err)
	}

	_ = sc.SetStatus(school.StatusActive, f.clock.Now())
	_ = f.repo.UpdateSchool(ctx, sc)
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "p@escola.com", Password: "senha-ppp-1"}); err != nil {
		t.Fatalf("reativada: %v", err)
	}
}

// SC-04: tenant sem escola cadastrada (dados antigos) continua entrando.
func TestTenantWithoutSchoolRecordStillLogsIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.CreateUser(ctx, domainid.User{
		ID: "usr_old", Email: "old@legado.com", Name: "Old", Role: lessonplan.RoleProfessor, TenantID: "sch_legado",
	}, "senha-old-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "old@legado.com", Password: "senha-old-1"}); err != nil {
		t.Fatalf("tenant legado: %v", err)
	}
}

// US-04: refresh de usuário desativado depois do login é recusado.
func TestRefreshRefusedAfterUserDisabled(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.CreateUser(ctx, domainid.User{
		ID: "usr_r", Email: "r@escola.com", Name: "R", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}, "senha-rrr-1"); err != nil {
		t.Fatal(err)
	}
	sess, _ := f.svc.Login(ctx, identity.Credentials{Login: "r@escola.com", Password: "senha-rrr-1"})
	if _, err := f.svc.SetUserStatus(ctx, "usr_r", domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Refresh(ctx, sess.RefreshToken); !identity.IsUnauthorized(err) {
		t.Fatalf("refresh de desativado = %v", err)
	}
}

func TestInspectEmptyOrUnknownToken(t *testing.T) {
	f := newFixture(t)
	for _, tok := range []string{"", "   ", "nao-existe"} {
		if _, err := f.svc.InspectInvite(context.Background(), tok); codeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("token %q = %v", tok, err)
		}
	}
}

func TestInvitesNotConfigured(t *testing.T) {
	svc, _, _ := newService(t)
	if _, err := svc.IssueInvite(context.Background(), "x", 0); codeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("sem InviteStore = %v", err)
	}
	if _, err := svc.InspectInvite(context.Background(), "x"); codeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("sem InviteStore = %v", err)
	}
}

// BO-15: login e refresh registram o último acesso.
func TestLoginAndRefreshTouchLastLogin(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.CreateUser(ctx, domainid.User{ID: "usr_l", Email: "l@escola.com", Name: "L", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}, "senha-lll-1"); err != nil {
		t.Fatal(err)
	}
	u, _ := f.repo.FindUserByID(ctx, "usr_l")
	if u.LastLoginAt != nil {
		t.Fatal("sem login ainda")
	}
	sess, err := f.svc.Login(ctx, identity.Credentials{Login: "l@escola.com", Password: "senha-lll-1"})
	if err != nil {
		t.Fatal(err)
	}
	u, _ = f.repo.FindUserByID(ctx, "usr_l")
	if u.LastLoginAt == nil || !u.LastLoginAt.Equal(f.clock.Now()) {
		t.Fatalf("login não registrou: %v", u.LastLoginAt)
	}
	f.clock.T = f.clock.T.Add(time.Hour)
	if _, err := f.svc.Refresh(ctx, sess.RefreshToken); err != nil {
		t.Fatal(err)
	}
	u, _ = f.repo.FindUserByID(ctx, "usr_l")
	if !u.LastLoginAt.Equal(f.clock.Now()) {
		t.Fatalf("refresh não atualizou: %v", u.LastLoginAt)
	}
	// Senha errada não conta como acesso.
	f.clock.T = f.clock.T.Add(time.Hour)
	_, _ = f.svc.Login(ctx, identity.Credentials{Login: "l@escola.com", Password: "errada"})
	u, _ = f.repo.FindUserByID(ctx, "usr_l")
	if u.LastLoginAt.Equal(f.clock.Now()) {
		t.Fatal("tentativa falha registrou acesso")
	}
}

// IV-05 + BACKLOG: o link reemitido redefine a senha e encerra as sessões
// abertas com a senha antiga (quem perdeu o celular não fica logado nele).
func TestReissuedInviteRevokesOpenSessions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := f.pendingStudent(t)
	first, err := f.svc.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AcceptInvite(ctx, first.Token, "senha-antiga-1"); err != nil {
		t.Fatal(err)
	}
	old, err := f.svc.Login(ctx, identity.Credentials{Login: "ana.souza.5a", Password: "senha-antiga-1"})
	if err != nil {
		t.Fatal(err)
	}

	again, err := f.svc.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AcceptInvite(ctx, again.Token, "senha-nova-22"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Refresh(ctx, old.RefreshToken); !identity.IsUnauthorized(err) {
		t.Fatalf("sessão da senha antiga deveria parar de renovar, err = %v", err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "ana.souza.5a", Password: "senha-nova-22"}); err != nil {
		t.Fatalf("login com a senha nova: %v", err)
	}
}

// Usuário obrigatório: quem chega sem usuário ganha "nome.sobrenome" e entra
// pelos dois; cadastros antigos são completados pelo backfill sem mudar quem
// já tinha usuário.
func TestUsernameRequiredAndBackfill(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.CreateUser(ctx, domainid.User{
		ID: "usr_ana", Email: "ana@escola.com", Name: "Prof. Ana Silva", Role: lessonplan.RoleProfessor, TenantID: "sch_a",
	}, "senha-forte-1"); err != nil {
		t.Fatal(err)
	}
	for _, login := range []string{"ana@escola.com", "ana.silva", "ANA.SILVA"} {
		if _, err := f.svc.Login(ctx, identity.Credentials{Login: login, Password: "senha-forte-1"}); err != nil {
			t.Fatalf("login %q: %v", login, err)
		}
	}

	// Legados gravados direto no repositório, como antes do usuário obrigatório.
	legacy := []domainid.User{
		{ID: "usr_l1", Email: "outra.ana@escola.com", Name: "Ana Silva", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusActive},
		{ID: "usr_l2", Email: "x@escola.com", Name: "X", Role: lessonplan.RoleCoordinator, TenantID: "sch_a", Status: domainid.StatusActive},
		{ID: "usr_l3", Email: "sem.nome@escola.com", Name: "???", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusActive},
		{ID: "stu_old", Username: "bia.5a", Name: "Bia Souza", Role: lessonplan.RoleStudent, TenantID: "sch_a", Status: domainid.StatusPending},
	}
	for i := range legacy {
		if err := f.repo.InsertUser(ctx, &legacy[i]); err != nil {
			t.Fatal(err)
		}
	}
	res, err := f.svc.BackfillUsernames(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Filled != 2 || len(res.Skipped) != 1 || res.Skipped[0] != "usr_l3" {
		t.Fatalf("backfill = %+v", res)
	}
	want := map[string]string{"usr_l1": "ana.silva2", "usr_l2": "x01", "usr_l3": "", "stu_old": "bia.5a", "usr_ana": "ana.silva"}
	for id, w := range want {
		u, _ := f.repo.FindUserByID(ctx, id)
		if u.Username != w {
			t.Errorf("%s: usuário = %q, quer %q", id, u.Username, w)
		}
	}
	// Idempotente.
	if again, _ := f.svc.BackfillUsernames(ctx); again.Filled != 0 {
		t.Fatalf("segunda rodada preencheu %d", again.Filled)
	}
}
