package backoffice_test

import (
	"context"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// BO-16: cadastrar a diretora (coordenadora) sem CSV, com convite na hora.
func TestAddUserCoordinator(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "coordenador", Name: "Ana Diretora", Email: "Ana.Diretora@Escola.com.br"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Login != "ana.diretora@escola.com.br" || u.InviteToken == "" || u.Role != lessonplan.RoleCoordinator {
		t.Fatalf("resultado = %+v", u)
	}
	stored := e.user(t, "ana.diretora@escola.com.br")
	if stored.Status != domainid.StatusPending || stored.TenantID != "sch_a" {
		t.Fatalf("gravado = %+v", stored)
	}
	if err := e.ids.AcceptInvite(ctx, u.InviteToken, "senha-diretora"); err != nil {
		t.Fatalf("convite da diretora: %v", err)
	}
	// Repetir é conflito com orientação, não duplicata.
	_, err = e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "coordenador", Name: "Ana Diretora", Email: "ana.diretora@escola.com.br"})
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("repetido = %v", err)
	}
}

// BO-16: aluno em turma criada pelo professor (sem código) com usuário gerado.
func TestAddUserStudentIntoTeacherClass(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c, _ := classroom.New("cls_manual", "sch_a", "usr_prof", "6º ano B", "6º ano", "", e.clock.Now())
	if err := e.repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	u, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "aluno", Name: "João Pedro", Classes: []string{"cls_manual"}})
	if err != nil {
		t.Fatal(err)
	}
	if u.Login != "joao.pedro" {
		t.Fatalf("usuário gerado = %q", u.Login)
	}
	got, _ := e.repo.FindClassByID(ctx, "sch_a", "cls_manual")
	stu := e.user(t, "joao.pedro")
	if !got.HasStudent(stu.ID) || !contains(stu.ClassIDs, "cls_manual") {
		t.Fatalf("matrícula: turma=%+v aluno=%v", got.Students, stu.ClassIDs)
	}
}

// BO-16: mesmas regras da importação; nada gravado em erro.
func TestAddUserValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	cases := []struct {
		in   backoffice.AddUserInput
		want string
	}{
		{backoffice.AddUserInput{Role: "secretario", Name: "X", Email: "x@x.com"}, "papel inválido"},
		{backoffice.AddUserInput{Role: "coordenador", Name: "", Email: "x@x.com"}, "nome é obrigatório"},
		{backoffice.AddUserInput{Role: "coordenador", Name: "X"}, "precisa de email ou usuario"},
		{backoffice.AddUserInput{Role: "aluno", Name: "X"}, "pelo menos uma turma"},
		{backoffice.AddUserInput{Role: "aluno", Name: "X", Classes: []string{"cls_nao"}}, "turma não encontrada"},
	}
	for _, tc := range cases {
		_, err := e.svc.AddUser(ctx, "sch_a", tc.in)
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%+v: %v (quer %q)", tc.in, err, tc.want)
		}
	}
	if users, _ := e.repo.ListUsersByTenant(ctx, "sch_a"); len(users) != 0 {
		t.Fatalf("gravou %d usuários", len(users))
	}
}

// Usuário obrigatório: pela tela, um aluno homônimo sem e-mail é pessoa nova
// ("nome.sobrenome2"), não "já cadastrado".
func TestAddUserHomonymStudentGetsSuffix(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	c, _ := classroom.New("cls_manual", "sch_a", "usr_prof", "6º ano B", "6º ano", "", e.clock.Now())
	if err := e.repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	in := backoffice.AddUserInput{Role: "aluno", Name: "João Pedro", Classes: []string{"cls_manual"}}
	a, err := e.svc.AddUser(ctx, "sch_a", in)
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.svc.AddUser(ctx, "sch_a", in)
	if err != nil {
		t.Fatal(err)
	}
	if a.Login != "joao.pedro" || b.Login != "joao.pedro2" {
		t.Fatalf("logins = %q, %q", a.Login, b.Login)
	}
	// Coordenadora com e-mail também ganha usuário e entra pelos dois.
	d, err := e.svc.AddUser(ctx, "sch_a", backoffice.AddUserInput{Role: "coordenador", Name: "Ana Diretora", Email: "ana@escola.com.br"})
	if err != nil {
		t.Fatal(err)
	}
	if u := e.user(t, "ana.diretora"); d.Username != "ana.diretora" || u.Email != "ana@escola.com.br" {
		t.Fatalf("usuário da coordenadora: %+v", u)
	}
}
