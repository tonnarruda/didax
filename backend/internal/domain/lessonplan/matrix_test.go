package lessonplan

import "testing"

// TestPermissionMatrix é a matriz de spec.md §5 em forma de tabela. Cada linha
// abaixo corresponde a uma coluna da matriz; mudou uma, muda a outra.
//
// O plano está "em aprovação" (rascunho enviado): é o estado em que todos os
// papéis da matriz enxergam o plano. O rascunho não enviado, que coordenação e
// direção não veem (PM-07), tem teste próprio.
func TestPermissionMatrix(t *testing.T) {
	const (
		V  = CapView
		E  = CapEdit
		P  = CapPublish
		AP = CapApprove
		AR = CapArchive
		D  = CapDelete
		DU = CapDuplicate
		S  = CapShare
		X  = CapExport
	)
	all := []Capability{V, E, P, AP, AR, D, DU, S, X}

	plan := func() *Plan {
		p := planOwnedBy("usr_ana")
		p.AwaitingReview = true
		p.Shares = []Share{
			{ID: "shr_e", Target: ShareTargetUser, TargetID: "usr_edit", Access: ShareAccessEdit},
			{ID: "shr_v", Target: ShareTargetUser, TargetID: "usr_view", Access: ShareAccessView},
		}
		return p
	}

	cases := []struct {
		name  string
		actor Actor
		can   []Capability
	}{
		{"professor dono", professor("usr_ana"), []Capability{V, E, AR, D, DU, S, X}},
		{"professor com compartilhamento edit", professor("usr_edit"), []Capability{V, E, AR, DU, X}},
		{"professor com compartilhamento view", professor("usr_view"), []Capability{V, DU, X}},
		{"professor de outro", professor("usr_bruno"), nil},
		{"coordenador", coordinator("usr_coord"), []Capability{V, AP, S, X}},
		{"direção", Actor{UserID: "usr_dir", Name: "D", Role: RoleDirector, TenantID: tenantA}, []Capability{V, X}},
		{"administrador", admin("usr_root"), all},
	}
	for _, c := range cases {
		want := map[Capability]bool{}
		for _, cap := range c.can {
			want[cap] = true
		}
		for _, cap := range all {
			if got := plan().Can(c.actor, cap); got != want[cap] {
				t.Errorf("%s / %s: Can=%v, matriz diz %v", c.name, cap, got, want[cap])
			}
		}
	}
}
