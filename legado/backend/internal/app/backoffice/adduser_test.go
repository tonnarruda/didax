package backoffice_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

type env struct {
	svc   *backoffice.Service
	ids   *appidentity.Service
	repo  *memrepo.Repo
	clock *sys.FixedClock
}

func newEnv(t *testing.T) env {
	t.Helper()
	priv, _, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	idgen := &sys.SeqIDGen{}
	ids := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, idgen),
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: idgen,
	})
	svc := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: ids, Clock: clock, IDs: idgen})
	if _, err := svc.CreateSchool(context.Background(), "sch_a", testProfile("Escola A", 5)); err != nil {
		t.Fatal(err)
	}
	return env{svc: svc, ids: ids, repo: repo, clock: clock}
}

func (e env) user(t *testing.T, login string) *domainid.User {
	t.Helper()
	u, err := e.ids.FindByLogin(context.Background(), login)
	if err != nil {
		t.Fatalf("usuário %q: %v", login, err)
	}
	return u
}

// BO-16: cadastrar a coordenadora pelo backoffice, com convite na hora.
func TestAddUserCoordinator(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "coordenador", Name: "Ana Diretora", Email: "Ana.Diretora@Escola.com.br"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Login != "ana.diretora@escola.com.br" || u.InviteToken == "" || u.Role != lessonplan.RoleCoordinator || u.Username != "ana.diretora" {
		t.Fatalf("resultado = %+v", u)
	}
	stored := e.user(t, "ana.diretora@escola.com.br")
	if stored.Status != domainid.StatusPending || stored.TenantID != "sch_a" {
		t.Fatalf("gravado = %+v", stored)
	}
	if err := e.ids.AcceptInvite(ctx, u.InviteToken, "senha-diretora"); err != nil {
		t.Fatalf("convite da diretora: %v", err)
	}
	_, err = e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "coordenador", Name: "Ana Diretora", Email: "ana.diretora@escola.com.br"})
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("repetido = %v", err)
	}
}

// T-13 (SPEC-025 BO-02): o backoffice cadastra só a gestão; professor e aluno
// são da escola. Nada é gravado na recusa.
func TestAddUserOnlyStaff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for _, role := range []string{"professor", "aluno", "secretario"} {
		_, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: role, Name: "Fulano", Email: "f@x.com"})
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: %v, quer validation", role, err)
		}
	}
	for _, role := range []string{"administrador", "diretor"} {
		if _, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: role, Name: "Pessoa " + role, Email: role + "@x.com"}); err != nil {
			t.Errorf("%s: %v", role, err)
		}
	}
	cases := []backoffice.AddUserInput{
		{Role: "coordenador", Name: "", Email: "x@x.com"},
		{Role: "coordenador", Name: "X"},
		{Role: "coordenador", Name: "X", Email: "sem-arroba"},
	}
	for _, in := range cases {
		if _, err := e.svc.AddUser(ctx, "sch_a", in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%+v: %v", in, err)
		}
	}
	if users, _ := e.repo.ListUsersByTenant(ctx, "sch_a"); len(users) != 2 {
		t.Fatalf("gravou %d usuários, quer 2 (administrador e diretor)", len(users))
	}
}

// T-11 (SPEC-025 PF): a administração e a coordenação convidam professor;
// o professor ocupa vaga do contrato; o convite pode ser reenviado.
func TestInviteTeacherBySchool(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	admin := lessonplan.Actor{UserID: "usr_adm", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
	coord := lessonplan.Actor{UserID: "usr_c", Name: "Coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	prof := lessonplan.Actor{UserID: "usr_p", Name: "Prof", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	dir := lessonplan.Actor{UserID: "usr_d", Name: "Dir", Role: lessonplan.RoleDirector, TenantID: "sch_a"}

	res, err := e.svc.InviteTeacher(ctx, admin, "Bia Souza", "bia@escola.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Role != lessonplan.RoleProfessor || res.InviteToken == "" {
		t.Fatalf("convite = %+v", res)
	}
	if u := e.user(t, "bia@escola.com"); u.Status != domainid.StatusPending || u.TenantID != "sch_a" || u.Username != "bia.souza" {
		t.Fatalf("professora gravada = %+v", u)
	}
	if _, err := e.svc.InviteTeacher(ctx, coord, "Caio Lima", "caio@escola.com"); err != nil {
		t.Fatalf("coordenação convidando = %v", err)
	}
	for _, a := range []lessonplan.Actor{prof, dir} {
		if _, err := e.svc.InviteTeacher(ctx, a, "X Y", "xy@escola.com"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Fatalf("%s convidando = %v", a.Role, err)
		}
	}
	if _, err := e.svc.InviteTeacher(ctx, admin, "Bia Souza", "bia@escola.com"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("repetido = %v", err)
	}
	if _, err := e.svc.InviteTeacher(ctx, admin, "Sem Email", ""); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem e-mail = %v", err)
	}
	// Limite do contrato: dois professores pendentes já ocupam as duas vagas.
	if _, err := e.svc.SetSchoolTeacherLimit(ctx, "sch_a", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.InviteTeacher(ctx, admin, "Dora Reis", "dora@escola.com"); err == nil {
		t.Fatal("convite acima do limite deveria ser recusado")
	} else if _, ok := school.IsTeacherLimit(err); !ok {
		t.Fatalf("limite = %v", err)
	}
	// Reenviar: o convite antigo deixa de valer, o novo funciona.
	bia := e.user(t, "bia@escola.com")
	again, err := e.svc.ReissueTeacherInvite(ctx, coord, bia.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.ids.AcceptInvite(ctx, res.InviteToken, "senha-bia-123"); err == nil {
		t.Fatal("o convite antigo ainda vale")
	}
	if err := e.ids.AcceptInvite(ctx, again.InviteToken, "senha-bia-123"); err != nil {
		t.Fatalf("convite novo = %v", err)
	}
	if _, err := e.svc.ReissueTeacherInvite(ctx, coord, bia.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reenviar para quem já entrou = %v", err)
	}
	other := lessonplan.Actor{UserID: "usr_o", Role: lessonplan.RoleAdmin, TenantID: "sch_b"}
	if _, err := e.svc.ReissueTeacherInvite(ctx, other, bia.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola = %v", err)
	}
}
