package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Proteção contra geração duplicada: o cliente manda Idempotency-Key em cada
// tentativa de uma ação de IA e reusa a chave quando reenvia o mesmo pedido
// (clique duplo, conexão que caiu antes do fim com o servidor já tendo gerado).
// A mesma chave não chama a IA nem cobra de novo: a primeira requisição roda;
// as repetidas esperam por ela e recebem a mesma resposta. Sem a chave, nada
// muda (clientes antigos).

const (
	idempotencyHeader = "Idempotency-Key"
	// idemTTL é por quanto tempo uma resposta fica guardada para repetição.
	idemTTL = 24 * time.Hour
	// idemStale é quando uma chave pendente é dada como abandonada (servidor
	// reiniciou no meio): mais que a geração mais longa.
	idemStale = 10 * time.Minute
	// idemWait é quanto a repetição espera a primeira terminar antes do 409.
	idemWait = 90 * time.Second
	// idemMaxBody é o maior corpo guardado; acima disso a chave é apagada e a
	// repetição roda de novo (nenhuma resposta de IA chega perto).
	idemMaxBody = 4 << 20
)

type idemStateKey struct{}

// idemState marca, no contexto, que a requisição terminou em erro.
type idemState struct{ failed atomic.Bool }

// markIdempotentFailure é chamado por writeError: resposta de erro não fica
// guardada, para a próxima tentativa rodar de novo.
func markIdempotentFailure(r *http.Request) {
	if st, ok := r.Context().Value(idemStateKey{}).(*idemState); ok {
		st.failed.Store(true)
	}
}

// SetIdempotencyStore liga a proteção contra geração duplicada nas rotas de IA.
func (s *Server) SetIdempotencyStore(store ports.IdempotencyStore) *Server {
	s.idem = store
	return s
}

// idempotent roda h uma vez por Idempotency-Key do usuário na rota.
func (s *Server) idempotent(w http.ResponseWriter, r *http.Request, actor lessonplan.Actor, h http.HandlerFunc) {
	raw := strings.TrimSpace(r.Header.Get(idempotencyHeader))
	if s.idem == nil || raw == "" {
		h(w, r)
		return
	}
	if len(raw) > 128 {
		s.writeError(w, r, lessonplan.Invalid("Idempotency-Key inválida",
			lessonplan.FieldError{Field: idempotencyHeader, Reason: "too_long"}))
		return
	}
	// A chave vale só para o mesmo usuário, na mesma rota.
	sum := sha256.Sum256([]byte(actor.TenantID + "\x00" + actor.UserID + "\x00" + r.Method + "\x00" + r.URL.Path + "\x00" + raw))
	key := "idem_" + hex.EncodeToString(sum[:])
	ctx := r.Context()
	deadline := time.Now().Add(idemWait)
	for {
		now := time.Now().UTC()
		rec, started, err := s.idem.BeginIdempotent(ctx, key, now, now.Add(idemTTL))
		if err != nil {
			// Sem o registro, segue sem a proteção em vez de derrubar a geração.
			s.log.WarnContext(ctx, "idempotência indisponível", slog.String("error", err.Error()))
			h(w, r)
			return
		}
		if started {
			s.runIdempotent(w, r, key, h)
			return
		}
		if rec.State == ports.IdempotentDone {
			replayIdempotent(w, rec)
			return
		}
		if now.Sub(rec.StartedAt) > idemStale {
			if ok, err := s.idem.TakeOverIdempotent(ctx, key, rec.StartedAt, now); err == nil && ok {
				s.runIdempotent(w, r, key, h)
				return
			}
		}
		if time.Now().After(deadline) {
			s.writeError(w, r, lessonplan.Conflict("Esta geração ainda está em andamento. Aguarde um pouco e tente de novo."))
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// runIdempotent roda h gravando a resposta: sucesso fica guardado para as
// repetições; erro apaga a chave.
func (s *Server) runIdempotent(w http.ResponseWriter, r *http.Request, key string, h http.HandlerFunc) {
	st := &idemState{}
	rw := &idemRecorder{ResponseWriter: w}
	h(rw, r.WithContext(context.WithValue(r.Context(), idemStateKey{}, st)))
	// WithoutCancel: o cliente pode ter caído; a geração já aconteceu e precisa
	// ficar guardada justamente para a próxima tentativa dele.
	ctx := context.WithoutCancel(r.Context())
	status := rw.status
	if status == 0 {
		status = http.StatusOK
	}
	if st.failed.Load() || status >= http.StatusBadRequest || rw.overflow {
		if err := s.idem.AbortIdempotent(ctx, key); err != nil {
			s.log.WarnContext(ctx, "idempotência: chave não apagada", slog.String("error", err.Error()))
		}
		return
	}
	if err := s.idem.CompleteIdempotent(ctx, key, status, rw.Header().Get("Content-Type"), rw.body.Bytes()); err != nil {
		s.log.WarnContext(ctx, "idempotência: resposta não guardada", slog.String("error", err.Error()))
	}
}

// replayIdempotent devolve a resposta guardada. O SSE é devolvido inteiro de
// uma vez: o cliente lê os eventos e chega ao resultado.
func replayIdempotent(w http.ResponseWriter, rec *ports.IdempotentRecord) {
	if rec.ContentType != "" {
		w.Header().Set("Content-Type", rec.ContentType)
	}
	w.Header().Set("Idempotent-Replayed", "true")
	w.WriteHeader(rec.Status)
	_, _ = w.Write(rec.Body)
}

// idemRecorder repassa a resposta ao cliente e guarda uma cópia. Unwrap deixa
// o http.ResponseController do SSE fazer flush no writer de verdade.
type idemRecorder struct {
	http.ResponseWriter
	status   int
	body     bytes.Buffer
	overflow bool
}

func (rw *idemRecorder) WriteHeader(status int) {
	if rw.status == 0 {
		rw.status = status
	}
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *idemRecorder) Write(b []byte) (int, error) {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	if !rw.overflow {
		if rw.body.Len()+len(b) > idemMaxBody {
			rw.overflow = true
			rw.body.Reset()
		} else {
			rw.body.Write(b)
		}
	}
	// Erro de escrita (cliente caiu) não para a gravação: a resposta fica
	// guardada para a repetição.
	return rw.ResponseWriter.Write(b)
}

func (rw *idemRecorder) Unwrap() http.ResponseWriter { return rw.ResponseWriter }
