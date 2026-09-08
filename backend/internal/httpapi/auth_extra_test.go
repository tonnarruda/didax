package httpapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestJWTAuthRejectsExpiredAndNotYetValid(t *testing.T) {
	priv, pub := mustEdKey(t)
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	auth := NewJWTAuth(pub, "didax", "didax-api", &sys.FixedClock{T: now}, nil)

	expired := mustEdToken(t, priv, edjwt.Claims{
		Sub: "u", Name: "N", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "j1",
		Iat: now.Unix(), Exp: now.Add(-time.Hour).Unix(),
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+expired)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("token expirado deveria falhar")
	}

	future := mustEdToken(t, priv, edjwt.Claims{
		Sub: "u", Name: "N", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "j2",
		Iat: now.Unix(), Exp: now.Add(time.Hour).Unix(), Nbf: now.Add(time.Hour).Unix(),
	})
	req.Header.Set("Authorization", "Bearer "+future)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("token nbf futuro deveria falhar")
	}
}

func TestJWTAuthRejectsMalformedParts(t *testing.T) {
	_, pub := mustEdKey(t)
	auth := NewJWTAuth(pub, "didax", "didax-api", &sys.FixedClock{T: time.Now()}, nil)
	for _, tok := range []string{"", "a.b", "!!!.b.c"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		if _, err := auth.Actor(req); err == nil {
			t.Fatalf("token %q deveria falhar", tok)
		}
	}
}

func TestDevAuthDefaultsProfessorRole(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(HeaderUser, "u")
	req.Header.Set(HeaderTenant, "t")
	actor, err := NewDevAuth().Actor(req)
	if err != nil {
		t.Fatal(err)
	}
	if actor.Role != lessonplan.RoleProfessor {
		t.Fatalf("role = %q", actor.Role)
	}
}

func TestNewJWTAuthNilClockUsesRealClock(t *testing.T) {
	_, pub := mustEdKey(t)
	auth := NewJWTAuth(pub, "didax", "didax-api", nil, nil)
	if auth == nil || auth.clock == nil {
		t.Fatal("clock deveria ter default")
	}
}

func TestJWTAuthRejectsUnsupportedAlgAndMissingExp(t *testing.T) {
	priv, pub := mustEdKey(t)
	now := time.Now()
	auth := NewJWTAuth(pub, "didax", "didax-api", &sys.FixedClock{T: now}, nil)

	header := b64Raw([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := b64Raw([]byte(`{"sub":"u","name":"N","role":"professor","tenant":"t","iss":"didax","aud":"didax-api","jti":"j","iat":1,"exp":9999999999}`))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+header+"."+payload+".xxx")
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("alg none deveria falhar")
	}

	noExp := signedEdHeader(t, priv, `{"alg":"EdDSA","typ":"JWT"}`, `{"sub":"u","name":"N","role":"professor","tenant":"t","iss":"didax","aud":"didax-api","jti":"j","iat":1}`)
	req.Header.Set("Authorization", "Bearer "+noExp)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("token sem exp deveria falhar")
	}
}

func TestActorFromEmptyContext(t *testing.T) {
	if got := actorFrom(context.Background()); got.UserID != "" {
		t.Fatalf("actorFrom vazio = %+v", got)
	}
}

func TestJWTAuthRejectsIncompleteClaims(t *testing.T) {
	priv, pub := mustEdKey(t)
	now := time.Now()
	auth := NewJWTAuth(pub, "didax", "didax-api", &sys.FixedClock{T: now}, nil)
	tok := mustEdToken(t, priv, edjwt.Claims{
		Sub: "u", Name: "N", Role: "professor", Tenant: "",
		Iss: "didax", Aud: "didax-api", JTI: "j", Iat: now.Unix(), Exp: now.Add(time.Hour).Unix(),
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("claims incompletas deveriam falhar")
	}
}

func TestJWTAuthRejectsRevokedJTI(t *testing.T) {
	priv, pub := mustEdKey(t)
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	deny := denyMap{"jti_rev": true}
	auth := NewJWTAuth(pub, "didax", "didax-api", &sys.FixedClock{T: now}, deny)
	tok := mustEdToken(t, priv, edjwt.Claims{
		Sub: "u", Name: "N", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "jti_rev",
		Iat: now.Unix(), Exp: now.Add(15 * time.Minute).Unix(),
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("jti revogado deveria falhar")
	}
}

func TestSplitList(t *testing.T) {
	if splitList("") != nil {
		t.Fatal("vazio = nil")
	}
	got := splitList(" a , ,b ")
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("splitList = %v", got)
	}
}

func mustEdKey(t *testing.T) (ed25519.PrivateKey, ed25519.PublicKey) {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	return priv, pub
}

func mustEdToken(t *testing.T, priv ed25519.PrivateKey, c edjwt.Claims) string {
	t.Helper()
	tok, err := edjwt.Sign(priv, c)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func signedEdHeader(t *testing.T, priv ed25519.PrivateKey, headerJSON, payloadJSON string) string {
	t.Helper()
	enc := func(s string) string { return b64Raw([]byte(s)) }
	signing := enc(headerJSON) + "." + enc(payloadJSON)
	sig := ed25519.Sign(priv, []byte(signing))
	return signing + "." + b64Raw(sig)
}

type denyMap map[string]bool

func (d denyMap) IsRevoked(_ context.Context, jti string) (bool, error) {
	return d[jti], nil
}

func b64Raw(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func TestExtractJTI(t *testing.T) {
	priv, _ := mustEdKey(t)
	now := time.Now()
	tok := mustEdToken(t, priv, edjwt.Claims{
		Sub: "u", Role: "professor", Tenant: "t",
		Iss: "didax", Aud: "didax-api", JTI: "jti_abc",
		Iat: now.Unix(), Exp: now.Add(time.Minute).Unix(),
	})
	jti, err := extractJTI(tok)
	if err != nil || jti != "jti_abc" {
		t.Fatalf("jti = %q, %v", jti, err)
	}
	if got, _ := extractJTI(""); got != "" {
		t.Fatal("vazio")
	}
}
