package operator

import "testing"

// Matriz DIDAX-BACKOFFICE2.0 §3.2.
func TestRoleMatrix(t *testing.T) {
	cases := []struct {
		p                     Permission
		super, ops, fin, tech bool
	}{
		{PermDashboard, true, true, true, true},
		{PermOrgsWrite, true, true, false, false},
		{PermOrgsRead, true, true, true, true},
		{PermUsersWrite, true, true, false, false},
		{PermContractsWrite, true, false, true, false},
		{PermContractsRead, true, true, true, true},
		{PermFinanceWrite, true, false, true, false},
		{PermFinanceRead, true, true, true, true},
		{PermAIUsageWrite, true, false, false, true},
		{PermAIProvidersWrite, true, false, false, true},
		{PermAIProvidersRead, true, true, true, true},
		{PermSupportWrite, true, true, false, false},
		{PermSupportRead, true, true, true, true},
		{PermAuditRead, true, true, true, true},
		{PermAdmins, true, false, false, false},
		{PermSettingsWrite, true, false, false, false},
		{PermSettingsTechnical, true, false, false, true},
		{PermSettingsRead, true, false, false, true},
		{PermMonitoringRead, true, true, false, true},
	}
	for _, c := range cases {
		got := []bool{RoleSuperAdmin.Can(c.p), RoleOperations.Can(c.p), RoleFinance.Can(c.p), RoleTechnical.Can(c.p)}
		want := []bool{c.super, c.ops, c.fin, c.tech}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%s perfil %s = %v, queria %v", c.p, Roles[i], got[i], want[i])
			}
		}
	}
	if Role("diretor").Valid() || Role("").Can(PermDashboard) {
		t.Fatal("perfil inexistente aceito")
	}
}

// Quem edita também consulta.
func TestWriteImpliesRead(t *testing.T) {
	pairs := map[Permission]Permission{
		PermOrgsWrite: PermOrgsRead, PermUsersWrite: PermUsersRead, PermContractsWrite: PermContractsRead,
		PermFinanceWrite: PermFinanceRead, PermAIUsageWrite: PermAIUsageRead, PermAIProvidersWrite: PermAIProvidersRead,
		PermSupportWrite: PermSupportRead, PermSettingsWrite: PermSettingsRead, PermSettingsTechnical: PermSettingsRead,
	}
	for _, r := range Roles {
		for w, rd := range pairs {
			if r.Can(w) && !r.Can(rd) {
				t.Errorf("%s edita %s sem consultar %s", r, w, rd)
			}
		}
	}
}

func TestLegacyOperatorIsSuperAdmin(t *testing.T) {
	if (Operator{}).EffectiveRole() != RoleSuperAdmin {
		t.Fatal("conta antiga sem perfil deveria valer Super Admin")
	}
	if _, err := ParseRole(""); err == nil {
		t.Fatal("perfil vazio aceito")
	}
}
