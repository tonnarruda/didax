package identity_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestSignerIssueHasRequiredClaims(t *testing.T) {
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)
	s := identity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	tok, jti, exp, err := s.Issue("usr_ana", "Ana", "professor", "sch_a", []string{"cls_9a"})
	if err != nil {
		t.Fatal(err)
	}
	if jti == "" {
		t.Fatal("jti vazio")
	}
	if !exp.Equal(now.Add(15 * time.Minute)) {
		t.Errorf("exp = %s", exp)
	}
	claims, err := edjwt.Verify(pub, tok, edjwt.Expected{Issuer: "didax", Audience: "didax-api", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if claims.Sub != "usr_ana" || claims.JTI != jti {
		t.Errorf("claims = %+v", claims)
	}
}

func TestNewSignerDefaults(t *testing.T) {
	priv, _, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	s := identity.NewSigner(priv, "didax", "didax-api", 0, nil, nil)
	if s.AccessTTL() != 15*time.Minute {
		t.Errorf("ttl = %s", s.AccessTTL())
	}
	if s.Issuer() != "didax" || s.Audience() != "didax-api" {
		t.Fatal("iss/aud")
	}
}
