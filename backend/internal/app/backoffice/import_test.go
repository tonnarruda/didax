package backoffice_test

import (
	"context"
	"strings"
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

const classesCSV = `codigo;nome;serie;disciplina;professor
5A;5º ano A;5º ano;Português;marcia@escola.com
5B;5º ano B;5º ano;Matemática;joao.prof
`

const usersCSV = `papel;nome;email;usuario;turmas
professor;Márcia Lima;marcia@escola.com;;
professor;João Pedro;;joao.prof;
coordenador;Célia Reis;celia@escola.com;;
aluno;Ana Souza;;;5A
aluno;Bruno Melo;familia.melo@mail.com;;5A|5B
aluno;Carla Dias;;carla.d;5B
`

func parseInput(t *testing.T, classes, users string) backoffice.ImportInput {
	t.Helper()
	in := backoffice.ImportInput{SchoolID: "sch_a"}
	if classes != "" {
		rows, errs := backoffice.ParseClassesCSV(strings.NewReader(classes))
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		in.Classes = rows
	}
	if users != "" {
		rows, errs := backoffice.ParseUsersCSV(strings.NewReader(users))
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		in.Users = rows
	}
	return in
}

func (e env) mustImport(t *testing.T, in backoffice.ImportInput) *backoffice.ImportReport {
	t.Helper()
	rep, err := e.svc.Import(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if rep.HasErrors() {
		t.Fatalf("erros inesperados: %v", rep.Errors)
	}
	return rep
}

func (e env) user(t *testing.T, login string) *domainid.User {
	t.Helper()
	u, err := e.ids.FindByLogin(context.Background(), login)
	if err != nil {
		t.Fatalf("usuário %q: %v", login, err)
	}
	return u
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// IM-06, IM-09, IM-11, IM-12, US-05: importação completa de uma escola.
func TestImportCreatesSchoolDirectory(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	rep := e.mustImport(t, parseInput(t, classesCSV, usersCSV))

	if len(rep.Users) != 6 || len(rep.Classes) != 2 {
		t.Fatalf("relatório = %+v", rep)
	}
	for _, u := range rep.Users {
		if u.Outcome != backoffice.OutcomeCreated || u.InviteToken == "" {
			t.Errorf("linha %d: %+v", u.Line, u)
		}
		if !u.InviteExpiresAt.Equal(e.clock.Now().Add(domainid.InviteTTLDefault)) {
			t.Errorf("linha %d expira em %v", u.Line, u.InviteExpiresAt)
		}
	}
	if rep.Enrollments != 4 {
		t.Errorf("matrículas = %d, quer 4", rep.Enrollments)
	}

	ana := e.user(t, "ana.souza") // usuário gerado (IM-06)
	bruno := e.user(t, "familia.melo@mail.com")
	carla := e.user(t, "carla.d")
	marcia := e.user(t, "marcia@escola.com")
	joao := e.user(t, "joao.prof")
	celia := e.user(t, "celia@escola.com")
	for _, u := range []*domainid.User{ana, bruno, carla, marcia, joao, celia} {
		if u.Status != domainid.StatusPending || u.PasswordHash != "" || u.TenantID != "sch_a" {
			t.Errorf("%s = %+v", u.Name, u)
		}
	}
	if ana.Role != lessonplan.RoleStudent || celia.Role != lessonplan.RoleCoordinator || joao.Role != lessonplan.RoleProfessor {
		t.Error("papéis errados")
	}

	id5A, id5B := backoffice.ClassID("sch_a", "5A"), backoffice.ClassID("sch_a", "5B")
	c5A, err := e.repo.FindClassByID(ctx, "sch_a", id5A)
	if err != nil {
		t.Fatal(err)
	}
	c5B, _ := e.repo.FindClassByID(ctx, "sch_a", id5B)
	if !c5A.HasTeacher(marcia.ID) || !c5B.HasTeacher(joao.ID) || len(c5A.Teachers) != 1 || len(c5B.Teachers) != 1 {
		t.Errorf("professores: 5A=%+v 5B=%+v", c5A.Teachers, c5B.Teachers)
	}
	for _, c := range rep.Classes {
		if c.Outcome != backoffice.OutcomeClassNew {
			t.Errorf("turma %s: %s", c.Code, c.Outcome)
		}
	}
	if c5A.Name != "5º ano A" || c5A.Grade != "5º ano" || c5A.SubjectLabel() != "Português" {
		t.Errorf("5A = %+v", c5A)
	}

	// IM-11: matrícula nos dois lados, com o mesmo ID.
	if !c5A.HasStudent(ana.ID) || !c5A.HasStudent(bruno.ID) || c5A.HasStudent(carla.ID) {
		t.Errorf("alunos da 5A = %+v", c5A.Students)
	}
	if !c5B.HasStudent(bruno.ID) || !c5B.HasStudent(carla.ID) {
		t.Errorf("alunos da 5B = %+v", c5B.Students)
	}
	if !contains(ana.ClassIDs, id5A) || len(ana.ClassIDs) != 1 {
		t.Errorf("turmas da Ana = %v", ana.ClassIDs)
	}
	if !contains(bruno.ClassIDs, id5A) || !contains(bruno.ClassIDs, id5B) {
		t.Errorf("turmas do Bruno = %v", bruno.ClassIDs)
	}
	if !contains(marcia.ClassIDs, id5A) || !contains(joao.ClassIDs, id5B) {
		t.Errorf("turmas dos professores: márcia=%v joão=%v", marcia.ClassIDs, joao.ClassIDs)
	}

	// O aluno matriculado enxerga a turma pela regra existente de CanView.
	if !c5A.CanView(ana.Actor()) {
		t.Error("aluno importado deveria ver a própria turma")
	}

	// O link funciona: aceitar o convite e entrar com o usuário gerado.
	var anaToken string
	for _, u := range rep.Users {
		if u.Login == "ana.souza" {
			anaToken = u.InviteToken
		}
	}
	if err := e.ids.AcceptInvite(ctx, anaToken, "senha-da-ana"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ids.Login(ctx, appidentity.Credentials{Login: "ana.souza", Password: "senha-da-ana"}); err != nil {
		t.Fatalf("login do aluno importado: %v", err)
	}
}

// IM-05, IM-12: reimportar não duplica nada nem emite convite novo.
func TestImportIsIdempotent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	first := e.mustImport(t, parseInput(t, classesCSV, usersCSV))
	second := e.mustImport(t, parseInput(t, classesCSV, usersCSV))

	for _, u := range second.Users {
		if u.Outcome != backoffice.OutcomeExisting || u.InviteToken != "" {
			t.Errorf("segunda rodada, linha %d: %+v", u.Line, u)
		}
	}
	for _, c := range second.Classes {
		if c.Outcome != backoffice.OutcomeUpdated {
			t.Errorf("turma %s: %s", c.Code, c.Outcome)
		}
	}
	if second.Enrollments != 0 {
		t.Errorf("matrículas na segunda rodada = %d", second.Enrollments)
	}
	users, _ := e.repo.ListUsersByTenant(ctx, "sch_a")
	if len(users) != 6 {
		t.Errorf("usuários = %d, quer 6", len(users))
	}
	classes, _ := e.repo.ListClasses(ctx, "sch_a", "")
	if len(classes) != 2 {
		t.Errorf("turmas = %d", len(classes))
	}
	for _, c := range classes {
		seen := map[string]bool{}
		for _, s := range c.Students {
			if seen[s.ID] {
				t.Errorf("aluno duplicado na turma %s", c.Name)
			}
			seen[s.ID] = true
		}
	}
	bruno := e.user(t, "familia.melo@mail.com")
	if len(bruno.ClassIDs) != 2 {
		t.Errorf("ClassIDs duplicados: %v", bruno.ClassIDs)
	}
	// Os links da primeira rodada continuam válidos.
	if _, err := e.ids.InspectInvite(ctx, first.Users[0].InviteToken); err != nil {
		t.Errorf("convite da primeira rodada foi invalidado: %v", err)
	}
}

// IM-12: --reissue-pending emite convite só para quem continua pendente.
func TestImportReissuePending(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	first := e.mustImport(t, parseInput(t, classesCSV, usersCSV))
	// Márcia já ativou a conta.
	if err := e.ids.AcceptInvite(ctx, first.Users[0].InviteToken, "senha-marcia"); err != nil {
		t.Fatal(err)
	}
	in := parseInput(t, classesCSV, usersCSV)
	in.ReissuePending = true
	second := e.mustImport(t, in)

	for i, u := range second.Users {
		if u.Login == "marcia@escola.com" {
			if u.InviteToken != "" {
				t.Error("usuária ativa não deveria receber convite novo")
			}
			continue
		}
		if u.InviteToken == "" {
			t.Errorf("pendente %s sem convite novo", u.Login)
		}
		if _, err := e.ids.InspectInvite(ctx, first.Users[i].InviteToken); err == nil {
			t.Errorf("convite antigo de %s deveria ter sido revogado (IV-04)", u.Login)
		}
	}
}

// IM-04: dry-run não grava nada.
func TestImportDryRunWritesNothing(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	in := parseInput(t, classesCSV, usersCSV)
	in.DryRun = true
	rep := e.mustImport(t, in)
	if !rep.DryRun || len(rep.Users) != 6 || len(rep.Classes) != 2 {
		t.Fatalf("relatório = %+v", rep)
	}
	for _, u := range rep.Users {
		if u.Outcome != backoffice.OutcomeWouldAdd || u.InviteToken != "" {
			t.Errorf("%+v", u)
		}
	}
	if users, _ := e.repo.ListUsersByTenant(ctx, "sch_a"); len(users) != 0 {
		t.Fatalf("dry-run gravou %d usuários", len(users))
	}
	if classes, _ := e.repo.ListClasses(ctx, "sch_a", ""); len(classes) != 0 {
		t.Fatalf("dry-run gravou %d turmas", len(classes))
	}
}

// IM-03, IM-06..IM-10: cada erro de validação, e nada é gravado.
func TestImportValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		classes string
		users   string
		setup   func(t *testing.T, e env)
		want    string
	}{
		{name: "papel inválido", users: "papel,nome,email\nsecretario,X,x@x.com\n", want: "papel inválido"},
		{name: "nome vazio", users: "papel,nome,email\nprofessor,,x@x.com\n", want: "nome é obrigatório"},
		{name: "aluno sem turma", users: "papel,nome\naluno,Ana\n", want: "pelo menos uma turma"},
		{name: "professor sem login", users: "papel,nome\nprofessor,Márcia\n", want: "precisa de email ou usuario"},
		{name: "e-mail inválido", users: "papel,nome,email\nprofessor,M,marcia.x.com\n", want: "e-mail inválido"},
		{name: "usuário inválido", users: "papel,nome,usuario\nprofessor,M,ma\n", want: "usuario inválido"},
		{name: "login repetido", users: "papel,nome,email\nprofessor,A,a@x.com\ncoordenador,B,A@X.com\n", want: "repetido: já aparece na linha 2"},
		{name: "turma inexistente", users: "papel,nome,turmas\naluno,Ana,9Z\n", want: `turma "9Z" não está`},
		{name: "professor da turma inexistente", classes: "codigo,nome,professor\n5A,5A,ninguem@x.com\n", want: "não está em usuarios.csv nem cadastrado"},
		{
			name:    "dono da turma é aluno",
			classes: "codigo,nome,professor\n5A,5A,ana.aluna\n",
			users:   "papel,nome,usuario,turmas\naluno,Ana,ana.aluna,5A\n",
			want:    "não é professor",
		},
		{name: "código repetido", classes: "codigo,nome,professor\n5A,A,m@x.com\n5a,B,m@x.com\n", users: "papel,nome,email\nprofessor,M,m@x.com\n", want: "repete o da linha 2"},
		{name: "código com barra", classes: "codigo,nome,professor\n5A|B,A,m@x.com\n", users: "papel,nome,email\nprofessor,M,m@x.com\n", want: "codigo inválido"},
		{
			name:  "login de outra escola",
			users: "papel,nome,email\nprofessor,M,outra@x.com\n",
			setup: func(t *testing.T, e env) {
				if err := e.ids.CreateUser(context.Background(), domainid.User{ID: "usr_o", Email: "outra@x.com", Name: "O", Role: lessonplan.RoleProfessor, TenantID: "sch_b"}, "senha-123"); err != nil {
					t.Fatal(err)
				}
			},
			want: "outra escola",
		},
		{
			name:  "login com outro papel",
			users: "papel,nome,email\ncoordenador,M,prof@x.com\n",
			setup: func(t *testing.T, e env) {
				if err := e.ids.CreateUser(context.Background(), domainid.User{ID: "usr_p", Email: "prof@x.com", Name: "P", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}, "senha-123"); err != nil {
					t.Fatal(err)
				}
			},
			want: "papel professor",
		},
		{
			name:  "e-mail e usuário de pessoas diferentes",
			users: "papel,nome,email,usuario\nprofessor,M,a@x.com,b.user\n",
			setup: func(t *testing.T, e env) {
				ctx := context.Background()
				_, _ = e.ids.CreatePendingUser(ctx, domainid.User{Email: "a@x.com", Name: "A", Role: lessonplan.RoleProfessor, TenantID: "sch_a"})
				_, _ = e.ids.CreatePendingUser(ctx, domainid.User{Username: "b.user", Name: "B", Role: lessonplan.RoleProfessor, TenantID: "sch_a"})
			},
			want: "pessoas diferentes",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			ctx := context.Background()
			before, _ := e.repo.ListUsersByTenant(ctx, "sch_a")
			rep, err := e.svc.Import(ctx, parseInput(t, tc.classes, tc.users))
			if err != nil {
				t.Fatal(err)
			}
			if !rep.HasErrors() {
				t.Fatalf("esperava erro contendo %q", tc.want)
			}
			found := false
			for _, re := range rep.Errors {
				if strings.Contains(re.Message, tc.want) {
					found = true
				}
				if re.Line == 0 {
					t.Errorf("erro sem número de linha: %v", re)
				}
			}
			if !found {
				t.Fatalf("erros = %v, quer %q", rep.Errors, tc.want)
			}
			after, _ := e.repo.ListUsersByTenant(ctx, "sch_a")
			if len(after) != len(before) {
				t.Fatalf("validação com erro gravou usuários: %d → %d", len(before), len(after))
			}
			if classes, _ := e.repo.ListClasses(ctx, "sch_a", ""); len(classes) != 0 {
				t.Fatalf("validação com erro gravou %d turmas", len(classes))
			}
		})
	}
}

// IM-03: uma linha ruim entre várias boas impede tudo.
func TestImportOneBadRowBlocksAll(t *testing.T) {
	e := newEnv(t)
	bad := usersCSV + "aluno;Zé;;;9Z\n"
	rep, err := e.svc.Import(context.Background(), parseInput(t, classesCSV, bad))
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Errors) != 1 || rep.Errors[0].Line != 8 || rep.Errors[0].File != backoffice.FileUsers {
		t.Fatalf("erros = %v", rep.Errors)
	}
	if users, _ := e.repo.ListUsersByTenant(context.Background(), "sch_a"); len(users) != 0 {
		t.Fatalf("gravou %d usuários", len(users))
	}
}

// IM-14.
func TestImportRequiresSchool(t *testing.T) {
	e := newEnv(t)
	in := parseInput(t, "", "papel,nome,email\nprofessor,M,m@x.com\n")
	in.SchoolID = "sch_nao_existe"
	if _, err := e.svc.Import(context.Background(), in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("escola inexistente = %v", err)
	}
}

// IM-09, IM-10: importações em etapas usam professor e turma já cadastrados.
func TestImportInStagesUsesExistingRecords(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.mustImport(t, parseInput(t, "", "papel,nome,email\nprofessor,Márcia,marcia@escola.com\n"))
	e.mustImport(t, parseInput(t, "codigo,nome,professor\n5A,5º ano A,marcia@escola.com\n", ""))
	rep := e.mustImport(t, parseInput(t, "", "papel,nome,turmas\naluno,Ana Souza,5a\n"))
	if rep.Enrollments != 1 {
		t.Fatalf("matrículas = %d", rep.Enrollments)
	}
	c, _ := e.repo.FindClassByID(ctx, "sch_a", backoffice.ClassID("sch_a", "5A"))
	ana := e.user(t, "ana.souza")
	if !c.HasStudent(ana.ID) || !contains(ana.ClassIDs, c.ID) {
		t.Fatalf("matrícula em turma existente falhou: %+v / %v", c.Students, ana.ClassIDs)
	}
	marcia := e.user(t, "marcia@escola.com")
	if !contains(marcia.ClassIDs, c.ID) {
		t.Fatalf("professor existente não recebeu a turma: %v", marcia.ClassIDs)
	}
}

// IM-05: reimportar atualiza nome e dono da turma, sem perder alunos.
func TestImportUpdatesExistingClass(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.mustImport(t, parseInput(t, classesCSV, usersCSV))
	changed := strings.Replace(classesCSV, "5A;5º ano A;5º ano;Português;marcia@escola.com", "5A;5º ano A (manhã);5º ano;Português;joao.prof", 1)
	e.mustImport(t, parseInput(t, changed, ""))
	c, _ := e.repo.FindClassByID(ctx, "sch_a", backoffice.ClassID("sch_a", "5A"))
	joao := e.user(t, "joao.prof")
	// A linha troca o professor de Português, sem criar um segundo vínculo (F1-02).
	if c.Name != "5º ano A (manhã)" || c.TeacherOf("Português") != joao.ID || len(c.Teachers) != 1 {
		t.Fatalf("turma = %+v", c)
	}
	if len(c.Students) != 2 {
		t.Fatalf("alunos perdidos: %+v", c.Students)
	}
}

// SC-02, CL-04, US-06: operações do operador pelo serviço.
func TestOperatorOperations(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.svc.CreateSchool(ctx, "sch_a", testProfile("Duplicada", 6)); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("escola duplicada = %v", err)
	}
	if _, err := e.svc.CreateSchool(ctx, "colegio", testProfile("Sem prefixo", 7)); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("ID inválido = %v", err)
	}
	if _, err := e.svc.CreateSchool(ctx, "sch_b", testProfile("Escola B", 8)); err != nil {
		t.Fatal(err)
	}
	list, _ := e.svc.ListSchools(ctx)
	if len(list) != 2 || list[0].ID != "sch_a" || list[1].ID != "sch_b" {
		t.Fatalf("escolas = %+v", list)
	}
	sc, err := e.svc.SetSchoolStatus(ctx, "sch_b", school.StatusSuspended)
	if err != nil || sc.Active() {
		t.Fatalf("suspender = %+v %v", sc, err)
	}
	if _, err := e.svc.SetSchoolStatus(ctx, "sch_x", school.StatusSuspended); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente = %v", err)
	}

	e.mustImport(t, parseInput(t, "", "papel,nome,email\nprofessor,Márcia,marcia@escola.com\n"))
	inv, err := e.svc.IssueInvite(ctx, "MARCIA@escola.com", 2*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !inv.ExpiresAt.Equal(e.clock.Now().Add(2*time.Hour)) || inv.User.Login() != "marcia@escola.com" {
		t.Fatalf("convite = %+v", inv)
	}
	if _, err := e.svc.IssueInvite(ctx, "ninguem@x.com", 0); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("login inexistente = %v", err)
	}
	u, err := e.svc.SetUserStatus(ctx, "marcia@escola.com", domainid.StatusDisabled)
	if err != nil || u.Status != domainid.StatusDisabled {
		t.Fatalf("desativar = %+v %v", u, err)
	}
	if _, err := e.ids.InspectInvite(ctx, inv.Token); err == nil {
		t.Fatal("desativar deveria revogar o convite")
	}
}

// Usuário obrigatório: sem a coluna usuario, todo mundo ganha "nome.sobrenome";
// homônimos (no arquivo ou no sistema) ganham sufixo e reimportar não duplica.
func TestImportGeneratesNameSurnameUsername(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// Homônima em outra escola já ocupa "ana.souza": o usuário é global.
	if _, err := e.ids.CreatePendingUser(ctx, domainid.User{Name: "Ana Souza", Role: lessonplan.RoleStudent, TenantID: "sch_b"}); err != nil {
		t.Fatal(err)
	}
	const classes = "codigo,nome,professor\n5A,5A,marcia@escola.com\n"
	const users = "papel,nome,email,turmas\nprofessor,Márcia da Silva Lima,marcia@escola.com,\ncoordenador,Prof. Célia,celia@escola.com,\naluno,Ana Beatriz Souza,,5A\naluno,Ana Souza,,5A\n"
	rep := e.mustImport(t, parseInput(t, classes, users))
	if len(rep.Users) != 4 {
		t.Fatalf("usuários = %+v", rep.Users)
	}
	marcia := e.user(t, "marcia@escola.com")
	if marcia.Username != "marcia.lima" {
		t.Fatalf("professora com e-mail = %q, quer marcia.lima", marcia.Username)
	}
	if e.user(t, "marcia.lima").ID != marcia.ID {
		t.Fatal("login pelo usuário não acha a professora")
	}
	if got := e.user(t, "celia@escola.com").Username; got != "celia" {
		t.Fatalf("título abreviado = %q, quer celia", got)
	}
	// As duas alunas sem e-mail viram ana.souza2 e ana.souza3 (ana.souza é da outra escola).
	first, second := e.user(t, "ana.souza2"), e.user(t, "ana.souza3")
	if first.Name != "Ana Beatriz Souza" || second.Name != "Ana Souza" || first.TenantID != "sch_a" {
		t.Fatalf("homônimas: %+v / %+v", first, second)
	}

	// Reimportar o mesmo arquivo reconhece todo mundo: nada novo.
	again := e.mustImport(t, parseInput(t, classes, users))
	for _, u := range again.Users {
		if u.Outcome == backoffice.OutcomeCreated {
			t.Fatalf("reimportar criou de novo: %+v", u)
		}
	}
	all, _ := e.repo.ListUsersByTenant(ctx, "sch_a")
	if len(all) != 4 {
		t.Fatalf("escola tem %d usuários, quer 4", len(all))
	}
}
