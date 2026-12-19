package httpapi_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// denylist que simula o banco: fora do ar, ou respondendo "revogado".
type flakyDenylist struct {
	down    bool
	revoked bool
}

func (f *flakyDenylist) IsRevoked(context.Context, string) (bool, error) {
	if f.down {
		return false, errors.New("server selection timeout")
	}
	return f.revoked, nil
}

// F0-07: banco fora do ar na checagem de sessão é 503 (o app mantém o
// usuário logado), nunca 401 (que deslogava todo mundo numa instabilidade).
func TestSessionCheckWithDatabaseDownIs503(t *testing.T) {
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	signer := appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{})
	tok, _, _, _ := signer.Issue("usr_ana", "Ana", "professor", "sch_a", nil)
	deny := &flakyDenylist{}
	srv := httpapi.NewServer(httpapi.Deps{}, httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, deny),
		slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	h := srv.Handler()
	call := func() (int, map[string]any) {
		req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var body map[string]any
		if w.Body.Len() > 0 {
			body = decodeMap(t, w)
		}
		return w.Code, body
	}

	deny.down = true
	code, body := call()
	if code != http.StatusServiceUnavailable {
		t.Fatalf("banco fora na checagem de sessão = %d, quer 503", code)
	}
	if e := body["error"].(map[string]any); e["code"] != "service_unavailable" || e["retryable"] != true || e["request_id"] == "" {
		t.Fatalf("corpo do 503 = %v", e)
	}
	deny.down, deny.revoked = false, true
	if code, _ := call(); code != http.StatusUnauthorized {
		t.Fatalf("sessão revogada de verdade = %d, quer 401", code)
	}
}
