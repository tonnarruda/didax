package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestJWTAuthRejectsExpiredAndNotYetValid(t *testing.T) {
	secret := "01234567890123456789012345678901"
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	auth := NewJWTAuth(secret, &sys.FixedClock{T: now})

	makeToken := func(exp, nbf int64) string {
		header := b64Raw([]byte(`{"alg":"HS256","typ":"JWT"}`))
		payload := b64Raw([]byte(fmt.Sprintf(
			`{"sub":"u","name":"N","role":"professor","tenant":"t","exp":%d,"nbf":%d}`, exp, nbf)))
		sig := b64Raw(hmacSHA256([]byte(header+"."+payload), []byte(secret)))
		return header + "." + payload + "." + sig
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+makeToken(now.Add(-time.Hour).Unix(), 0))
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("token expirado deveria falhar")
	}

	req.Header.Set("Authorization", "Bearer "+makeToken(now.Add(time.Hour).Unix(), now.Add(time.Hour).Unix()))
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("token nbf futuro deveria falhar")
	}
}

func TestJWTAuthRejectsMalformedParts(t *testing.T) {
	auth := NewJWTAuth("01234567890123456789012345678901", &sys.FixedClock{T: time.Now()})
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
	auth := NewJWTAuth("01234567890123456789012345678901", nil)
	if auth == nil || auth.clock == nil {
		t.Fatal("clock deveria ter default")
	}
}

func TestJWTAuthRejectsUnsupportedAlgAndBadSignature(t *testing.T) {
	secret := "01234567890123456789012345678901"
	auth := NewJWTAuth(secret, &sys.FixedClock{T: time.Now()})

	header := b64Raw([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := b64Raw([]byte(`{"sub":"u","name":"N","role":"professor","tenant":"t"}`))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+header+"."+payload+".xxx")
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("alg none deveria falhar")
	}

	validHeader := b64Raw([]byte(`{"alg":"HS256","typ":"JWT"}`))
	validPayload := b64Raw([]byte(`{"sub":"u","name":"N","role":"professor","tenant":"t"}`))
	badSig := b64Raw([]byte("invalid-signature"))
	req.Header.Set("Authorization", "Bearer "+validHeader+"."+validPayload+"."+badSig)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("assinatura inválida deveria falhar")
	}
}

func TestActorFromEmptyContext(t *testing.T) {
	if got := actorFrom(context.Background()); got.UserID != "" {
		t.Fatalf("actorFrom vazio = %+v", got)
	}
}

func TestJWTAuthRejectsIncompleteClaims(t *testing.T) {
	secret := "01234567890123456789012345678901"
	auth := NewJWTAuth(secret, &sys.FixedClock{T: time.Now()})
	header := b64Raw([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := b64Raw([]byte(`{"sub":"u","name":"N","role":"professor"}`))
	sig := b64Raw(hmacSHA256([]byte(header+"."+payload), []byte(secret)))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+header+"."+payload+"."+sig)
	if _, err := auth.Actor(req); err == nil {
		t.Fatal("claims incompletas deveriam falhar")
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

func b64Raw(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func hmacSHA256(msg, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(msg)
	return mac.Sum(nil)
}
