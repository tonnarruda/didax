// Package access é a matriz única de permissões (F0-05): papel × recurso ×
// ação → alcance. Antes, cada serviço combinava CanCreate, CanViewTenant e
// ReadOwnerFilter do seu jeito e as regras divergiam (o banco de questões
// ficava fora do alcance da coordenação, por exemplo). Um papel novo, como o
// diretor (F1-01), é uma coluna a mais aqui.
//
// O aluno não está na matriz: o que ele vê (conteúdo publicado nas turmas em
// que está matriculado, as próprias entregas) depende de turma e de status, e
// cada serviço trata isso no seu caminho de aluno.
package access

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Resource é um tipo de recurso sujeito a permissão.
type Resource string

const (
	Assessment Resource = "assessment"
	Material   Resource = "material"
	Question   Resource = "question"
	Correction Resource = "correction"
)

// Action é o que se faz com o recurso. Manage cobre criar, editar, apagar,
// publicar, gerar com IA e, na correção, corrigir.
type Action string

const (
	View   Action = "view"
	Manage Action = "manage"
)

// Scope é até onde a permissão alcança dentro da escola. A escola em si
// (tenant) é sempre filtrada antes, no repositório.
type Scope int

const (
	// None: o papel não faz a ação.
	None Scope = iota
	// Own: só nos recursos de que o ator é dono.
	Own
	// Tenant: em qualquer recurso da escola.
	Tenant
)

// contentRules é a regra comum dos conteúdos do professor.
var contentRules = map[lessonplan.Role]map[Action]Scope{
	lessonplan.RoleProfessor:   {View: Own, Manage: Own},
	lessonplan.RoleCoordinator: {View: Tenant, Manage: None},
	lessonplan.RoleAdmin:       {View: Tenant, Manage: Tenant},
}

// matrix é a fonte única das regras. Questão segue a mesma regra dos outros
// conteúdos desde F0-05 (antes, nem coordenação nem administração viam o
// banco de questões dos professores).
var matrix = map[Resource]map[lessonplan.Role]map[Action]Scope{
	Assessment: contentRules,
	Material:   contentRules,
	Question:   contentRules,
	Correction: contentRules,
}

// ScopeOf devolve o alcance do papel na ação sobre o recurso. Combinação que
// não está na matriz é None (fail-closed).
func ScopeOf(role lessonplan.Role, r Resource, a Action) Scope {
	return matrix[r][role][a]
}

// Allows diz se o ator faz a ação em pelo menos algum recurso desse tipo (ex.:
// pode criar avaliações).
func Allows(actor lessonplan.Actor, r Resource, a Action) bool {
	return ScopeOf(actor.Role, r, a) != None
}

// AllowsOn diz se o ator faz a ação sobre um recurso específico, dado o dono.
func AllowsOn(actor lessonplan.Actor, r Resource, a Action, ownerID string) bool {
	switch ScopeOf(actor.Role, r, a) {
	case Tenant:
		return true
	case Own:
		return ownerID != "" && ownerID == actor.UserID
	}
	return false
}

// ListOwner devolve o filtro de dono para listar o recurso: "" lista a escola
// toda; senão, só os do ator. Sem permissão de ver, filtra pelo próprio ator
// (lista vazia na prática), nunca pela escola toda.
func ListOwner(actor lessonplan.Actor, r Resource) string {
	if ScopeOf(actor.Role, r, View) == Tenant {
		return ""
	}
	return actor.UserID
}
