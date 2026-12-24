// Package edjwt assina e verifica JWT com Ed25519 (alg EdDSA).
//
// A verificação é escrita à mão: só EdDSA é aceito, o que elimina confusão de
// algoritmo (inclusive alg: none). exp é obrigatório — token sem expiração é
// recusado.
package edjwt

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

const algEdDSA = "EdDSA"

// Claims são as claims do access token Didax.
type Claims struct {
	Sub     string   `json:"sub"`
	Name    string   `json:"name,omitempty"`
	Role    string   `json:"role"`
	Tenant  string   `json:"tenant"`
	Classes []string `json:"classes,omitempty"`
	Iss     string   `json:"iss"`
	Aud     string   `json:"aud"`
	JTI     string   `json:"jti"`
	Iat     int64    `json:"iat"`
	Exp     int64    `json:"exp"`
	Nbf     int64    `json:"nbf,omitempty"`
	// AuthTime é quando a pessoa digitou a senha (OIDC auth_time). Sessão
	// renovada guarda o do login, para o teto absoluto (SPEC-016 BO-02).
	AuthTime int64 `json:"auth_time,omitempty"`
	// Act é o operador Didax que usa o app como esta pessoa (admin.didaxedu.app).
	Act string `json:"act,omitempty"`
}

// Expected descreve o que o verificador exige além da assinatura.
type Expected struct {
	Issuer   string
	Audience string
	Now      time.Time
}

var (
	errMalformed = errors.New("token malformado")
	errAlg       = errors.New("algoritmo não suportado")
	errSig       = errors.New("assinatura inválida")
	errExp       = errors.New("token sem expiração")
	errExpired   = errors.New("token expirado")
	errNbf       = errors.New("token ainda não é válido")
	errIss       = errors.New("emissor inválido")
	errAud       = errors.New("audiência inválida")
	errClaims    = errors.New("claims incompletas no token")
	errPEM       = errors.New("chave PEM inválida")
)

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// Sign assina as claims com Ed25519. Recusa claims sem exp > 0.
func Sign(priv ed25519.PrivateKey, c Claims) (string, error) {
	if c.Exp <= 0 {
		return "", errExp
	}
	header, err := json.Marshal(jwtHeader{Alg: algEdDSA, Typ: "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	signing := b64(header) + "." + b64(payload)
	sig := ed25519.Sign(priv, []byte(signing))
	return signing + "." + b64(sig), nil
}

// Verify valida assinatura EdDSA, iss, aud, jti, iat e exp obrigatório.
func Verify(pub ed25519.PublicKey, token string, exp Expected) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errMalformed
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, errMalformed
	}
	var header jwtHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return Claims{}, errMalformed
	}
	if header.Alg != algEdDSA {
		return Claims{}, errAlg
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Claims{}, errMalformed
	}
	if !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig) {
		return Claims{}, errSig
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, errMalformed
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, errMalformed
	}

	if claims.Exp <= 0 {
		return Claims{}, errExp
	}
	now := exp.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if now.After(time.Unix(claims.Exp, 0)) {
		return Claims{}, errExpired
	}
	if claims.Nbf > 0 && now.Before(time.Unix(claims.Nbf, 0)) {
		return Claims{}, errNbf
	}
	if claims.Iss != exp.Issuer {
		return Claims{}, errIss
	}
	if claims.Aud != exp.Audience {
		return Claims{}, errAud
	}
	if strings.TrimSpace(claims.JTI) == "" || claims.Iat <= 0 {
		return Claims{}, errClaims
	}
	if strings.TrimSpace(claims.Sub) == "" || strings.TrimSpace(claims.Tenant) == "" || strings.TrimSpace(claims.Role) == "" {
		return Claims{}, errClaims
	}
	return claims, nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// GenerateKey gera um par Ed25519.
func GenerateKey() (ed25519.PrivateKey, ed25519.PublicKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return priv, pub, nil
}

// MarshalPrivatePEM serializa a chave privada em PKCS#8 PEM.
func MarshalPrivatePEM(priv ed25519.PrivateKey) (string, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), nil
}

// MarshalPublicPEM serializa a chave pública em PKIX PEM.
func MarshalPublicPEM(pub ed25519.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})), nil
}

// ParsePrivatePEM lê uma chave privada Ed25519 PKCS#8.
func ParsePrivatePEM(raw string) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode([]byte(raw))
	if block == nil {
		return nil, errPEM
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("chave privada: %w", err)
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errPEM
	}
	return priv, nil
}

// ParsePublicPEM lê uma chave pública Ed25519 PKIX.
func ParsePublicPEM(raw string) (ed25519.PublicKey, error) {
	block, _ := pem.Decode([]byte(raw))
	if block == nil {
		return nil, errPEM
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("chave pública: %w", err)
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok {
		return nil, errPEM
	}
	return pub, nil
}
