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
	{lessonplan.RoleDirector, View, Tenant}, // F1-01: lê a escola, não escreve
	{lessonplan.RoleDirector, Manage, None},
	{lessonplan.RoleStudent, View, None}, // o aluno tem caminho próprio em cada serviço
	{lessonplan.RoleStudent, Manage, None},
}

func TestMatrix(t *testing.T) {
	for _, res := range []Resource{Assessment, Material, Question, Correction, Literacy, Plan} {
		for _, r := range contentTable {
			if got := ScopeOf(r.role, res, r.act); got != r.want {
				t.Errorf("%s × %s × %s = %d, quer %d", r.role, res, r.act, got, r.want)
			}
		}
	}
	if ScopeOf("secretario", Assessment, View) != None || ScopeOf(lessonplan.RoleProfessor, "recurso-novo", View) != None {
		t.Error("combinação fora da matriz tem que ser None (fail-closed)")
	}
}

// As regras que não são a de conteúdo, uma por linha.
func TestMatrixOtherResources(t *testing.T) {
	P, C, A, S, D := lessonplan.RoleProfessor, lessonplan.RoleCoordinator, lessonplan.RoleAdmin, lessonplan.RoleStudent, lessonplan.RoleDirector
	cases := []struct {
		res  Resource
		role lessonplan.Role
		act  Action
		want Scope
	}{
		{Class, P, View, Own}, {Class, P, Manage, Own}, {Class, P, Enroll, None}, {Class, P, Organize, None}, {Class, P, Archive, None},
		{Class, C, View, Tenant}, {Class, C, Manage, None}, {Class, C, Enroll, Tenant}, {Class, C, Organize, Tenant}, {Class, C, Archive, None},
		{Class, A, View, Tenant}, {Class, A, Manage, Tenant}, {Class, A, Enroll, Tenant}, {Class, A, Organize, Tenant}, {Class, A, Archive, Tenant},
		{Student, P, Manage, None}, {Student, C, Manage, Tenant}, {Student, A, Manage, Tenant}, {Student, D, Manage, Tenant}, {Student, S, View, None},
		{Class, S, View, None},
		{Calendar, P, View, Own}, {Calendar, P, Manage, Own},
		{Calendar, C, View, Own}, {Calendar, C, Manage, None},
		{Calendar, A, View, Own}, {Calendar, A, Manage, Own},
		{Gradebook, P, Close, Own}, {Gradebook, P, Reopen, None},
		{Gradebook, C, Close, None}, {Gradebook, C, Reopen, Tenant},
		{Gradebook, A, Close, Tenant}, {Gradebook, A, Reopen, Tenant},
		{Term, P, Manage, None}, {Term, C, Manage, Tenant}, {Term, A, Manage, Tenant},
		{SchoolOverview, P, View, None}, {SchoolOverview, C, View, Tenant}, {SchoolOverview, A, View, Tenant},
		{LiteracyPacks, P, View, None}, {LiteracyPacks, C, View, Tenant}, {LiteracyPacks, A, View, Tenant},
		{AIGeneration, P, Manage, Own}, {AIGeneration, C, Manage, None}, {AIGeneration, A, Manage, Tenant},
		{AIGeneration, S, Manage, None},
		// Direção (F1-01): lê tudo da escola, não muda nada da escola.
		{Class, D, View, Tenant}, {Class, D, Manage, None}, {Class, D, Enroll, Tenant}, {Class, D, Organize, None},
		{Gradebook, D, Close, None}, {Gradebook, D, Reopen, None},
		{Term, D, Manage, None}, {SchoolOverview, D, View, Tenant},
		{LiteracyPacks, D, View, Tenant}, {AIGeneration, D, Manage, None},
		// Aviso de mensalidade em atraso (SPEC-026 AV-02): só direção e administração.
		{SchoolBilling, D, View, Tenant}, {SchoolBilling, A, View, Tenant},
		{SchoolBilling, C, View, None}, {SchoolBilling, P, View, None}, {SchoolBilling, S, View, None},
		{SchoolHistory, D, View, Tenant},
		// Intervenção (F2-08): a coordenação acompanha e conduz; a direção acompanha.
		{Intervention, P, View, Own}, {Intervention, P, Manage, Own},
		{Intervention, C, View, Tenant}, {Intervention, C, Manage, Tenant},
		{Intervention, D, View, Tenant}, {Intervention, D, Manage, None},
		{Intervention, A, View, None}, {Intervention, S, View, None},
	}
	for _, c := range cases {
		if got := ScopeOf(c.role, c.res, c.act); got != c.want {
			t.Errorf("%s × %s × %s = %d, quer %d", c.role, c.res, c.act, got, c.want)
		}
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
