package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestRecoverPanicReturns500(t *testing.T) {
	t.Parallel()

	srv := NewServer(Deps{}, NewDevAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	handler := srv.recoverPanic(srv.logRequests(mux))

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, quer 500", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	errObj, _ := body["error"].(map[string]any)
	if errObj["code"] != string(lessonplan.CodeInternal) || errObj["retryable"] != true {
		t.Fatalf("erro = %#v", errObj)
	}
}
