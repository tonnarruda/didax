package credits_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-024 CP-03: com liberação padrão no contrato, cada professor ativo
// recebe o padrão sem a coordenação agir; a escola nova não passa pela
// divisão da regra antiga.
func TestDefaultAllocationFromContract(t *testing.T) {
	h := newHarness(t, 3, 2400, school.CreditsActive)
	ctx := context.Background()
	sch, _ := h.repo.FindSchool(ctx, tenant)
	sch.TeacherCredits = 200
	if err := h.repo.UpdateSchool(ctx, sch); err != nil {
		t.Fatal(err)
	}
	svc := h.withCaps()
	for _, id := range []string{"usr_p1", "usr_p2", "usr_p3"} {
		st, err := svc.TeacherStatus(ctx, tenant, id)
		if err != nil {
			t.Fatal(err)
		}
		if st.Base != 200 {
			t.Fatalf("%s: liberação %d, queria 200 (padrão, não 2400÷3)", id, st.Base)
		}
	}
}

// SPEC-024 CP-04 (T-05): professor que entra no meio do mês recebe o padrão
// cheio, da sobra da escola.
func TestDefaultAllocationForLateTeacher(t *testing.T) {
	h := newHarness(t, 11, 2400, school.CreditsActive)
	ctx := context.Background()
	sch, _ := h.repo.FindSchool(ctx, tenant)
	sch.TeacherCredits = 200
	_ = h.repo.UpdateSchool(ctx, sch)
	svc := h.withCaps()
	if _, err := svc.TeacherStatus(ctx, tenant, "usr_p1"); err != nil {
		t.Fatal(err)
	}
	h.addUser(t, "usr_p12", lessonplan.RoleProfessor, identity.StatusActive)
	st, err := svc.TeacherStatus(ctx, tenant, "usr_p12")
	if err != nil || st.Base != 200 {
		t.Fatalf("12º professor: %+v %v", st, err)
	}
}

// SPEC-024 CP-04 (T-06): sem sobra, quem entra recebe o que sobra, não o
// padrão inteiro; a soma nunca passa do saldo da escola.
func TestDefaultAllocationCappedByPool(t *testing.T) {
	h := newHarness(t, 2, 250, school.CreditsActive)
	ctx := context.Background()
	sch, _ := h.repo.FindSchool(ctx, tenant)
	sch.TeacherCredits = 200
	_ = h.repo.UpdateSchool(ctx, sch)
	svc := h.withCaps()
	a, _ := svc.TeacherStatus(ctx, tenant, "usr_p1")
	b, _ := svc.TeacherStatus(ctx, tenant, "usr_p2")
	if a.Base+b.Base != 250 || a.Base != 200 || b.Base != 50 {
		t.Fatalf("liberações %d + %d, queria 200 + 50", a.Base, b.Base)
	}
}

// SPEC-024 CP-03 (T-07): o que a coordenação liberou não é trocado pelo padrão.
func TestDefaultAllocationKeepsCoordinatorValue(t *testing.T) {
	h := newHarness(t, 2, 2400, school.CreditsActive)
	ctx := context.Background()
	sch, _ := h.repo.FindSchool(ctx, tenant)
	sch.TeacherCredits = 200
	_ = h.repo.UpdateSchool(ctx, sch)
	svc := h.withCaps()
	if err := svc.SetAllocations(ctx, tenant, "usr_coord", map[string]int{"usr_p1": 300}); err != nil {
		t.Fatal(err)
	}
	a, _ := svc.TeacherStatus(ctx, tenant, "usr_p1")
	b, _ := svc.TeacherStatus(ctx, tenant, "usr_p2")
	if a.Base != 300 || b.Base != 200 {
		t.Fatalf("coordenação 300 e padrão 200, veio %d e %d", a.Base, b.Base)
	}
}

// Sem padrão no contrato (escola antiga): nada muda, o professor novo aguarda.
func TestNoDefaultKeepsWaiting(t *testing.T) {
	h := newHarness(t, 1, 100, school.CreditsActive)
	svc := h.withCaps()
	ctx := context.Background()
	if _, err := svc.TeacherStatus(ctx, tenant, "usr_p1"); err != nil {
		t.Fatal(err)
	}
	h.addUser(t, "usr_p9", lessonplan.RoleProfessor, identity.StatusActive)
	st, _ := svc.TeacherStatus(ctx, tenant, "usr_p9")
	if st.Base != 0 || st.Source != "aguardando" {
		t.Fatalf("sem padrão devia aguardar: %+v", st)
	}
}
