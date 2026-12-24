package lessonplan

import "strings"

// Actor é o usuário autenticado que executa a ação.
//
// ClassIDs vem do token e resolve compartilhamento por turma (PM-02) sem que o
// domínio precise consultar o cadastro de turmas.
type Actor struct {
	UserID   string
	Name     string
	Role     Role
	TenantID string
	ClassIDs []string
	// Scope recorta o que a coordenação vê (F1-01b, D3): as turmas
	// atribuídas a ela e os professores dessas turmas. Nil: sem recorte (a
	// escola toda), inclusive para o coordenador ainda sem turma atribuída.
	Scope *ViewScope
	// OperatorID é o operador Didax que usa o app como esta pessoa (admin).
	// Vazio quando é a própria pessoa.
	OperatorID string
}

// ViewScope é o recorte de visão de um coordenador com turmas atribuídas.
type ViewScope struct {
	Classes  map[string]bool
	Teachers map[string]bool
}

// SeesClass diz se o recorte deixa ver a turma.
func (a Actor) SeesClass(classID string) bool {
	return a.Scope == nil || a.Scope.Classes[classID]
}

// SeesOwner diz se o recorte deixa ver o conteúdo deste professor.
func (a Actor) SeesOwner(ownerID string) bool {
	return a.Scope == nil || a.Scope.Teachers[ownerID]
}

// roleViewPrefix marca o ator que é um papel da escola, e não uma pessoa: a
// equipe Didax no admin. Nenhum cadastro gera um ID assim.
const roleViewPrefix = "didax:"

// RoleViewID é o ID do papel na escola (admin.didaxedu.app). Um por escola,
// para que preferências e avisos não passem de uma para outra.
func RoleViewID(role Role, tenantID string) string {
	return roleViewPrefix + string(role) + ":" + tenantID
}

// IsRoleViewID diz se o ID é de um papel, e não de uma pessoa do cadastro.
func IsRoleViewID(id string) bool { return strings.HasPrefix(id, roleViewPrefix) }

// RoleView diz se o ator é um papel da escola. O professor assim vale por
// todos os professores; o aluno, por todas as turmas, mas sem nota nem entrega.
func (a Actor) RoleView() bool { return IsRoleViewID(a.UserID) }

// Owns diz se o conteúdo é do ator. O papel de professor é dono de tudo o que
// é dos professores da escola.
func (a Actor) Owns(ownerID string) bool {
	return ownerID != "" && (ownerID == a.UserID || (a.RoleView() && a.Role == RoleProfessor))
}

// Validate verifica se o ator está completo.
func (a Actor) Validate() error {
	var v validation
	v.require(strings.TrimSpace(a.UserID) != "", "sub", "required")
	v.require(strings.TrimSpace(a.TenantID) != "", "tenant", "required")
	v.require(a.Role.Valid(), "role", "invalid")
	return v.result("ator inválido")
}

// Capability é uma ação sujeita a permissão — ver a matriz em spec.md §5.
type Capability string

const (
	CapView      Capability = "view"
	CapEdit      Capability = "edit"
	CapPublish   Capability = "publish"
	CapApprove   Capability = "approve"
	CapArchive   Capability = "archive"
	CapDelete    Capability = "delete"
	CapDuplicate Capability = "duplicate"
	CapShare     Capability = "share"
	CapExport    Capability = "export"
)

// IsStudent indica se o ator é um aluno matriculado. Quem pode fazer o quê
// (criar, ver a escola, listar) está na matriz de domain/access (F0-05).
func IsStudent(a Actor) bool {
	return a.Role == RoleStudent
}

// Can decide se o ator pode executar a capacidade sobre este plano.
//
// Tenant diferente é sempre negado. O chamador deve traduzir a negação de
// visualização em not_found, não forbidden (PM-06), para não revelar que o plano
// existe.
func (p *Plan) Can(a Actor, c Capability) bool {
	if a.TenantID == "" || a.TenantID != p.TenantID {
		return false // BR-08
	}

	// PM-04 — administrador tem acesso total dentro do tenant.
	if a.Role == RoleAdmin {
		return true
	}

	if IsStudent(a) {
		if c != CapView || p.Status != StatusPublished {
			return false
		}
		return intersectsClassIDs(p.Info.ClassIDs, a.ClassIDs)
	}

	// Coordenação com turmas atribuídas vê os planos dos professores delas
	// (F1-01b); o resto da escola fica de fora.
	if a.Role == RoleCoordinator && !a.SeesOwner(p.OwnerID) {
		return false
	}

	// Rascunho é do professor: coordenação e direção só o enxergam quando ele é
	// enviado para aprovação. Devolvido para revisão, volta a ficar só com o
	// autor até ser reenviado. Espelhado em listFilter (adapters/mongo).
	if (a.Role == RoleCoordinator || a.Role == RoleDirector) && p.HiddenFromSchoolView() {
		return false
	}

	// Coordenador visualiza, aprova (publica), compartilha e exporta; não cria,
	// edita, duplica nem exclui. O professor cria em rascunho; a publicação
	// ocorre só após aprovação do coordenador.
	if a.Role == RoleCoordinator {
		switch c {
		case CapView, CapApprove, CapShare, CapExport:
			return true
		}
		return false
	}

	// Direção só lê (F1-01): vê e exporta, não aprova nem compartilha.
	if a.Role == RoleDirector {
		return c == CapView || c == CapExport
	}

	if a.Role != RoleProfessor {
		return false
	}

	// Dono tem todas as capacidades, exceto publicar (só o coordenador aprova).
	if a.Owns(p.OwnerID) {
		return c != CapPublish && c != CapApprove
	}

	// PM-02 — professor não-dono depende do compartilhamento.
	switch p.ShareAccessFor(a) {
	case ShareAccessEdit:
		switch c {
		case CapView, CapEdit, CapArchive, CapDuplicate, CapExport:
			return true
		}
		// Excluir, compartilhar, publicar e aprovar permanecem com dono/coordenador.
		return false
	case ShareAccessView:
		switch c {
		case CapView, CapDuplicate, CapExport:
			return true
		}
		return false
	}

	return false
}

// ShareAccessFor devolve o maior nível de acesso concedido ao ator por
// compartilhamento, ou "" quando não há nenhum.
func (p *Plan) ShareAccessFor(a Actor) ShareAccess {
	best := ShareAccess("")
	for _, s := range p.Shares {
		if !s.matches(a, p.TenantID) {
			continue
		}
		if s.Access == ShareAccessEdit {
			return ShareAccessEdit // não há nível acima; podemos parar
		}
		best = ShareAccessView
	}
	return best
}

func (s Share) matches(a Actor, tenantID string) bool {
	switch s.Target {
	case ShareTargetUser:
		return s.TargetID == a.UserID
	case ShareTargetClass:
		for _, c := range a.ClassIDs {
			if c == s.TargetID {
				return true
			}
		}
		return false
	case ShareTargetSchool:
		// Compartilhado com a escola alcança todo ator do mesmo tenant.
		return s.TargetID == tenantID || s.TargetID == a.TenantID
	}
	return false
}

// Authorize devolve o erro adequado quando o ator não pode executar a ação:
// not_found se ele nem enxerga o plano, forbidden se enxerga mas não pode agir.
func (p *Plan) Authorize(a Actor, c Capability) error {
	if !p.Can(a, CapView) {
		return NotFound("plano não encontrado")
	}
	if !p.Can(a, c) {
		return Forbidden("você não tem permissão para " + capabilityLabel(c) + " este plano")
	}
	return nil
}

func capabilityLabel(c Capability) string {
	switch c {
	case CapView:
		return "visualizar"
	case CapEdit:
		return "editar"
	case CapPublish:
		return "publicar"
	case CapApprove:
		return "aprovar"
	case CapArchive:
		return "arquivar"
	case CapDelete:
		return "excluir"
	case CapDuplicate:
		return "duplicar"
	case CapShare:
		return "compartilhar"
	case CapExport:
		return "exportar"
	}
	return string(c)
}

func intersectsClassIDs(planIDs, actorIDs []string) bool {
	if len(planIDs) == 0 || len(actorIDs) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(actorIDs))
	for _, id := range actorIDs {
		set[id] = struct{}{}
	}
	for _, id := range planIDs {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}
