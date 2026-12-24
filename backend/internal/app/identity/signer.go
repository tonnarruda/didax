package identity

import (
	"crypto/ed25519"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Signer emite access tokens EdDSA com exp curto.
type Signer struct {
	priv      ed25519.PrivateKey
	issuer    string
	audience  string
	accessTTL time.Duration
	clock     sys.Clock
	ids       sys.IDGen
}

// NewSigner monta o emissor de access tokens.
func NewSigner(priv ed25519.PrivateKey, issuer, audience string, accessTTL time.Duration, clock sys.Clock, ids sys.IDGen) *Signer {
	if clock == nil {
		clock = sys.NewClock()
	}
	if ids == nil {
		ids = sys.NewIDGen()
	}
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	return &Signer{
		priv: priv, issuer: issuer, audience: audience,
		accessTTL: accessTTL, clock: clock, ids: ids,
	}
}

// Issue emite um access token e devolve o jti usado.
func (s *Signer) Issue(sub, name, role, tenant string, classes []string) (token, jti string, exp time.Time, err error) {
	now := s.clock.Now()
	exp = now.Add(s.accessTTL)
	jti = s.ids.NewID("jti")
	token, err = edjwt.Sign(s.priv, edjwt.Claims{
		Sub: sub, Name: name, Role: role, Tenant: tenant, Classes: classes,
		Iss: s.issuer, Aud: s.audience, JTI: jti,
		Iat: now.Unix(), Exp: exp.Unix(), Nbf: now.Unix(),
	})
	return token, jti, exp, err
}

// IssueUntil é Issue para sessão renovável: grava authTime (o login) e nunca
// passa de notAfter, o teto absoluto da sessão.
func (s *Signer) IssueUntil(sub, name, role, tenant string, authTime, notAfter time.Time) (token, jti string, exp time.Time, err error) {
	now := s.clock.Now()
	exp = now.Add(s.accessTTL)
	if notAfter.Before(exp) {
		exp = notAfter
	}
	jti = s.ids.NewID("jti")
	token, err = edjwt.Sign(s.priv, edjwt.Claims{
		Sub: sub, Name: name, Role: role, Tenant: tenant,
		Iss: s.issuer, Aud: s.audience, JTI: jti,
		Iat: now.Unix(), Exp: exp.Unix(), Nbf: now.Unix(), AuthTime: authTime.Unix(),
	})
	return token, jti, exp, err
}

// IssueAs é Issue para o operador Didax que usa o app como a pessoa: o token
// vale como o dela e diz quem está por trás (act).
func (s *Signer) IssueAs(operatorID, sub, name, role, tenant string, classes []string) (token string, err error) {
	now := s.clock.Now()
	return edjwt.Sign(s.priv, edjwt.Claims{
		Sub: sub, Name: name, Role: role, Tenant: tenant, Classes: classes, Act: operatorID,
		Iss: s.issuer, Aud: s.audience, JTI: s.ids.NewID("jti"),
		Iat: now.Unix(), Exp: now.Add(s.accessTTL).Unix(), Nbf: now.Unix(),
	})
}

// AccessTTL é a validade do access token.
func (s *Signer) AccessTTL() time.Duration { return s.accessTTL }

// Issuer é o iss gravado nos tokens.
func (s *Signer) Issuer() string { return s.issuer }

// Audience é o aud gravado nos tokens.
func (s *Signer) Audience() string { return s.audience }

// PublicKey deriva a chave pública da privada.
func (s *Signer) PublicKey() ed25519.PublicKey {
	return s.priv.Public().(ed25519.PublicKey)
}
