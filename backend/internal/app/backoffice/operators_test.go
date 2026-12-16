package backoffice_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

type boEnv struct {
	svc      *backoffice.Service
	ids      *appidentity.Service
	repo     *memrepo.Repo
	clock    *sys.FixedClock
	appToken func(t *testing.T) string
}

func newBOEnv(t *testing.T) boEnv {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	idgen := &sys.SeqIDGen{}
	appSigner := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, idgen)
	ids := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo, Signer: appSigner,
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: idgen,
	})
	svc := backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: ids, Clock: clock, IDs: idgen,
		Operators: repo, Audit: repo, Sessions: repo,
		Auth: &backoffice.OperatorAuth{
			Signer: appidentity.NewSigner(priv, "didax", backoffice.OperatorAudience, backoffice.OperatorTokenTTL, clock, idgen),
			Public: pub, Hasher: appidentity.NewHasher(appidentity.MinCost),
		},
	})
	return boEnv{svc: svc, ids: ids, repo: repo, clock: clock, appToken: func(t *testing.T) string {
		tok, _, _, err := appSigner.Issue("usr_x", "X", "coordenador", "sch_a", nil)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}}
}

// seedSchoolA monta a escola de teste (antes vinha da importação, que saiu
// na SPEC-025): professores Márcia e João, coordenadora Célia e três alunos;
// 5º ano A (Português, Márcia) com Ana e Bruno; 5º ano B (Matemática, João)
// com Bruno e Carla. Devolve o convite de cada pessoa, pelo nome.
func seedSchoolA(t *testing.T, e boEnv) map[string]string {
	t.Helper()
	ctx := context.Background()
	people := []domainid.User{
		{ID: "usr_marcia", Name: "Márcia Lima", Email: "marcia@escola.com", Username: "marcia.lima", Role: lessonplan.RoleProfessor},
		{ID: "usr_joao", Name: "João Pedro", Username: "joao.prof", Role: lessonplan.RoleProfessor},
		{ID: "usr_celia", Name: "Célia Reis", Email: "celia@escola.com", Username: "celia.reis", Role: lessonplan.RoleCoordinator},
		{ID: "stu_ana", Name: "Ana Souza", Username: "ana.souza", Role: lessonplan.RoleStudent},
		{ID: "stu_bruno", Name: "Bruno Melo", Email: "familia.melo@mail.com", Username: "bruno.melo", Role: lessonplan.RoleStudent},
		{ID: "stu_carla", Name: "Carla Dias", Username: "carla.d", Role: lessonplan.RoleStudent},
	}
	tokens := map[string]string{}
	for _, u := range people {
		u.TenantID = "sch_a"
		if _, err := e.ids.CreatePendingUser(ctx, u); err != nil {
			t.Fatal(err)
		}
		inv, err := e.ids.IssueInvite(ctx, u.ID, 0)
		if err != nil {
			t.Fatal(err)
		}
		tokens[u.Name] = inv.Token
	}
	now := e.clock.Now()
	add := func(id, name, subject, teacher string, students ...classroom.Student) {
		c, err := classroom.New(id, "sch_a", teacher, name, "5º ano", subject, now)
		if err != nil {
			t.Fatal(err)
		}
		c.Students = students
		if err := e.repo.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	ana := classroom.Student{ID: "stu_ana", Name: "Ana Souza", CreatedAt: now}
	bruno := classroom.Student{ID: "stu_bruno", Name: "Bruno Melo", Email: "familia.melo@mail.com", CreatedAt: now}
	carla := classroom.Student{ID: "stu_carla", Name: "Carla Dias", CreatedAt: now}
	add("cls_5a", "5º ano A", "Português", "usr_marcia", ana, bruno)
	add("cls_5b", "5º ano B", "Matemática", "usr_joao", bruno, carla)
	return tokens
}

// BO-01, BO-02, BO-03: criar operador, entrar, verificar, sair.
func TestOperatorLoginVerifyLogout(t *testing.T) {
	e := newBOEnv(t)
	ctx := context.Background()
	o, password, err := e.svc.CreateOperator(ctx, " Ops@Didax.com.br ", "Operadora")
	if err != nil {
		t.Fatal(err)
	}
	if o.PasswordHash != "" || len(password) < 20 || o.Email != "ops@didax.com.br" {
		t.Fatalf("operador = %+v, senha de %d chars", o, len(password))
	}
	if _, _, err := e.svc.CreateOperator(ctx, "ops@didax.com.br", "Outra"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("e-mail duplicado = %v", err)
	}

	if _, err := e.svc.OperatorLogin(ctx, "ops@didax.com.br", "errada"); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("senha errada = %v", err)
	}
	if _, err := e.svc.OperatorLogin(ctx, "ninguem@didax.com.br", password); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("e-mail desconhecido = %v", err)
	}
	sess, err := e.svc.OperatorLogin(ctx, "OPS@didax.com.br", password)
	if err != nil {
		t.Fatal(err)
	}
	if !sess.ExpiresAt.Equal(e.clock.Now().Add(30 * time.Minute)) {
		t.Errorf("expira em %v", sess.ExpiresAt)
	}
	ref, jti, err := e.svc.VerifyOperator(ctx, sess.Token)
	if err != nil || ref.Email != "ops@didax.com.br" || jti == "" {
		t.Fatalf("verify = %+v %q %v", ref, jti, err)
	}

	// Token do app (escola) não vale no backoffice: audiência diferente.
	if _, _, err := e.svc.VerifyOperator(ctx, e.appToken(t)); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("token de escola aceito no backoffice: %v", err)
	}
	// Expirado.
	e.clock.T = e.clock.T.Add(31 * time.Minute)
	if _, _, err := e.svc.VerifyOperator(ctx, sess.Token); err == nil {
		t.Fatal("token expirado aceito")
	}
	e.clock.T = e.clock.T.Add(-31 * time.Minute)

	// Logout revoga.
	if err := e.svc.OperatorLogout(ctx, jti); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.VerifyOperator(ctx, sess.Token); err == nil {
		t.Fatal("token revogado aceito")
	}

	// Desativar corta o acesso na hora, mesmo com token válido.
	sess2, _ := e.svc.OperatorLogin(ctx, "ops@didax.com.br", password)
	if _, err := e.svc.SetOperatorStatus(ctx, "ops@didax.com.br", operator.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.VerifyOperator(ctx, sess2.Token); err == nil {
		t.Fatal("operador desativado continua com acesso")
	}
	if _, err := e.svc.OperatorLogin(ctx, "ops@didax.com.br", password); err == nil {
		t.Fatal("operador desativado entrou")
	}
}

// BO-06: toda ação do operador fica na auditoria, sem token de convite.
func TestAuditRecordsOperatorActions(t *testing.T) {
	e := newBOEnv(t)
	_, password, _ := e.svc.CreateOperator(context.Background(), "ops@didax.com.br", "Ops")
	sess, err := e.svc.OperatorLogin(context.Background(), "ops@didax.com.br", password)
	if err != nil {
		t.Fatal(err)
	}
	ctx := backoffice.WithOperator(context.Background(), sess.Operator)

	if _, err := e.svc.CreateSchool(ctx, "sch_a", testProfile("Escola A", 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "coordenador", Name: "Célia Reis", Email: "celia@escola.com"}); err != nil {
		t.Fatal(err)
	}
	users, _ := e.svc.SchoolUsers(ctx, "sch_a")
	inv, err := e.svc.IssueInviteByID(ctx, users[0].ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SetUserStatusByID(ctx, users[0].ID, domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SetSchoolStatus(ctx, "sch_a", school.StatusSuspended); err != nil {
		t.Fatal(err)
	}

	list, err := e.svc.ListAudit(ctx, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, a := range list {
		actions = append(actions, a.Action)
		if a.OperatorEmail != "ops@didax.com.br" {
			t.Errorf("ação %s sem operador: %+v", a.Action, a)
		}
		if strings.Contains(a.Detail+a.Target, inv.Token) {
			t.Fatal("token de convite vazou para a auditoria")
		}
	}
	want := []string{"escola.suspender", "usuario.desativar", "convite.emitir", "usuario.adicionar", "escola.criar", "login"}
	if strings.Join(actions, ",") != strings.Join(want, ",") {
		t.Fatalf("auditoria = %v, quer %v", actions, want)
	}
	bySchool, _ := e.svc.ListAudit(ctx, "sch_a", 0)
	if len(bySchool) != 5 {
		t.Fatalf("filtro por escola = %d", len(bySchool))
	}
}

// A CLI aparece na auditoria quando não há operador no contexto.
func TestAuditDefaultsToCLI(t *testing.T) {
	e := newBOEnv(t)
	if _, err := e.svc.CreateSchool(context.Background(), "sch_a", testProfile("A", 2)); err != nil {
		t.Fatal(err)
	}
	list, _ := e.svc.ListAudit(context.Background(), "", 0)
	if len(list) != 1 || list[0].OperatorEmail != "cli" {
		t.Fatalf("auditoria = %+v", list)
	}
}

// BO-04, BO-05: visões da escola.
func TestSchoolViews(t *testing.T) {
	e := newBOEnv(t)
	ctx := context.Background()
	_, _ = e.svc.CreateSchool(ctx, "sch_a", testProfile("Escola A", 3))
	_, _ = e.svc.CreateSchool(ctx, "sch_b", testProfile("Escola B", 4))
	tokens := seedSchoolA(t, e)
	if err := e.ids.AcceptInvite(ctx, tokens["Márcia Lima"], "senha-marcia"); err != nil {
		t.Fatal(err)
	}

	stats, err := e.svc.ListSchoolStats(ctx)
	if err != nil || len(stats) != 2 {
		t.Fatalf("stats = %+v %v", stats, err)
	}
	a := stats[0]
	if a.Users != 6 || a.Active != 1 || a.Pending != 5 || a.Students != 3 || a.Classes != 2 {
		t.Fatalf("stats sch_a = %+v", a)
	}
	if stats[1].Users != 0 {
		t.Fatalf("stats sch_b = %+v", stats[1])
	}

	users, err := e.svc.SchoolUsers(ctx, "sch_a")
	if err != nil || len(users) != 6 {
		t.Fatalf("users = %v", err)
	}
	if users[0].Role != lessonplan.RoleCoordinator || users[len(users)-1].Role != lessonplan.RoleStudent {
		t.Errorf("ordem por papel = %s … %s", users[0].Role, users[len(users)-1].Role)
	}
	for _, u := range users {
		if u.Name != "Bruno Melo" {
			continue
		}
		var got []string
		for _, c := range u.Classes {
			got = append(got, c.Name+"/"+c.Subject)
		}
		if strings.Join(got, "|") != "5º ano A/Português|5º ano B/Matemática" {
			t.Errorf("turmas do Bruno = %v", got)
		}
	}
	classes, err := e.svc.SchoolClasses(ctx, "sch_a")
	if err != nil || len(classes) != 2 || classes[0].OwnerName != "Márcia Lima" || classes[0].Students != 2 {
		t.Fatalf("classes = %+v %v", classes, err)
	}
	if _, err := e.svc.SchoolUsers(ctx, "sch_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente = %v", err)
	}
	u, err := e.svc.UserByID(ctx, users[0].ID)
	if err != nil || u.PasswordHash != "" {
		t.Fatalf("UserByID = %+v %v", u, err)
	}
}

func TestBackofficeNotConfigured(t *testing.T) {
	svc := backoffice.New(backoffice.Deps{})
	if _, err := svc.OperatorLogin(context.Background(), "a@b.c", "x"); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("login sem config = %v", err)
	}
	if _, _, err := svc.CreateOperator(context.Background(), "a@b.c", "x"); lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("create sem config = %v", err)
	}
	if _, _, err := svc.VerifyOperator(context.Background(), "x"); err == nil {
		t.Fatal("verify sem config aceitou")
	}
}

// classesOf devolve "nome da turma" de cada usuário, pelo nome do usuário.
func classesOf(t *testing.T, e boEnv, schoolID string) map[string]string {
	t.Helper()
	users, err := e.svc.SchoolUsers(context.Background(), schoolID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, u := range users {
		names := make([]string, 0, len(u.Classes))
		for _, c := range u.Classes {
			names = append(names, c.Name)
		}
		out[u.Name] = strings.Join(names, "|")
	}
	return out
}

// O backoffice mostra as turmas como o app: as do professor são as de que ele
// é dono; as do aluno, as em que está matriculado. O ClassIDs do usuário não
// conta (turma criada no app não entra nele; turma passada adiante não sai).
func TestSchoolUsersClassesFollowOwnerAndEnrollment(t *testing.T) {
	e := newBOEnv(t)
	ctx := context.Background()
	_, _ = e.svc.CreateSchool(ctx, "sch_a", testProfile("Escola A", 3))
	seedSchoolA(t, e)
	// Fernanda tem a 5B no ClassIDs, mas o professor da 5B é o João.
	if _, err := e.ids.CreatePendingUser(ctx, domainid.User{ID: "usr_fer", Name: "Fernanda Sales", Email: "fernanda@escola.com",
		Username: "fernanda.sales", Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_5b"}}); err != nil {
		t.Fatal(err)
	}
	got := classesOf(t, e, "sch_a")
	if got["Fernanda Sales"] != "" || got["João Pedro"] != "5º ano B" || got["Bruno Melo"] != "5º ano A|5º ano B" {
		t.Fatalf("turmas = %v", got)
	}

	// Turma criada pela Márcia no app: só o dono é gravado.
	var marcia string
	all, _ := e.svc.SchoolUsers(ctx, "sch_a")
	for _, u := range all {
		if u.Name == "Márcia Lima" {
			marcia = u.ID
		}
	}
	own, _ := classroom.New("cls_app", "sch_a", marcia, "9º ano C", "9º ano", "Ciências", e.clock.Now())
	if err := e.repo.InsertClass(ctx, own); err != nil {
		t.Fatal(err)
	}
	if got := classesOf(t, e, "sch_a"); got["Márcia Lima"] != "5º ano A|9º ano C" {
		t.Fatalf("turma criada no app = %v", got["Márcia Lima"])
	}

	// A 5A passa para o João: sai da Márcia, entra no João.
	c5a, _ := e.repo.FindClassByID(ctx, "sch_a", "cls_5a")
	if err := c5a.SetTeacher("usr_joao", "Português", e.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if err := e.repo.UpdateClass(ctx, c5a); err != nil {
		t.Fatal(err)
	}
	got = classesOf(t, e, "sch_a")
	if got["Márcia Lima"] != "9º ano C" || got["João Pedro"] != "5º ano A|5º ano B" {
		t.Fatalf("depois de trocar o dono = %v", got)
	}
}

// BO-02: usando, a sessão renova; parada 30 min, cai; nunca passa de 12 h do
// login. Revogado ou desativado não renova.
func TestOperatorSessionRefresh(t *testing.T) {
	e := newBOEnv(t)
	ctx := context.Background()
	if _, _, err := e.svc.CreateOperator(ctx, "ops@didax.com.br", "Operadora"); err != nil {
		t.Fatal(err)
	}
	// A senha é aleatória: grava uma conhecida.
	o, _ := e.repo.FindOperatorByEmail(ctx, "ops@didax.com.br")
	o.PasswordHash, _ = appidentity.NewHasher(appidentity.MinCost).Hash("senha-forte-123")
	if err := e.repo.UpdateOperator(ctx, o); err != nil {
		t.Fatal(err)
	}
	login := e.clock.Now()
	sess, err := e.svc.OperatorLogin(ctx, "ops@didax.com.br", "senha-forte-123")
	if err != nil {
		t.Fatal(err)
	}

	// Uso contínuo: renova a cada 20 min, por 11 h e 40 min.
	tok := sess.Token
	for i := 0; i < 35; i++ {
		e.clock.T = e.clock.T.Add(20 * time.Minute)
		next, err := e.svc.RefreshOperator(ctx, tok)
		if err != nil {
			t.Fatalf("renovação %d (%v depois do login): %v", i, e.clock.Now().Sub(login), err)
		}
		want := e.clock.Now().Add(backoffice.OperatorTokenTTL)
		if cap := login.Add(backoffice.OperatorSessionMax); want.After(cap) {
			want = cap
		}
		if !next.ExpiresAt.Equal(want) {
			t.Fatalf("renovação %d expira em %v, quer %v", i, next.ExpiresAt, want)
		}
		tok = next.Token
	}
	// 11h40 + 20 min = 12 h: o teto vence, mesmo com token ainda válido antes.
	e.clock.T = e.clock.T.Add(20 * time.Minute)
	if _, err := e.svc.RefreshOperator(ctx, tok); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("renovou além de 12 h: %v", err)
	}
	if _, _, err := e.svc.VerifyOperator(ctx, tok); err == nil {
		t.Fatal("token aceito além de 12 h do login")
	}

	// Parado: depois de 30 min o token vence e não renova mais.
	e.clock.T = login
	sess, _ = e.svc.OperatorLogin(ctx, "ops@didax.com.br", "senha-forte-123")
	e.clock.T = e.clock.T.Add(31 * time.Minute)
	if _, err := e.svc.RefreshOperator(ctx, sess.Token); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("renovou token vencido: %v", err)
	}

	// Revogado (logout) não renova.
	e.clock.T = login
	sess, _ = e.svc.OperatorLogin(ctx, "ops@didax.com.br", "senha-forte-123")
	_, jti, _ := e.svc.VerifyOperator(ctx, sess.Token)
	if err := e.svc.OperatorLogout(ctx, jti); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.RefreshOperator(ctx, sess.Token); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("renovou token revogado: %v", err)
	}

	// Desativado não renova (BO-03).
	sess, _ = e.svc.OperatorLogin(ctx, "ops@didax.com.br", "senha-forte-123")
	if _, err := e.svc.SetOperatorStatus(ctx, "ops@didax.com.br", operator.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.RefreshOperator(ctx, sess.Token); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("operador desativado renovou: %v", err)
	}
}
