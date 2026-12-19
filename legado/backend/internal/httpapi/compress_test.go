package httpapi

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompressJSON(t *testing.T) {
	big := strings.Repeat(`{"skill_code":"EF07CI01","status":"difficulty"},`, 200)
	h := compressJSON(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "["+big+"{}]")
		case "/sse":
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "event: x\ndata: {}\n\n")
			_ = http.NewResponseController(w).Flush()
		case "/pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = io.WriteString(w, "%PDF-1.4")
		case "/empty":
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	get := func(path, accept string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if accept != "" {
			req.Header.Set("Accept-Encoding", accept)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := get("/json", "gzip, deflate, br")
	if rec.Header().Get("Content-Encoding") != "gzip" || rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("JSON com gzip aceito: cabeçalhos %v", rec.Header())
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := io.ReadAll(zr)
	var v []any
	if err := json.Unmarshal(plain, &v); err != nil || len(v) != 201 {
		t.Fatalf("JSON descomprimido inválido: %v, %d itens", err, len(v))
	}
	if rec.Body.Len() >= len(plain) {
		t.Fatalf("não comprimiu: %d bytes de %d", rec.Body.Len(), len(plain))
	}

	if rec := get("/json", ""); rec.Header().Get("Content-Encoding") != "" || !strings.HasPrefix(rec.Body.String(), "[") {
		t.Fatalf("sem Accept-Encoding deve sair puro: %v", rec.Header())
	}
	if rec := get("/json", "gzip;q=0"); rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("gzip;q=0 recusa gzip: %v", rec.Header())
	}
	for _, path := range []string{"/sse", "/pdf", "/empty"} {
		rec := get(path, "gzip")
		if rec.Header().Get("Content-Encoding") != "" {
			t.Fatalf("%s não pode ser comprimido: %v", path, rec.Header())
		}
	}
	if rec := get("/sse", "gzip"); !rec.Flushed || !strings.Contains(rec.Body.String(), "event: x") {
		t.Fatalf("SSE deve sair puro e com flush: flushed=%v %q", rec.Flushed, rec.Body.String())
	}
}
