package httpapi

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestStatusForUnknownCodeIs500(t *testing.T) {
	if got := statusFor(lessonplan.Code("codigo_inexistente")); got != http.StatusInternalServerError {
		t.Fatalf("statusFor(unknown) = %d, quer 500", got)
	}
}

func TestBearerTokenRequiresPrefix(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Token abc")
	if got := bearerToken(req); got != "" {
		t.Fatalf("bearerToken sem Bearer = %q", got)
	}
	req.Header.Set("Authorization", "Bearer abc.def.ghi")
	if got := bearerToken(req); got != "abc.def.ghi" {
		t.Fatalf("bearerToken = %q", got)
	}
}
