package domain

import (
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Action é uma ação da escola sujeita à matriz de permissões (§6.7). As ações
// do backoffice (criar escola, alterar assinatura) ficam nas rotas
// /backoffice, que já exigem platform admin (BR-28).
type Action int

// Ações da §6.7.
const (
	ActionViewSchool         Action = iota // ver dados da escola
	ActionEditSchool                       // editar dados da escola
	ActionViewAcademicYears                // listar anos letivos
	ActionManageAcademicYear               // criar, ativar e fechar ano letivo
	ActionManageClassGroup                 // criar turma, editar nome e turno, disciplinas e professores
	ActionArchiveClassGroup                // arquivar e desarquivar turma
	ActionViewClassGroups                  // ver turmas (o professor só as próprias, FR-45)
	ActionViewSeats                        // ver vagas (FR-55)
)

var permissions = map[Action][]reqctx.Role{
	ActionViewSchool:         {reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator, reqctx.RoleTeacher},
	ActionEditSchool:         {reqctx.RoleSchoolAdmin},
	ActionViewAcademicYears:  {reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator, reqctx.RoleTeacher},
	ActionManageAcademicYear: {reqctx.RoleSchoolAdmin},
	ActionManageClassGroup:   {reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator},
	ActionArchiveClassGroup:  {reqctx.RoleSchoolAdmin},
	ActionViewClassGroups:    {reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator, reqctx.RoleTeacher},
	ActionViewSeats:          {reqctx.RoleSchoolAdmin, reqctx.RoleCoordinator},
}

// Can diz se o papel na escola ativa pode fazer a ação (§6.7). Papel vazio ou
// PLATFORM_ADMIN não fazem nada aqui: o backoffice usa as próprias rotas.
func Can(role reqctx.Role, a Action) bool {
	for _, r := range permissions[a] {
		if r == role {
			return true
		}
	}
	return false
}

// Require devolve Forbidden quando o papel não pode fazer a ação.
func Require(role reqctx.Role, a Action) error {
	if !Can(role, a) {
		return errs.NewForbidden("sem permissão para esta ação")
	}
	return nil
}

// CanChangeClassGroup aplica a FR-47: nome e turno por SCHOOL_ADMIN ou
// COORDINATOR; mudar o status (arquivar, desarquivar) só SCHOOL_ADMIN.
func CanChangeClassGroup(role reqctx.Role, ch ClassGroupChange) error {
	if ch.Status != nil {
		if err := Require(role, ActionArchiveClassGroup); err != nil {
			return err
		}
	}
	return Require(role, ActionManageClassGroup)
}

// SeesAllClassGroups diz se o papel vê todas as turmas da escola (FR-45).
func SeesAllClassGroups(role reqctx.Role) bool {
	return role == reqctx.RoleSchoolAdmin || role == reqctx.RoleCoordinator
}

// VisibleSubjects aplica a FR-45 a uma turma: SCHOOL_ADMIN e COORDINATOR veem
// todas as disciplinas ativas; TEACHER vê só as disciplinas ativas de que é o
// professor. visible é false quando o usuário não deve nem saber que a turma
// existe: o caso de uso responde 404.
func VisibleSubjects(role reqctx.Role, userID string, subjects []ClassGroupSubject) (out []ClassGroupSubject, visible bool) {
	switch {
	case SeesAllClassGroups(role):
		for _, s := range subjects {
			if s.IsActive {
				out = append(out, s)
			}
		}
		return out, true
	case role == reqctx.RoleTeacher && userID != "":
		for _, s := range subjects {
			if s.IsActive && s.TeacherUserID == userID {
				out = append(out, s)
			}
		}
		return out, len(out) > 0
	}
	return nil, false
}

// MsgSubjectAccessNotFound é o 404 do ValidateClassSubjectAccess.
const MsgSubjectAccessNotFound = "turma ou disciplina não encontrada"

// CheckSubjectAccess é a regra do SchoolClient.ValidateClassSubjectAccess
// (§6.4): turma ACTIVE em ano não CLOSED e disciplina ativa na turma, senão
// NotFound; TEACHER precisa ser o professor daquela disciplina, senão
// Forbidden; SCHOOL_ADMIN e COORDINATOR acessam qualquer disciplina. subject
// nil = a disciplina não está na turma. A escola é conferida antes, na busca.
func CheckSubjectAccess(cg ClassGroup, year AcademicYear, subject *ClassGroupSubject, userID string, role reqctx.Role) error {
	if cg.Status != ClassGroupActive || year.Status == YearClosed || subject == nil || !subject.IsActive ||
		subject.ClassGroupID != cg.ID {
		return errs.NewNotFound(MsgSubjectAccessNotFound)
	}
	switch {
	case SeesAllClassGroups(role):
		return nil
	case role == reqctx.RoleTeacher && userID != "" && subject.TeacherUserID == userID:
		return nil
	}
	return errs.NewForbidden("sem acesso a esta disciplina da turma")
}
