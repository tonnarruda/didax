package operator

import "testing"

func TestRoleMatrix(t *testing.T) {
	if !RoleSuperAdmin.Can(PermAdmin) || !RoleSuperAdmin.Can(PermAIConfig) {
		t.Fatal("super admin sem acesso completo")
	}
	if RoleOperations.Can(PermFinance) || RoleOperations.Can(PermCommercial) || RoleOperations.Can(PermAdmin) {
		t.Fatal("operacional com acesso indevido")
	}
	if RoleFinance.Can(PermOperation) || RoleFinance.Can(PermAdmin) || RoleFinance.Can(PermAIConfig) {
		t.Fatal("financeiro com acesso indevido")
	}
	if Role("diretor").Valid() || Role("").Can(PermDashboard) {
		t.Fatal("perfil inexistente aceito")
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
