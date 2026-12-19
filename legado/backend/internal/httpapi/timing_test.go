package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
)

// O handler vê o Stats no contexto e o resumo sai no cabeçalho, com o total e
// uma entrada por coleção, da mais demorada para a menos.
func TestServerTimingResumeOBanco(t *testing.T) {
	h := serverTiming(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		st := dbstats.From(r.Context())
		st.Add("classes", 200*time.Millisecond, 3000)
		st.Add("assessments", 900*time.Millisecond, 2<<20)
		st.Add("assessments", 100*time.Millisecond, 0)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/x", nil))
	got := rec.Header().Get("Server-Timing")
	for _, want := range []string{
		`db;dur=1200;desc="3 cmd, 2051 KB"`,
		`db-assessments;dur=1000;desc="2 cmd, 2048 KB"`,
		`db-classes;dur=200;desc="1 cmd, 3 KB"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Server-Timing = %q; falta %q", got, want)
		}
	}
	if !strings.HasPrefix(got, "app;dur=") || strings.Index(got, "db-assessments") > strings.Index(got, "db-classes") {
		t.Errorf("ordem errada: %q", got)
	}
}
