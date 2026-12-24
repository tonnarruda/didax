package classroom

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// O papel visto pela equipe Didax vale por todos os professores (ou turmas)
// da escola, sem ganhar poder de gestão nem sair do tenant.
func TestRoleViewReach(t *testing.T) {
	c, err := New("c1", "sch_a", "usr_ana", "8º A", "8º ano", "História", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	as := func(role lessonplan.Role, tenant string) lessonplan.Actor {
		return lessonplan.Actor{UserID: lessonplan.RoleViewID(role, tenant), Role: role, TenantID: tenant}
	}
	prof, outra, aluno := as(lessonplan.RoleProfessor, "sch_a"), as(lessonplan.RoleProfessor, "sch_b"), as(lessonplan.RoleStudent, "sch_a")
	beto := lessonplan.Actor{UserID: "usr_beto", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	if !c.CanView(prof) || !c.CanManage(prof) || !c.SubjectTaughtBy(prof, "História") || len(c.SubjectsTaughtBy(prof)) != 1 {
		t.Error("o papel de professor opera qualquer turma da escola")
	}
	if c.CanEdit(prof) || c.CanArchive(prof) || c.CanEnroll(prof) {
		t.Error("o papel de professor não monta turma, como nenhum professor")
	}
	if c.CanView(outra) || c.CanManage(outra) || c.CanView(beto) {
		t.Error("outra escola e professor de fora da turma não veem")
	}
	if !c.CanView(aluno) || c.CanManage(aluno) || c.HasStudent(aluno.UserID) {
		t.Error("o papel de aluno vê a turma, mas não entra na lista dela")
	}

	if !access.AllowsOn(prof, access.Assessment, access.Manage, "usr_ana") || access.ListOwner(prof, access.Assessment) != "" {
		t.Error("o papel de professor alcança o conteúdo de todos")
	}
	if access.AllowsOn(prof, access.Calendar, access.View, "usr_ana") || access.AllowsOn(beto, access.Assessment, access.View, "usr_ana") {
		t.Error("agenda é pessoal, e o professor comum só alcança o dele")
	}
	p := &lessonplan.Plan{TenantID: "sch_a", OwnerID: "usr_ana", Status: lessonplan.StatusDraft}
	if !p.Can(prof, lessonplan.CapEdit) || p.Can(prof, lessonplan.CapApprove) || p.Can(outra, lessonplan.CapView) || p.Can(beto, lessonplan.CapView) {
		t.Error("plano: edita o de todos, não aprova, não sai da escola")
	}
}
