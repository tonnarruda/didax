package api

import "context"

// ClassSubjectAccess é o resultado de ValidateClassSubjectAccess.
type ClassSubjectAccess struct {
	GradeLevelID   string
	AcademicYearID string
}

// SchoolClient é o que outros serviços podem pedir ao school-service (SPEC-003 §6.4).
//
// Erros seguem shared/errs: turma, disciplina ou escola fora do alcance é
// errs.NotFound; professor que não é o da disciplina é errs.Forbidden.
type SchoolClient interface {
	// ValidateClassSubjectAccess confere se o usuário, com o papel na escola,
	// pode trabalhar na disciplina da turma. role é SCHOOL_ADMIN, COORDINATOR ou
	// TEACHER.
	ValidateClassSubjectAccess(ctx context.Context, schoolID, classGroupID, subjectID, userID, role string) (ClassSubjectAccess, error)
	// SchoolExists diz se a escola existe (fecha a FR-33 da SPEC-002).
	SchoolExists(ctx context.Context, schoolID string) (bool, error)
}
