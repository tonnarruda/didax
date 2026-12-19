package backoffice_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type downSessions struct {
	ports.SessionStore
	down bool
}

func (d *downSessions) AccessRevoked(ctx context.Context, jti string) (bool, error) {
	if d.down {
		return false, errors.New("server selection timeout")
	}
	return d.SessionStore.AccessRevoked(ctx, jti)
}

// F0-07: banco fora na verificação do operador não é "credencial inválida".
// O backoffice responde 503 e não desloga o operador.
func TestVerifyOperatorWithDatabaseDown(t *testing.T) {
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	idgen := &sys.SeqIDGen{}
	sessions := &downSessions{SessionStore: repo}
	svc := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Invites: repo, Clock: clock, IDs: idgen,
		Operators: repo, Audit: repo, Sessions: sessions,
		Auth: &backoffice.OperatorAuth{
			Signer: appidentity.NewSigner(priv, "didax", backoffice.OperatorAudience, backoffice.OperatorTokenTTL, clock, idgen),
			Public: pub, Hasher: appidentity.NewHasher(appidentity.MinCost),
		}})
	ctx := context.Background()
	_, password, err := svc.CreateOperator(ctx, "ops@didax.com.br", "Ops")
	if err != nil {
		t.Fatal(err)
	}
	login, err := svc.OperatorLogin(ctx, "ops@didax.com.br", password)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.VerifyOperator(ctx, login.Token); err != nil {
		t.Fatalf("com o banco no ar: %v", err)
	}
	sessions.down = true
	_, _, err = svc.VerifyOperator(ctx, login.Token)
	if err == nil || backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("banco fora tem que ser falha de infraestrutura, não credencial inválida: %v", err)
	}
	if _, _, err := svc.VerifyOperator(ctx, "token-falso"); !backoffice.IsOperatorUnauthorized(err) {
		t.Fatalf("token falso continua sendo credencial inválida: %v", err)
	}
}
