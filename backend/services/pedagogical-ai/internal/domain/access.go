package domain

import (
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Mensagens de acesso (vão para o cliente).
const (
	MsgPlanNotFound = "plano não encontrado"
	MsgOnlyAuthor   = "Só quem criou o plano pode alterá-lo."
)

func schoolRole(r reqctx.Role) bool {
	return r == reqctx.RoleSchoolAdmin || r == reqctx.RoleCoordinator || r == reqctx.RoleTeacher
}

// CanUseAI diz se o papel pode esclarecer, gerar e criar planos (§6.6). Qual
// turma e disciplina, quem decide é o SchoolClient (FR-65): o professor só as
// próprias, admin e coordenador qualquer uma.
func CanUseAI(r reqctx.Role) bool { return schoolRole(r) }

// SeesAllPlans diz se o papel vê todos os planos da escola (FR-75).
func SeesAllPlans(r reqctx.Role) bool {
	return r == reqctx.RoleSchoolAdmin || r == reqctx.RoleCoordinator
}

// CanSee diz se o usuário vê o plano: admin e coordenador, todos da escola; o
// professor, os próprios (FR-75, AC-76). Fora disso o caso de uso responde 404.
func CanSee(r reqctx.Role, userID string, p Plan) bool {
	return SeesAllPlans(r) || (r == reqctx.RoleTeacher && userID != "" && p.AuthorUserID == userID)
}

// CheckAuthor aplica "o próprio plano" das ações de IA, adaptações e edição
// (§6.6): quem não vê o plano recebe 404; quem vê mas não é o autor, 403.
func CheckAuthor(r reqctx.Role, userID string, p Plan) error {
	if !CanSee(r, userID, p) {
		return errs.NewNotFound(MsgPlanNotFound)
	}
	if userID == "" || p.AuthorUserID != userID {
		return errs.NewForbidden(MsgOnlyAuthor)
	}
	return nil
}

// CheckDelete: SCHOOL_ADMIN apaga qualquer plano da escola; os outros, só os próprios (§6.6).
func CheckDelete(r reqctx.Role, userID string, p Plan) error {
	if r == reqctx.RoleSchoolAdmin {
		return nil
	}
	return CheckAuthor(r, userID, p)
}

// SeesFullWallet diz se o papel vê a carteira completa com o ledger (FR-59);
// o professor vê só o disponível.
func SeesFullWallet(r reqctx.Role) bool { return SeesAllPlans(r) }
