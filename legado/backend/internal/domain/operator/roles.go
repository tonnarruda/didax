package operator

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Role é o perfil de acesso do operador ao backoffice (DIDAX-BACKOFFICE-001 §3.7).
// A primeira versão usa perfis simples; a permissão é aplicada no backend.
type Role string

const (
	// RoleSuperAdmin tem acesso completo: administradores, configurações
	// críticas, provedores e credenciais, financeiro e custos.
	RoleSuperAdmin Role = "super_admin"
	// RoleOperations cuida de escolas, usuários, operação, suporte e diagnóstico.
	RoleOperations Role = "operacional"
	// RoleFinance cuida de contratos, planos e preços, financeiro e custos.
	RoleFinance Role = "financeiro"
)

// Roles lista os perfis válidos, na ordem de exibição.
var Roles = []Role{RoleSuperAdmin, RoleOperations, RoleFinance}

// Permission é uma área do backoffice. Cada rota exige uma.
type Permission string

const (
	// PermDashboard: painel geral (qualquer perfil).
	PermDashboard Permission = "dashboard"
	// PermOperation: escolas, usuários e atividade da plataforma.
	PermOperation Permission = "operacao"
	// PermCommercial: contratos, mensalidades, propostas, planos e preços.
	PermCommercial Permission = "comercial"
	// PermFinance: consumo e custos de IA, uso justo, aportes e conferências.
	PermFinance Permission = "financeiro"
	// PermAIConfig: configuração de IA (pesos de crédito, provedores, credenciais).
	PermAIConfig Permission = "ia_config"
	// PermSupport: saúde dos serviços, erros e qualidade da IA.
	PermSupport Permission = "suporte"
	// PermAdmin: administradores e auditoria.
	PermAdmin Permission = "administracao"
)

var rolePermissions = map[Role][]Permission{
	RoleSuperAdmin: {PermDashboard, PermOperation, PermCommercial, PermFinance, PermAIConfig, PermSupport, PermAdmin},
	RoleOperations: {PermDashboard, PermOperation, PermSupport},
	RoleFinance:    {PermDashboard, PermCommercial, PermFinance},
}

// Valid indica se o perfil existe.
func (r Role) Valid() bool {
	_, ok := rolePermissions[r]
	return ok
}

// Permissions devolve as áreas do perfil, em ordem estável.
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
