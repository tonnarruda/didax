package edjwt_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
)

func TestSignAndVerifyRoundtrip(t *testing.T) {
	priv, pub := mustKey(t)
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	claims := edjwt.Claims{
		Sub:     "usr_ana",
		Name:    "Prof. Ana",
		Role:    "professor",
		Tenant:  "sch_a",
		Classes: []string{"cls_9a"},
		Iss:     "didax",
		Aud:     "didax-api",
		JTI:     "jti_1",
		Iat:     now.Unix(),
		Exp:     now.Add(15 * time.Minute).Unix(),
	}

	token, err := edjwt.Sign(priv, claims)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	got, err := edjwt.Verify(pub, token, edjwt.Expected{
		Issuer:   "didax",
		Audience: "didax-api",
		Now:      now,
	})
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got.Sub != claims.Sub || got.Tenant != claims.Tenant || got.Role != claims.Role {
		t.Errorf("claims = %+v", got)
	}
	if got.JTI != "jti_1" || got.Iss != "didax" || got.Aud != "didax-api" {
		t.Errorf("iss/aud/jti = %+v", got)
	}
}

func TestVerifyRejects(t *testing.T) {
	priv, pub := mustKey(t)
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	valid := edjwt.Claims{
		Sub: "u", Name: "N", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "j1",
		Iat: now.Unix(), Exp: now.Add(15 * time.Minute).Unix(),
	}

	cases := map[string]string{
		"malformado":     "abc",
		"partes a menos": "a.b",
		"alg none":       signedWithHeader(t, priv, `{"alg":"none","typ":"JWT"}`, valid),
		"alg HS256":      signedWithHeader(t, priv, `{"alg":"HS256","typ":"JWT"}`, valid),
		"sem exp":        signedWithHeader(t, priv, `{"alg":"EdDSA","typ":"JWT"}`, withoutExp(valid)),
		"exp zero":       signedWithHeader(t, priv, `{"alg":"EdDSA","typ":"JWT"}`, withExp(valid, 0)),
		"expirado":       mustSign(t, priv, withExp(valid, now.Add(-time.Second).Unix())),
		"iss errado":     mustSign(t, priv, withIss(valid, "outro")),
		"aud errado":     mustSign(t, priv, withAud(valid, "outro")),
		"sem jti":        mustSign(t, priv, withoutJTI(valid)),
		"sem iat":        mustSign(t, priv, withoutIat(valid)),
		"nbf futuro":     mustSign(t, priv, withNbf(valid, now.Add(time.Hour).Unix())),
	}

	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := edjwt.Verify(pub, token, edjwt.Expected{
				Issuer: "didax", Audience: "didax-api", Now: now,
			})
			if err == nil {
				t.Fatalf("%s: deveria recusar", name)
			}
		})
	}

	t.Run("assinatura de outra chave", func(t *testing.T) {
		other, _ := mustKey(t)
		tok := mustSign(t, other, valid)
		if _, err := edjwt.Verify(pub, tokenOr(t, tok), edjwt.Expected{
			Issuer: "didax", Audience: "didax-api", Now: now,
		}); err == nil {
			t.Fatal("deveria recusar assinatura de outra chave")
		}
	})
}

func TestSignRequiresExp(t *testing.T) {
	priv, _ := mustKey(t)
	_, err := edjwt.Sign(priv, edjwt.Claims{
		Sub: "u", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "j", Iat: 1,
	})
	if err == nil {
		t.Fatal("Sign deveria recusar claims sem exp")
	}
}

func TestParseKeyRoundtrip(t *testing.T) {
	priv, pub := mustKey(t)
	pemPriv, err := edjwt.MarshalPrivatePEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	pemPub, err := edjwt.MarshalPublicPEM(pub)
	if err != nil {
		t.Fatal(err)
	}
	gotPriv, err := edjwt.ParsePrivatePEM(pemPriv)
	if err != nil {
		t.Fatal(err)
	}
	gotPub, err := edjwt.ParsePublicPEM(pemPub)
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.PrivateKey(gotPriv).Equal(priv) {
		t.Fatal("private mismatch")
	}
	if !ed25519.PublicKey(gotPub).Equal(pub) {
		t.Fatal("public mismatch")
	}
}

func TestParsePrivatePEMRejectsEmpty(t *testing.T) {
	if _, err := edjwt.ParsePrivatePEM(""); err == nil {
		t.Fatal("PEM vazio deveria falhar")
	}
	if _, err := edjwt.ParsePrivatePEM("not-a-pem"); err == nil {
		t.Fatal("PEM inválido deveria falhar")
	}
}

func mustKey(t *testing.T) (ed25519.PrivateKey, ed25519.PublicKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return priv, pub
}

func mustSign(t *testing.T, priv ed25519.PrivateKey, c edjwt.Claims) string {
	t.Helper()
	tok, err := edjwt.Sign(priv, c)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func tokenOr(t *testing.T, tok string) string {
	t.Helper()
	return tok
}

func signedWithHeader(t *testing.T, priv ed25519.PrivateKey, headerJSON string, c edjwt.Claims) string {
	t.Helper()
	payload, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	enc := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
	signing := enc([]byte(headerJSON)) + "." + enc(payload)
	sig := ed25519.Sign(priv, []byte(signing))
	return signing + "." + enc(sig)
}

func withoutExp(c edjwt.Claims) edjwt.Claims { c.Exp = 0; return c }
func withExp(c edjwt.Claims, exp int64) edjwt.Claims {
	c.Exp = exp
	return c
}
func withIss(c edjwt.Claims, iss string) edjwt.Claims { c.Iss = iss; return c }
func withAud(c edjwt.Claims, aud string) edjwt.Claims { c.Aud = aud; return c }
func withoutJTI(c edjwt.Claims) edjwt.Claims          { c.JTI = ""; return c }
func withoutIat(c edjwt.Claims) edjwt.Claims          { c.Iat = 0; return c }
func withNbf(c edjwt.Claims, nbf int64) edjwt.Claims {
	c.Nbf = nbf
	return c
}

func TestVerifyRejectsTamperedPayload(t *testing.T) {
	priv, pub := mustKey(t)
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	tok := mustSign(t, priv, edjwt.Claims{
		Sub: "u", Name: "N", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "j1",
		Iat: now.Unix(), Exp: now.Add(15 * time.Minute).Unix(),
	})
	parts := strings.Split(tok, ".")
	payload, _ := json.Marshal(map[string]any{
		"sub": "hacker", "name": "N", "role": "administrador", "tenant": "t",
		"iss": "didax", "aud": "didax-api", "jti": "j1",
		"iat": now.Unix(), "exp": now.Add(15 * time.Minute).Unix(),
	})
	parts[1] = base64.RawURLEncoding.EncodeToString(payload)
	if _, err := edjwt.Verify(pub, strings.Join(parts, "."), edjwt.Expected{
		Issuer: "didax", Audience: "didax-api", Now: now,
	}); err == nil {
		t.Fatal("payload adulterado deveria falhar")
	}
}
