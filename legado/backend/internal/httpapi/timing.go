package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
)

// serverTiming abre o contador de idas ao banco da requisição e, na primeira
// escrita da resposta, põe o resumo no cabeçalho Server-Timing (aparece na aba
// Rede do navegador e no curl -i):
//
//	app;dur=6100, db;dur=1450;desc="9 cmd, 2310 KB", db-assessments;dur=900;desc="2 cmd, 1800 KB"
//
// app é o tempo da requisição até a resposta começar a sair; db, o tempo
// somado esperando o banco. O que sobra de app é CPU da API. Só números e
// nomes de coleção: nada de dado de escola.
func serverTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		st := &dbstats.Stats{}
		tw := &timingWriter{ResponseWriter: w, start: time.Now(), stats: st}
		next.ServeHTTP(tw, r.WithContext(dbstats.With(r.Context(), st)))
	})
}

type timingWriter struct {
	http.ResponseWriter
	start time.Time
	stats *dbstats.Stats
	done  bool
}

func (t *timingWriter) stamp() {
	if t.done {
		return
	}
	t.done = true
	t.Header().Set("Server-Timing", timingHeader(time.Since(t.start), t.stats))
}

func (t *timingWriter) WriteHeader(status int) {
	t.stamp()
	t.ResponseWriter.WriteHeader(status)
}

func (t *timingWriter) Write(b []byte) (int, error) {
	t.stamp()
	return t.ResponseWriter.Write(b)
}

// Unwrap deixa http.ResponseController chegar ao writer real (Flush do SSE).
func (t *timingWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }

func timingHeader(app time.Duration, st *dbstats.Stats) string {
	ms := func(d time.Duration) string { return fmt.Sprintf("%.0f", float64(d.Microseconds())/1000) }
	kb := func(b int64) int64 { return (b + 1023) / 1024 }
	cmds, dur, bytes := st.Totals()
	parts := []string{
		"app;dur=" + ms(app),
		fmt.Sprintf(`db;dur=%s;desc="%d cmd, %d KB"`, ms(dur), cmds, kb(bytes)),
	}
	for _, c := range st.Colls() {
		parts = append(parts, fmt.Sprintf(`db-%s;dur=%s;desc="%d cmd, %d KB"`, c.Name, ms(c.Dur), c.Cmds, kb(c.Bytes)))
	}
	return strings.Join(parts, ", ")
}
