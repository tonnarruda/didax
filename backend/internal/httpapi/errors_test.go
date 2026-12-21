package httpapi

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestWriteErrorOmitsPIIFromLogs(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	srv := NewServer(Deps{}, NewDevAuth(), log, nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/assessments/generate", nil)
	err := lessonplan.Internal("falha ao corrigir", fmt.Errorf("aluno Maria Silva gabarito vazou"))
	srv.writeError(rec, req, err)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	logged := buf.String()
	if strings.Contains(logged, "Maria Silva") || strings.Contains(logged, "gabarito vazou") {
		t.Fatalf("log vazou PII: %s", logged)
	}
	if !strings.Contains(logged, "internal") || !strings.Contains(logged, "/v1/assessments/generate") {
		t.Fatalf("deveria logar código e rota: %s", logged)
	}
}

func TestWriteErrorFeatureDisabled(t *testing.T) {
	srv := NewServer(Deps{}, NewDevAuth(), testLogger(), nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/history", nil)
	srv.writeError(rec, req, errFeatureDisabled("histórico de alterações indisponível"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, quer 503", rec.Code)
	}
	if rec.Body.String() == "" || !strings.Contains(rec.Body.String(), "feature_disabled") {
		t.Fatalf("envelope = %s", rec.Body.String())
	}
}

func TestWriteErrorPaths(t *testing.T) {
	srv := NewServer(Deps{}, NewDevAuth(), testLogger(), nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	srv.writeError(rec, req, errUnauthenticated("credencial ausente"))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("auth err = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.writeError(rec, req, lessonplan.Forbidden("negado"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.writeError(rec, req, lessonplan.Internal("falha interna", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("internal = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.writeError(rec, req, fmt.Errorf("boom"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("generic = %d", rec.Code)
	}
}

func TestAuthErrorString(t *testing.T) {
	err := errUnauthenticated("token inválido")
	if got := err.Error(); got != "unauthenticated: token inválido" {
		t.Fatalf("Error() = %q", got)
	}
}

func TestStatusForAllDomainCodes(t *testing.T) {
	cases := map[lessonplan.Code]int{
		lessonplan.CodeValidation:              http.StatusUnprocessableEntity,
		lessonplan.CodeUnsupportedExportFormat: http.StatusUnprocessableEntity,
		lessonplan.CodeForbidden:               http.StatusForbidden,
		lessonplan.CodeLetramentoNotAllowed:    http.StatusForbidden,
		lessonplan.CodeLiteracyWritingDisabled: http.StatusForbidden,
		lessonplan.CodeNotFound:                http.StatusNotFound,
		lessonplan.CodeConflict:                http.StatusConflict,
		lessonplan.CodeVersionConflict:         http.StatusConflict,
		lessonplan.CodeAIInvalidOutput:         http.StatusBadGateway,
		lessonplan.CodeAIUnavailable:           http.StatusServiceUnavailable,
		lessonplan.CodeAIQuotaExhausted:        http.StatusPaymentRequired,
		lessonplan.CodeAITeacherLimit:          http.StatusPaymentRequired,
		lessonplan.CodeInternal:                http.StatusInternalServerError,
	}
	for code, want := range cases {
		if got := statusFor(code); got != want {
			t.Fatalf("statusFor(%s) = %d, quer %d", code, got, want)
		}
	}
}

func TestWriteJSONNilBody(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusNoContent, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("body deveria estar vazio")
	}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
