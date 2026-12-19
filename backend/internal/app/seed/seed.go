// Package seed grava as escolas e contas de demonstração da fundação.
package seed

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Store é o repositório do seed.
type Store interface {
	InsertSchool(ctx context.Context, value school.School) error
	InsertUser(ctx context.Context, value identity.User) error
	InsertOperator(ctx context.Context, value identity.Operator) error
}

// Demo grava duas escolas, os papéis da escola demo e um operador.
func Demo(ctx context.Context, store Store) error {
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		return err
	}
	schools := []school.School{
		{ID: "sch_demo", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia}},
		{ID: "sch_outra", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive},
	}
	for _, item := range schools {
		if err := store.InsertSchool(ctx, item); err != nil {
			return err
		}
	}
	users := []identity.User{
		{ID: "usr_ana", TenantID: "sch_demo", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "usr_celia", TenantID: "sch_demo", Email: "celia@escola.didax", Name: "Coord. Célia Mendes", Role: identity.RoleCoordinator, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "usr_dir", TenantID: "sch_demo", Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "usr_adm", TenantID: "sch_demo", Email: "admin@escola.didax", Name: "Administração Demo", Role: identity.RoleAdmin, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "usr_aluno", TenantID: "sch_demo", Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "usr_bruno", TenantID: "sch_outra", Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, item := range users {
		if err := store.InsertUser(ctx, item); err != nil {
			return err
		}
	}
	return store.InsertOperator(ctx, identity.Operator{
		ID: "op_nina", Email: "nina@didax", Name: "Nina", PasswordHash: hash, Status: identity.StatusActive,
	})
}
