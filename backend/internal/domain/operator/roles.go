package operator

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Role é o perfil de acesso do operador ao backoffice (DIDAX-BACKOFFICE2.0 §3).
// A permissão é aplicada no backend, rota a rota; a tela só esconde menus.
type Role string

const (
	// RoleSuperAdmin tem acesso completo, inclusive administradores e
	// configurações globais.
	RoleSuperAdmin Role = "super_admin"
	// RoleOperations cuida de organizações, escolas, usuários, onboarding e suporte.
	RoleOperations Role = "operacional"
	// RoleFinance cuida de contratos, planos, preços, cobranças e indicadores financeiros.
	RoleFinance Role = "financeiro"
	// RoleTechnical cuida de monitoramento, provedores e modelos de IA, limites
	// de consumo e configurações técnicas (DIDAX-BACKOFFICE-003 D-03).
	RoleTechnical Role = "tecnico"
)

// Roles lista os perfis válidos, na ordem de exibição.
var Roles = []Role{RoleSuperAdmin, RoleOperations, RoleFinance, RoleTechnical}

// Permission é área + nível (DIDAX-BACKOFFICE-003 D-02). Cada rota exige uma.
// "editar" sempre inclui "ler": quem edita também consulta.
type Permission string

const (
	PermDashboard Permission = "dashboard"

	PermOrgsRead  Permission = "organizacoes.ler"
	PermOrgsWrite Permission = "organizacoes.editar"

	PermUsersRead  Permission = "usuarios.ler"
	PermUsersWrite Permission = "usuarios.editar"

	PermContractsRead  Permission = "contratos.ler"
	PermContractsWrite Permission = "contratos.editar"

	PermFinanceRead  Permission = "financeiro.ler"
	PermFinanceWrite Permission = "financeiro.editar"

	PermAIUsageRead  Permission = "ia_consumo.ler"
	PermAIUsageWrite Permission = "ia_consumo.editar"

	PermAIProvidersRead  Permission = "ia_provedores.ler"
	PermAIProvidersWrite Permission = "ia_provedores.editar"

	PermSupportRead  Permission = "suporte.ler"
	PermSupportWrite Permission = "suporte.editar"

	PermAnalyticsRead  Permission = "analytics.ler"
	PermMonitoringRead Permission = "monitoramento.ler"
	PermAuditRead      Permission = "auditoria.ler"

	// Conteúdo pedagógico da Didax: pré-requisitos entre habilidades (Radar).
	PermPedagogyRead  Permission = "pedagogico.ler"
	PermPedagogyWrite Permission = "pedagogico.editar"

	// PermAdmins: gerenciar administradores do backoffice (só Super Admin).
	PermAdmins Permission = "administradores"

	// PermSettingsRead consulta as configurações globais.
	PermSettingsRead Permission = "configuracoes.ler"
	// PermSettingsTechnical edita só as configurações da categoria técnica (D-04).
	PermSettingsTechnical Permission = "configuracoes.tecnicas"
	// PermSettingsWrite edita todas as configurações globais.
	PermSettingsWrite Permission = "configuracoes.editar"
)

// Matriz §3.2. As áreas fora da matriz seguem D-06.
var rolePermissions = map[Role][]Permission{
	RoleSuperAdmin: {
		PermDashboard,
		PermOrgsRead, PermOrgsWrite, PermUsersRead, PermUsersWrite,
		PermContractsRead, PermContractsWrite, PermFinanceRead, PermFinanceWrite,
		PermAIUsageRead, PermAIUsageWrite, PermAIProvidersRead, PermAIProvidersWrite,
		PermSupportRead, PermSupportWrite, PermAnalyticsRead, PermMonitoringRead, PermAuditRead,
		PermPedagogyRead, PermPedagogyWrite,
		PermAdmins, PermSettingsRead, PermSettingsTechnical, PermSettingsWrite,
	},
	RoleOperations: {
		PermDashboard,
		PermOrgsRead, PermOrgsWrite, PermUsersRead, PermUsersWrite,
		PermContractsRead, PermFinanceRead,
		PermAIUsageRead, PermAIProvidersRead,
		PermSupportRead, PermSupportWrite, PermAnalyticsRead, PermMonitoringRead, PermAuditRead,
		PermPedagogyRead, PermPedagogyWrite,
	},
	RoleFinance: {
		PermDashboard,
		PermOrgsRead, PermUsersRead,
		PermContractsRead, PermContractsWrite, PermFinanceRead, PermFinanceWrite,
		PermAIUsageRead, PermAIProvidersRead,
		PermSupportRead, PermAnalyticsRead, PermAuditRead,
		PermPedagogyRead,
	},
	RoleTechnical: {
		PermDashboard,
		PermOrgsRead, PermUsersRead,
		PermContractsRead, PermFinanceRead,
		PermAIUsageRead, PermAIUsageWrite, PermAIProvidersRead, PermAIProvidersWrite,
		PermSupportRead, PermAnalyticsRead, PermMonitoringRead, PermAuditRead,
		PermPedagogyRead, PermSettingsRead, PermSettingsTechnical,
	},
}

// Valid indica se o perfil existe.
func (r Role) Valid() bool {
	_, ok := rolePermissions[r]
	return ok
}

// Permissions devolve as permissões do perfil, em ordem estável.
func (r Role) Permissions() []Permission {
	return append([]Permission(nil), rolePermissions[r]...)
}

// Can indica se o perfil tem a permissão.
func (r Role) Can(p Permission) bool {
	for _, have := range rolePermissions[r] {
		if have == p {
			return true
		}
	}
	return false
}

// ParseRole valida o perfil informado; vazio é inválido.
func ParseRole(raw string) (Role, error) {
	r := Role(raw)
	if !r.Valid() {
		return "", lessonplan.Invalid("perfil de operador inválido", lessonplan.FieldError{Field: "role", Reason: "invalid"})
	}
	return r, nil
}

// EffectiveRole é o perfil do operador. Conta gravada antes dos perfis existirem
// não tem perfil: vale Super Admin, que era o acesso que ela já tinha.
func (o Operator) EffectiveRole() Role {
	if o.Role == "" {
		return RoleSuperAdmin
	}
	return o.Role
}
