package backoffice_test

import (
	"context"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Regressão (auditoria #1, IM-03/IM-04): regras de domínio de turma e
// matrícula precisam falhar na validação, sem gravar nada, inclusive no dry-run.
func TestImportDomainRulesFailBeforeWriting(t *testing.T) {
	cases := []struct {
		name    string
		classes string
		users   string
		setup   func(t *testing.T, e env)
		want    string
	}{
		{
			name:    "nome de turma longo",
			classes: "codigo;nome;professor\n5A;" + strings.Repeat("x", 130) + ";marcia@escola.com\n",
			users:   "papel;nome;email\nprofessor;Márcia;marcia@escola.com\n",
			want:    "nome da turma muito longo",
		},
		{
			name:    "e-mail de aluno longo",
			classes: "codigo;nome;professor\n5A;5A;marcia@escola.com\n",
			users:   "papel;nome;email;turmas\nprofessor;Márcia;marcia@escola.com;\naluno;Ana;" + strings.Repeat("a", 260) + "@x.com;5A\n",
			want:    "e-mail muito longo",
		},
		{
			name:  "e-mail igual ao de aluno cadastrado manualmente na turma",
			users: "papel;nome;email;turmas\naluno;Ana;ana@familia.com;5A\n",
			setup: func(t *testing.T, e env) {
				ctx := context.Background()
				e.mustImport(t, parseInput(t, "codigo;nome;professor\n5A;5A;marcia@escola.com\n", "papel;nome;email\nprofessor;Márcia;marcia@escola.com\n"))
				c, _ := e.repo.FindClassByID(ctx, "sch_a", backoffice.ClassID("sch_a", "5A"))
				if _, err := c.AddStudent("stu_manual", "Ana Manual", "ana@familia.com", e.clock.Now()); err != nil {
					t.Fatal(err)
				}
				if err := e.repo.UpdateClass(ctx, c); err != nil {
					t.Fatal(err)
				}
			},
			want: "já existe um aluno com este e-mail",
		},
	}
	for _, tc := range cases {
		for _, dry := range []bool{true, false} {
			t.Run(tc.name+map[bool]string{true: "/dry-run", false: "/real"}[dry], func(t *testing.T) {
				e := newEnv(t)
				if tc.setup != nil {
					tc.setup(t, e)
				}
				ctx := context.Background()
				before, _ := e.repo.ListUsersByTenant(ctx, "sch_a")
				classesBefore := snapshotClasses(t, e)
				in := parseInput(t, tc.classes, tc.users)
				in.DryRun = dry
				rep, err := e.svc.Import(ctx, in)
				if err != nil {
					t.Fatalf("erro de domínio virou erro de gravação: %v", err)
				}
				if !rep.HasErrors() || !strings.Contains(rep.Errors[0].Message, tc.want) || rep.Errors[0].Line == 0 {
					t.Fatalf("erros = %v, quer %q com linha", rep.Errors, tc.want)
				}
				after, _ := e.repo.ListUsersByTenant(ctx, "sch_a")
				if len(after) != len(before) {
					t.Fatalf("gravou usuários: %d → %d", len(before), len(after))
				}
				if got := snapshotClasses(t, e); got != classesBefore {
					t.Fatalf("turmas mudaram: %s → %s", classesBefore, got)
				}
			})
		}
	}
}

func snapshotClasses(t *testing.T, e env) string {
	t.Helper()
	list, _ := e.repo.ListClasses(context.Background(), "sch_a", "")
	var b strings.Builder
	for _, c := range list {
		b.WriteString(c.ID + ":" + c.Name + ":" + strings.Join(c.TeacherIDs(), "+"))
		for _, s := range c.Students {
			b.WriteString("," + s.ID)
		}
		b.WriteString(";")
	}
	return b.String()
}

// Regressão (auditoria #3, IM-12): reimportar depois de falha emite o convite
// de quem ficou pendente sem link, sem precisar de --reissue-pending.
func TestImportRerunIssuesMissingInvites(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// Simula a falha: usuário criado pendente, sem convite emitido.
	if _, err := e.ids.CreatePendingUser(ctx, domainid.User{Email: "marcia@escola.com", Name: "Márcia", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}); err != nil {
		t.Fatal(err)
	}
	rep := e.mustImport(t, parseInput(t, "", "papel;nome;email\nprofessor;Márcia;marcia@escola.com\n"))
	if rep.Users[0].Outcome != backoffice.OutcomeExisting || rep.Users[0].InviteToken == "" {
		t.Fatalf("pendente sem convite não recebeu link: %+v", rep.Users[0])
	}
	// Agora já tem convite válido: a próxima rodada não troca o link.
	again := e.mustImport(t, parseInput(t, "", "papel;nome;email\nprofessor;Márcia;marcia@escola.com\n"))
	if again.Users[0].InviteToken != "" {
		t.Fatal("convite válido não deveria ser trocado sem --reissue-pending")
	}
	if _, err := e.ids.InspectInvite(ctx, rep.Users[0].InviteToken); err != nil {
		t.Fatalf("link da rodada anterior foi invalidado: %v", err)
	}
	// Convite expirado conta como ausente.
	e.clock.T = e.clock.T.Add(domainid.InviteTTLDefault)
	third := e.mustImport(t, parseInput(t, "", "papel;nome;email\nprofessor;Márcia;marcia@escola.com\n"))
	if third.Users[0].InviteToken == "" {
		t.Fatal("convite expirado deveria ser reemitido")
	}
}

// Regressão (auditoria #8): coluna usuario nova para cadastro existente é
// gravada; usuario diferente do cadastrado é erro.
func TestImportFillsMissingLoginOnExistingUser(t *testing.T) {
	e := newEnv(t)
	// Cadastro legado, anterior ao usuário obrigatório: só e-mail.
	if err := e.repo.InsertUser(context.Background(), &domainid.User{ID: "usr_m", Email: "marcia@escola.com", Name: "Márcia", Role: lessonplan.RoleProfessor, TenantID: "sch_a", Status: domainid.StatusPending}); err != nil {
		t.Fatal(err)
	}
	e.mustImport(t, parseInput(t, "", "papel;nome;email;usuario\nprofessor;Márcia;marcia@escola.com;marcia.prof\n"))
	u := e.user(t, "marcia.prof")
	if u.Email != "marcia@escola.com" {
		t.Fatalf("usuario não foi gravado no cadastro existente: %+v", u)
	}
	rep, err := e.svc.Import(context.Background(), parseInput(t, "", "papel;nome;email;usuario\nprofessor;Márcia;marcia@escola.com;outro.user\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !rep.HasErrors() || !strings.Contains(rep.Errors[0].Message, `usuario "marcia.prof"`) {
		t.Fatalf("usuario divergente = %v", rep.Errors)
	}
}

// IM-04: dry-run informa as matrículas que faria.
func TestImportDryRunCountsEnrollments(t *testing.T) {
	e := newEnv(t)
	in := parseInput(t, classesCSV, usersCSV)
	in.DryRun = true
	rep := e.mustImport(t, in)
	if rep.Enrollments != 4 {
		t.Fatalf("matrículas previstas = %d", rep.Enrollments)
	}
}
