package lessonplan

import (
	"errors"
	"strings"
	"testing"
)

// Cobre a matriz de permissões de spec.md §5 — PM-01 a PM-06.

const (
	tenantA = "sch_a"
	tenantB = "sch_b"
)

func professor(id string, classes ...string) Actor {
	return Actor{UserID: id, Name: id, Role: RoleProfessor, TenantID: tenantA, ClassIDs: classes}
}

func coordinator(id string) Actor {
	return Actor{UserID: id, Name: id, Role: RoleCoordinator, TenantID: tenantA}
}

func admin(id string) Actor {
	return Actor{UserID: id, Name: id, Role: RoleAdmin, TenantID: tenantA}
}

func student(id string, classes ...string) Actor {
	return Actor{UserID: id, Name: id, Role: RoleStudent, TenantID: tenantA, ClassIDs: classes}
}

func planOwnedBy(owner string) *Plan {
	return &Plan{ID: "lp_1", TenantID: tenantA, OwnerID: owner, Status: StatusDraft}
}

func TestIsStudent(t *testing.T) {
	if !IsStudent(student("stu_1")) {
		t.Error("aluno deveria ser IsStudent")
	}
	for _, a := range []Actor{professor("usr_ana"), coordinator("usr_coord"), admin("usr_root")} {
		if IsStudent(a) {
			t.Errorf("%s não deveria ser IsStudent", a.Role)
		}
	}
}

func TestStudentViewsPublishedPlanOfClass(t *testing.T) {
	p := planOwnedBy("usr_ana")
	p.Status = StatusPublished
	p.Info.ClassIDs = []string{"cls_9a"}
	if !p.Can(student("stu_1", "cls_9a"), CapView) {
		t.Fatal("aluno da turma deveria ver plano publicado")
	}
	if p.Can(student("stu_2", "cls_8b"), CapView) {
		t.Fatal("aluno de outra turma não deveria ver o plano")
	}
	if p.Can(student("stu_1", "cls_9a"), CapEdit) {
		t.Fatal("aluno não deveria editar plano")
	}
	p.Status = StatusDraft
	if p.Can(student("stu_1", "cls_9a"), CapView) {
		t.Fatal("aluno não deveria ver rascunho")
	}
}

func TestCanCreate(t *testing.T) {
	// PM-01 — criar exige professor ou administrador.
	cases := []struct {
		actor Actor
		want  bool
	}{
		{professor("usr_ana"), true},
		{admin("usr_root"), true},
		{coordinator("usr_coord"), false},
		{student("stu_1"), false},
	}
	for _, c := range cases {
		if got := CanCreate(c.actor); got != c.want {
			t.Errorf("CanCreate(%s) = %v, quer %v", c.actor.Role, got, c.want)
		}
	}
}

func TestOwnerHasEveryCapability(t *testing.T) {
	p := planOwnedBy("usr_ana")
	ana := professor("usr_ana")
	all := []Capability{
		CapView, CapEdit, CapArchive,
		CapDelete, CapDuplicate, CapShare, CapExport,
	}
	for _, c := range all {
		if !p.Can(ana, c) {
			t.Errorf("dono deveria poder %s", c)
		}
	}
	if p.Can(ana, CapPublish) || p.Can(ana, CapApprove) {
		t.Fatal("dono professor não publica; coordenador aprova")
	}
}

func TestProfessorWithoutShareSeesNothing(t *testing.T) {
	// PM-02 — professor não-dono e sem compartilhamento não enxerga o plano.
	p := planOwnedBy("usr_ana")
	bruno := professor("usr_bruno")
	if p.Can(bruno, CapView) {
		t.Fatal("professor sem compartilhamento não deveria visualizar")
	}
	if err := p.Authorize(bruno, CapView); CodeOf(err) != CodeNotFound {
		t.Errorf("Authorize devolveu %v, quer not_found (PM-06)", CodeOf(err))
	}
}

func TestShareEditGrantsEditButNotDeleteOrShare(t *testing.T) {
	// FR-29 + PM-05 — compartilhamento em edit permite editar, mas excluir e
	// compartilhar continuam com o dono.
	p := planOwnedBy("usr_ana")
	p.Shares = []Share{{ID: "shr_1", Target: ShareTargetUser, TargetID: "usr_bruno", Access: ShareAccessEdit}}
	bruno := professor("usr_bruno")

	for _, c := range []Capability{CapView, CapEdit, CapArchive, CapDuplicate, CapExport} {
		if !p.Can(bruno, c) {
			t.Errorf("compartilhamento edit deveria permitir %s", c)
		}
	}
	for _, c := range []Capability{CapDelete, CapShare, CapPublish, CapApprove} {
		if p.Can(bruno, c) {
			t.Errorf("compartilhamento edit não deveria permitir %s", c)
		}
	}
	if err := p.Authorize(bruno, CapDelete); CodeOf(err) != CodeForbidden {
		t.Errorf("Authorize(delete) devolveu %v, quer forbidden", CodeOf(err))
	}
}

func TestShareViewIsReadOnly(t *testing.T) {
	// FR-29 — compartilhamento em view não permite editar.
	p := planOwnedBy("usr_ana")
	p.Shares = []Share{{ID: "shr_1", Target: ShareTargetUser, TargetID: "usr_bruno", Access: ShareAccessView}}
	bruno := professor("usr_bruno")

	for _, c := range []Capability{CapView, CapDuplicate, CapExport} {
		if !p.Can(bruno, c) {
			t.Errorf("compartilhamento view deveria permitir %s", c)
		}
	}
	for _, c := range []Capability{CapEdit, CapPublish, CapApprove, CapArchive, CapDelete, CapShare} {
		if p.Can(bruno, c) {
			t.Errorf("compartilhamento view não deveria permitir %s", c)
		}
	}
}

func TestShareByClass(t *testing.T) {
	// PM-02 — compartilhamento por turma alcança quem está na turma.
	p := planOwnedBy("usr_ana")
	p.Shares = []Share{{ID: "shr_1", Target: ShareTargetClass, TargetID: "cls_9a", Access: ShareAccessView}}

	if !p.Can(professor("usr_bruno", "cls_9a"), CapView) {
		t.Error("professor da turma compartilhada deveria visualizar")
	}
	if p.Can(professor("usr_carla", "cls_8b"), CapView) {
		t.Error("professor de outra turma não deveria visualizar")
	}
}

func TestShareBySchool(t *testing.T) {
	// PM-02 — compartilhamento com a escola alcança todo ator do tenant.
	p := planOwnedBy("usr_ana")
	p.Shares = []Share{{Target: ShareTargetSchool, TargetID: tenantA, Access: ShareAccessView}}

	if !p.Can(professor("usr_qualquer"), CapView) {
		t.Error("compartilhamento com a escola deveria alcançar o tenant")
	}
}

func TestShareAccessForPrefersEdit(t *testing.T) {
	// Dois compartilhamentos alcançando o mesmo ator: vale o maior nível.
	p := planOwnedBy("usr_ana")
	p.Shares = []Share{
		{Target: ShareTargetSchool, TargetID: tenantA, Access: ShareAccessView},
		{Target: ShareTargetUser, TargetID: "usr_bruno", Access: ShareAccessEdit},
	}
	if got := p.ShareAccessFor(professor("usr_bruno")); got != ShareAccessEdit {
		t.Errorf("ShareAccessFor = %q, quer edit", got)
	}
}

func TestCoordinatorViewsButDoesNotEdit(t *testing.T) {
	// Coordenador visualiza, aprova, compartilha e exporta; não cria/edita/duplica.
	p := planOwnedBy("usr_ana")
	coord := coordinator("usr_coord")

	for _, c := range []Capability{CapView, CapApprove, CapShare, CapExport} {
		if !p.Can(coord, c) {
			t.Errorf("coordenador deveria poder %s", c)
		}
	}
	for _, c := range []Capability{CapEdit, CapPublish, CapArchive, CapDelete, CapDuplicate} {
		if p.Can(coord, c) {
			t.Errorf("coordenador não deveria poder %s", c)
		}
	}
}

func TestProfessorOwnerCannotPublish(t *testing.T) {
	p := planOwnedBy("usr_ana")
	ana := professor("usr_ana")
	if p.Can(ana, CapPublish) || p.Can(ana, CapApprove) {
		t.Fatal("professor dono não deveria publicar/aprovar; só o coordenador aprova")
	}
	if !p.Can(ana, CapEdit) {
		t.Fatal("professor dono deveria poder editar")
	}
}

func TestAdminHasFullAccess(t *testing.T) {
	// PM-04 — administrador tem acesso total dentro do tenant.
	p := planOwnedBy("usr_ana")
	root := admin("usr_root")
	for _, c := range []Capability{
		CapView, CapEdit, CapPublish, CapApprove, CapArchive,
		CapDelete, CapDuplicate, CapShare, CapExport,
	} {
		if !p.Can(root, c) {
			t.Errorf("administrador deveria poder %s", c)
		}
	}
}

func TestCanViewTenant(t *testing.T) {
	cases := []struct {
		actor Actor
		want  bool
	}{
		{professor("usr_ana"), false},
		{coordinator("usr_coord"), true},
		{admin("usr_root"), true},
	}
	for _, c := range cases {
		if got := CanViewTenant(c.actor); got != c.want {
			t.Errorf("CanViewTenant(%s) = %v, quer %v", c.actor.Role, got, c.want)
		}
	}
}

func TestReadOwnerFilter(t *testing.T) {
	ana := professor("usr_ana")
	if got := ReadOwnerFilter(ana); got != "usr_ana" {
		t.Errorf("professor: ReadOwnerFilter = %q, quer usr_ana", got)
	}
	if got := ReadOwnerFilter(coordinator("usr_coord")); got != "" {
		t.Errorf("coordenador: ReadOwnerFilter = %q, quer \"\"", got)
	}
	if got := ReadOwnerFilter(admin("usr_root")); got != "" {
		t.Errorf("admin: ReadOwnerFilter = %q, quer \"\"", got)
	}
}

func TestCrossTenantIsInvisibleToEveryRole(t *testing.T) {
	// BR-08 + PM-06 — nem o administrador atravessa o tenant, e a negação é
	// not_found para não revelar que o plano existe.
	p := planOwnedBy("usr_ana") // tenantA
	for _, actor := range []Actor{
		{UserID: "usr_ana", Role: RoleProfessor, TenantID: tenantB},
		{UserID: "usr_coord", Role: RoleCoordinator, TenantID: tenantB},
		{UserID: "usr_root", Role: RoleAdmin, TenantID: tenantB},
	} {
		if p.Can(actor, CapView) {
			t.Errorf("%s de outro tenant não deveria visualizar", actor.Role)
		}
		if err := p.Authorize(actor, CapView); CodeOf(err) != CodeNotFound {
			t.Errorf("%s: Authorize devolveu %v, quer not_found", actor.Role, CodeOf(err))
		}
	}
}

func TestAuthorizeApproveMessageUsesCapabilityLabel(t *testing.T) {
	p := planOwnedBy("usr_ana")
	err := p.Authorize(professor("usr_ana"), CapApprove)
	if CodeOf(err) != CodeForbidden {
		t.Fatalf("code = %v, quer forbidden", CodeOf(err))
	}
	var domainErr *Error
	if !errors.As(err, &domainErr) || !strings.Contains(domainErr.Message, "aprovar") {
		t.Fatalf("message = %v, quer conter aprovar", err)
	}
}

func TestStudentHasNoPlanCapabilities(t *testing.T) {
	p := planOwnedBy("usr_ana")
	stu := student("stu_1", "cls_9a")
	for _, c := range []Capability{
		CapView, CapEdit, CapPublish, CapApprove, CapArchive,
		CapDelete, CapDuplicate, CapShare, CapExport,
	} {
		if p.Can(stu, c) {
			t.Errorf("aluno não deveria poder %s", c)
		}
	}
}

func TestActorValidate(t *testing.T) {
	if err := (Actor{UserID: "u", Role: RoleProfessor, TenantID: "t"}).Validate(); err != nil {
		t.Errorf("ator válido rejeitado: %v", err)
	}
	for name, a := range map[string]Actor{
		"sem user":   {Role: RoleProfessor, TenantID: "t"},
		"sem tenant": {UserID: "u", Role: RoleProfessor},
		"papel ruim": {UserID: "u", Role: "diretor", TenantID: "t"},
	} {
		if err := a.Validate(); CodeOf(err) != CodeValidation {
			t.Errorf("%s: quer validation_failed, veio %v", name, CodeOf(err))
		}
	}
}
