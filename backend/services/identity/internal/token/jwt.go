// Package token emite e verifica os access tokens (JWT EdDSA), gera os tokens
// opacos de sessão e convite e cuida do hash das senhas (SPEC-002 §6.8, T-04).
//
// O JWT é escrito à mão com crypto/ed25519 (D-14): só o formato que a própria API
// emite é aceito. Qualquer desvio vira errs.Unauthenticated, sem dizer qual.
package token

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Leeway é a tolerância de relógio na verificação (BR-31).
const Leeway = 30 * time.Second

// maxTokenLength corta tokens absurdos antes de decodificar.
const maxTokenLength = 4096

var b64 = base64.RawURLEncoding.Strict()

// O cabeçalho é sempre este, byte a byte.
var headerJSON = []byte(`{"alg":"EdDSA","typ":"JWT"}`)

// Claims são os dados do access token (BR-31).
type Claims struct {
	Subject       string    // userId
	PlatformAdmin bool      // isPlatformAdmin no momento da emissão (conferido de novo no backoffice, BR-35)
	Issuer        string    // iss
	Audience      string    // aud
	IssuedAt      time.Time // iat
	ExpiresAt     time.Time // exp
	ID            string    // jti
}

type payload struct {
	Sub string `json:"sub"`
	Adm bool   `json:"adm"`
	Iss string `json:"iss"`
	Aud string `json:"aud"`
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
	Jti string `json:"jti"`
}

// Issuer assina e verifica access tokens.
type Issuer struct {
	priv     ed25519.PrivateKey
	pub      ed25519.PublicKey
	issuer   string
	audience string
	ttl      time.Duration
	clock    sys.Clock
	ids      sys.IDGen
}

// NewIssuer cria o emissor. Entra em pânico com chave inválida: é erro de composição
// (a configuração já validou a chave).
func NewIssuer(priv ed25519.PrivateKey, issuer, audience string, ttl time.Duration, clock sys.Clock, ids sys.IDGen) *Issuer {
	if len(priv) != ed25519.PrivateKeySize {
		panic("token: chave Ed25519 inválida")
	}
	return &Issuer{
		priv: priv, pub: priv.Public().(ed25519.PublicKey), issuer: issuer, audience: audience,
		ttl: ttl, clock: clock, ids: ids,
	}
}

// TTL é a validade dos tokens emitidos.
func (i *Issuer) TTL() time.Duration { return i.ttl }

// Sign emite um access token para o usuário.
func (i *Issuer) Sign(userID string, platformAdmin bool) (string, time.Time, error) {
	now := i.clock.Now().Truncate(time.Second)
	exp := now.Add(i.ttl)
	body, err := json.Marshal(payload{
		Sub: userID, Adm: platformAdmin, Iss: i.issuer, Aud: i.audience,
		Iat: now.Unix(), Exp: exp.Unix(), Jti: i.ids.NewID(),
	})
	if err != nil {
		return "", time.Time{}, err
	}
	signing := b64.EncodeToString(headerJSON) + "." + b64.EncodeToString(body)
	sig := ed25519.Sign(i.priv, []byte(signing))
	return signing + "." + b64.EncodeToString(sig), exp, nil
}

// Verify confere o token e devolve os claims. Qualquer falha é
// errs.Unauthenticated com a mesma mensagem: o cliente não aprende o motivo.
func (i *Issuer) Verify(tok string) (Claims, error) {
	c, ok := i.verify(tok)
	if !ok {
		return Claims{}, errs.NewUnauthenticated("sessão inválida ou expirada")
	}
	return c, nil
}

func (i *Issuer) verify(tok string) (Claims, bool) {
	if tok == "" || len(tok) > maxTokenLength {
		return Claims{}, false
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return Claims{}, false
	}
	header, err := b64.DecodeString(parts[0])
	// Só o cabeçalho exato: barra alg diferente (none, HS256…), crit e campos extras.
	if err != nil || !bytes.Equal(header, headerJSON) {
		return Claims{}, false
	}
	sig, err := b64.DecodeString(parts[2])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Claims{}, false
	}
	if !ed25519.Verify(i.pub, []byte(parts[0]+"."+parts[1]), sig) {
		return Claims{}, false
	}
	body, err := b64.DecodeString(parts[1])
	if err != nil {
		return Claims{}, false
	}
	var p payload
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return Claims{}, false
	}
	now := i.clock.Now()
	iat, exp := time.Unix(p.Iat, 0).UTC(), time.Unix(p.Exp, 0).UTC()
	switch {
	case p.Sub == "", p.Jti == "", p.Iat == 0, p.Exp == 0,
		p.Iss != i.issuer, p.Aud != i.audience,
		!exp.After(iat),
		iat.After(now.Add(Leeway)),
		!now.Before(exp.Add(Leeway)):
		return Claims{}, false
	}
	return Claims{
		Subject: p.Sub, PlatformAdmin: p.Adm, Issuer: p.Iss, Audience: p.Aud,
		IssuedAt: iat, ExpiresAt: exp, ID: p.Jti,
	}, true
}
