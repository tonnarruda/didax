package plans_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// O papel de professor (admin) vê e edita o plano de qualquer um, mas não
// apaga a lixeira de todos de uma vez.
func TestRoleViewSeesEveryPlanButCannotEmptyTheTrash(t *testing.T) {
	h := newHarness(t)
	view := lessonplan.Actor{UserID: lessonplan.RoleViewID(lessonplan.RoleProfessor, h.ana.TenantID), Name: "Didax", Role: lessonplan.RoleProfessor, TenantID: h.ana.TenantID}
	p := h.createPlan()
	page, err := h.svc.List(h.ctx(), view, lessonplan.Query{}.Normalize())
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("lista = %+v, %v", page, err)
	}
	if _, err := h.svc.Trash(h.ctx(), view, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.EmptyTrash(h.ctx(), view); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("esvaziar = %v, quer proibido", err)
	}
	if n, err := h.svc.EmptyTrash(h.ctx(), h.ana); err != nil || n != 1 {
		t.Fatalf("o plano da Ana tinha que continuar na lixeira: %d, %v", n, err)
	}
}
