// Package identity monta o identity-service (SPEC-002 §3): repositório, tokens, casos de
// uso, client e as duas portas que o gateway usa (autenticação por token e escola ativa,
// AR-07). Só cmd/api importa este pacote (AR-06); outros serviços usam services/identity/api.
package identity

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/app"
	"github.com/tonnarruda/didax/backend/services/identity/internal/httpapi"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/services/identity/internal/token"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Config é a configuração do serviço. O cmd/api a monta a partir de config.Auth: o
// serviço não depende de como a API lê o ambiente.
type Config struct {
	PrivateKey ed25519.PrivateKey // nil: chave efêmera (só faz sentido em AUTH_MODE=dev)
	Issuer     string
	Audience   string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	InviteTTL  time.Duration
	BcryptCost int
	AppBaseURL string
	// CookieSecure liga o atributo Secure do cookie de refresh (ENV=production, BR-33).
	CookieSecure bool
}

// Module é o serviço montado.
type Module struct {
	repo   *store.Repo
	svc    *app.Service
	client *app.Client
	http   *httpapi.Handlers
}

// New monta o serviço sobre o banco da aplicação (BR-14).
func New(db *mongo.Database, clock sys.Clock, cfg Config) *Module {
	key := cfg.PrivateKey
	if key == nil {
		// Sem chave configurada (AUTH_MODE=dev): os tokens deixam de valer quando a
		// API reinicia. Em produção a configuração exige a chave (SPEC-002 T-02).
		_, k, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			panic("identity: não foi possível gerar a chave efêmera: " + err.Error())
		}
		key = k
		slog.Warn("identity: sem JWT_PRIVATE_KEY, usando chave efêmera (tokens caem a cada reinício)")
	}
	repo := store.New(db)
	issuer := token.NewIssuer(key, cfg.Issuer, cfg.Audience, cfg.AccessTTL, clock, sys.ObjectIDGen{})
	svc := app.New(repo, issuer, token.NewHasher(cfg.BcryptCost), clock, app.Config{
		RefreshTTL: cfg.RefreshTTL, InviteTTL: cfg.InviteTTL, AppBaseURL: cfg.AppBaseURL,
	})
	return &Module{repo: repo, svc: svc, client: app.NewClient(svc), http: httpapi.New(svc, httpapi.Options{SecureCookie: cfg.CookieSecure})}
}

var _ gateway.Module = (*Module)(nil)

// Mount registra as rotas HTTP do identity no gateway (§6).
func (m *Module) Mount(r *gateway.Router) { m.http.Mount(r) }

// EnsureIndexes cria os índices das collections id_* (BR-15).
func (m *Module) EnsureIndexes(ctx context.Context) error { return m.repo.EnsureIndexes(ctx) }

// EnsurePlatformAdmin cria o platform admin ou liga a flag (FR-28, comando
// -create-platform-admin). Devolve se criou e o nome de usuário.
func (m *Module) EnsurePlatformAdmin(ctx context.Context, email, name, password string, resetPassword bool) (bool, string, error) {
	return m.svc.EnsurePlatformAdmin(ctx, app.PlatformAdminInput{Email: email, Name: name, Password: password, ResetPassword: resetPassword})
}

// SetPorts liga as portas de vagas (billing) e de escola existente (school)
// depois que todos os módulos existem (SPEC-003 AR-09, D-22). O cmd/api passa o
// BillingClient e o SchoolClient.
func (m *Module) SetPorts(seats app.SeatPolicy, schools app.SchoolDirectory) {
	m.svc.SetPorts(seats, schools)
}

// Client devolve o IdentityClient para outros serviços (RF-ID-05).
func (m *Module) Client() api.IdentityClient { return m.client }

// Authenticator devolve a autenticação por token para o gateway (BR-24).
func (m *Module) Authenticator() *BearerAuthenticator { return &BearerAuthenticator{svc: m.svc} }

// MembershipVerifier devolve a conferência da escola ativa para o gateway (BR-26).
func (m *Module) MembershipVerifier() *Memberships { return &Memberships{repo: m.repo} }

var _ gateway.Authenticator = (*BearerAuthenticator)(nil)

// BearerAuthenticator lê Authorization: Bearer <token> e confere o token e o usuário.
type BearerAuthenticator struct {
	svc *app.Service
}

// Authenticate implementa a porta gateway.Authenticator.
func (a *BearerAuthenticator) Authenticate(r *http.Request) (reqctx.RequestContext, error) {
	h := r.Header.Get("Authorization")
	scheme, tok, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tok) == "" {
		return reqctx.RequestContext{}, errs.NewUnauthenticated("autenticação necessária")
	}
	return a.svc.Authenticate(r.Context(), strings.TrimSpace(tok))
}

// Memberships confere o vínculo ativo de um usuário com a escola.
type Memberships struct {
	repo *store.Repo
}

// ActiveRole implementa a porta gateway.MembershipVerifier: papel do vínculo ACTIVE,
// ou errs.Forbidden.
func (v *Memberships) ActiveRole(ctx context.Context, userID, schoolID string) (reqctx.Role, error) {
	return v.repo.ActiveRole(ctx, userID, schoolID)
}
