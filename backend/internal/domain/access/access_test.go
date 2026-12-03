package access

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// A tabela inteira, papel por papel: quem muda uma regra muda esta tabela e
// vê a diferença no review.
type rule struct {
	role lessonplan.Role
	act  Action
	want Scope
}

// A regra inteira, papel por papel: quem muda uma permissão muda esta tabela
// e a diferença aparece no review.
var contentTable = []rule{
	{lessonplan.RoleProfessor, View, Own},
	{lessonplan.RoleProfessor, Manage, Own},
	{lessonplan.RoleCoordinator, View, Tenant},
	{lessonplan.RoleCoordinator, Manage, None},
	{lessonplan.RoleAdmin, View, Tenant},
	{lessonplan.RoleAdmin, Manage, Tenant},
	{lessonplan.RoleStudent, View, None}, // o aluno tem caminho próprio em cada serviço
	{lessonplan.RoleStudent, Manage, None},
}

func TestMatrix(t *testing.T) {
	for _, res := range []Resource{Assessment, Material, Question, Correction} {
		for _, r := range contentTable {
			if got := ScopeOf(r.role, res, r.act); got != r.want {
				t.Errorf("%s × %s × %s = %d, quer %d", r.role, res, r.act, got, r.want)
			}
		}
	}
	if ScopeOf("diretor", Assessment, View) != None || ScopeOf(lessonplan.RoleProfessor, "recurso-novo", View) != None {
		t.Error("combinação fora da matriz tem que ser None (fail-closed)")
	}
}

func TestAllowsOnAndListOwner(t *testing.T) {
	ana := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord := lessonplan.Actor{UserID: "usr_c", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	admin := lessonplan.Actor{UserID: "usr_adm", Role: lessonplan.RoleAdmin, TenantID: "sch_a"}
	if !AllowsOn(ana, Assessment, Manage, "usr_ana") || AllowsOn(ana, Assessment, Manage, "usr_bia") || AllowsOn(ana, Assessment, Manage, "") {
		t.Error("professor gerencia só o que é dele (e dono vazio nunca casa)")
	}
	if !AllowsOn(coord, Assessment, View, "usr_bia") || AllowsOn(coord, Assessment, Manage, "usr_c") {
		t.Error("coordenação vê tudo e não gerencia nada")
	}
	if !AllowsOn(admin, Question, Manage, "usr_bia") {
		t.Error("administração gerencia qualquer questão da escola")
	}
	if ListOwner(ana, Question) != "usr_ana" || ListOwner(coord, Question) != "" || ListOwner(admin, Correction) != "" {
		t.Error("filtro de dono da listagem")
	}
	stu := lessonplan.Actor{UserID: "stu_1", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	if ListOwner(stu, Assessment) != "stu_1" {
		t.Error("sem permissão de ver, lista nunca é a escola toda")
	}
}
