// Package reqctx carrega a identidade do autor de um request pelo context.Context
// (SPEC-001 §4.3, RF-GW-01). O gateway grava; serviços e handlers leem.
package reqctx

import "context"

// Role é o papel do usuário na escola ativa (PRD §2).
type Role string

// Papéis do PRD §2.
const (
	RolePlatformAdmin Role = "PLATFORM_ADMIN"
	RoleSchoolAdmin   Role = "SCHOOL_ADMIN"
	RoleCoordinator   Role = "COORDINATOR"
	RoleTeacher       Role = "TEACHER"
)

// Valid diz se r é um dos papéis conhecidos.
func (r Role) Valid() bool {
	switch r {
	case RolePlatformAdmin, RoleSchoolAdmin, RoleCoordinator, RoleTeacher:
		return true
	}
	return false
}

// RequestContext é a identidade do autor do request.
type RequestContext struct {
	UserID string
	// ActiveSchoolID fica vazio fora de /schools/current/* e /ai/*.
	ActiveSchoolID string
	// Role fica vazio quando não há escola ativa.
	Role            Role
	IsPlatformAdmin bool
	RequestID       string
}

// Authenticated diz se o request tem um usuário identificado.
func (rc RequestContext) Authenticated() bool {
	return rc.UserID != ""
}

type ctxKey struct{}

// With devolve uma cópia de ctx carregando rc.
func With(ctx context.Context, rc RequestContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, rc)
}

// From devolve o RequestContext gravado em ctx. ok é false quando não há nenhum,
// o que só acontece fora do pipeline do gateway (rota pública, teste, job).
func From(ctx context.Context) (rc RequestContext, ok bool) {
	rc, ok = ctx.Value(ctxKey{}).(RequestContext)
	return rc, ok
}
