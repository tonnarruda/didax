// Package seed grava as escolas e contas de demonstração da fundação.
package seed

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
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
	demoID := sys.NewID()
	outraID := sys.NewID()
	schools := []school.School{
		{ID: demoID, Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia}, LiteracyWriting: true, CreditQuota: 1000, CreditMode: "shadow"},
		{ID: outraID, Slug: "outra", Name: "Outra Escola", Status: school.StatusActive},
	}
	for _, item := range schools {
		if err := store.InsertSchool(ctx, item); err != nil {
			return err
		}
	}
	users := []identity.User{
		{ID: sys.NewID(), TenantID: demoID, Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: sys.NewID(), TenantID: demoID, Email: "celia@escola.didax", Name: "Coord. Célia Mendes", Role: identity.RoleCoordinator, PasswordHash: hash, Status: identity.StatusActive},
		{ID: sys.NewID(), TenantID: demoID, Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive},
		{ID: sys.NewID(), TenantID: demoID, Email: "admin@escola.didax", Name: "Administração Demo", Role: identity.RoleAdmin, PasswordHash: hash, Status: identity.StatusActive},
		{ID: sys.NewID(), TenantID: demoID, Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive},
		{ID: sys.NewID(), TenantID: demoID, Email: "responsavel@escola.didax", Name: "Responsável Demo", Role: identity.RoleGuardian, PasswordHash: hash, Status: identity.StatusActive},
		{ID: sys.NewID(), TenantID: outraID, Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, item := range users {
		if err := store.InsertUser(ctx, item); err != nil {
			return err
		}
	}
	if err := store.InsertOperator(ctx, identity.Operator{
		ID: sys.NewID(), Email: "nina@didax", Name: "Nina", PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		return err
	}
	return store.InsertUser(ctx, identity.User{
		ID: sys.NewID(), TenantID: demoID, Email: "nova@escola.didax", Name: "Nova Pessoa",
		Role: identity.RoleProfessor, Status: identity.StatusPending,
	})
}
