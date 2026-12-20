package seed

import (
	"context"
	"log/slog"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// InviteStore lê a escola demo e a conta pendente do convite.
type InviteStore interface {
	FindSchoolBySlug(ctx context.Context, slug string) (school.School, error)
	FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error)
	InsertUser(ctx context.Context, value identity.User) error
}

// InviteIssuer emite o convite da conta pendente.
type InviteIssuer interface {
	IssueInvite(ctx context.Context, tenantID, userID string) (auth.IssuedInvite, error)
}

// EnsureDemoInvite garante uma conta pendente na escola demo e registra o link local.
func EnsureDemoInvite(ctx context.Context, store InviteStore, issuer InviteIssuer, logger *slog.Logger) error {
	demo, err := store.FindSchoolBySlug(ctx, "demo")
	if err != nil {
		return err
	}
	user, err := store.FindUserByTenantEmail(ctx, demo.ID, "nova@escola.didax")
	if err != nil {
		user = identity.User{
			ID: sys.NewID(), TenantID: demo.ID, Email: "nova@escola.didax", Name: "Nova Pessoa",
			Role: identity.RoleProfessor, Status: identity.StatusPending,
		}
		if err := store.InsertUser(ctx, user); err != nil {
			return err
		}
	}
	if user.Status != identity.StatusPending {
		return nil
	}
	issued, err := issuer.IssueInvite(ctx, demo.ID, user.ID)
	if err != nil {
		return err
	}
	if logger != nil {
		logger.Info("convite demo", "url", "http://demo.localhost:5173/convite#token="+issued.Token)
	}
	return nil
}
