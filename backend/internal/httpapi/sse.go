package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// Geração com progresso (P2.4): com ?stream=1, a rota responde em SSE. Os
// cabeçalhos só saem no primeiro evento: erro de validação, que acontece antes
// de a IA começar, continua sendo uma resposta JSON comum com o status certo.

type sseWriter struct {
	w       http.ResponseWriter
	rc      *http.ResponseController
	mu      sync.Mutex
	started bool
}

func newSSE(w http.ResponseWriter) *sseWriter {
	return &sseWriter{w: w, rc: http.NewResponseController(w)}
}

func (s *sseWriter) event(name string, payload any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started {
		h := s.w.Header()
		h.Set("Content-Type", "text/event-stream; charset=utf-8")
		h.Set("Cache-Control", "no-cache, no-transform")
		h.Set("X-Accel-Buffering", "no") // proxies como nginx não seguram o stream
		s.w.WriteHeader(http.StatusOK)
		s.started = true
	}
	data, err := json.Marshal(payload)
	if err != nil {
		data = []byte(`{}`)
	}
	_, _ = fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", name, data)
	_ = s.rc.Flush()
}

// captureWriter guarda o que writeError escreveria, para o erro sair como
// evento depois que o stream já começou.
type captureWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (c *captureWriter) Header() http.Header         { return c.header }
func (c *captureWriter) WriteHeader(status int)      { c.status = status }
func (c *captureWriter) Write(b []byte) (int, error) { return c.body.Write(b) }

func (s *Server) sseError(sse *sseWriter, r *http.Request, err error) {
	cw := &captureWriter{header: http.Header{}}
	s.writeError(cw, r, err)
	var body map[string]any
	if json.Unmarshal(cw.body.Bytes(), &body) != nil {
		body = map[string]any{"error": map[string]any{"code": "internal", "message": err.Error()}}
	}
	body["status"] = cw.status
	sse.event("error", body)
}
