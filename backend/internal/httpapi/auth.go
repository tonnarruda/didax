// Package httpapi expõe o módulo Plano de Aula por HTTP.
package httpapi

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Authenticator extrai o ator autenticado da requisição.
type Authenticator interface {
	Actor(r *http.Request) (lessonplan.Actor, error)
}

// userAccessDenylist também conhece o corte por usuário (desativação pelo
// backoffice). O serviço de identidade implementa; fakes antigos não.
type userAccessDenylist interface {
	IsRevokedFor(ctx context.Context, jti, userID string, issuedAt time.Time) (bool, error)
}

// AccessDenylist consulta jti revogados no logout.
type AccessDenylist interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

// ---------------------------------------------------------------- JWT EdDSA --

// JWTAuth verifica um JWT assinado em EdDSA.
//
// Só EdDSA é aceito (elimina alg: none). exp, iss, aud, jti e iat são
// obrigatórios — token sem expiração é recusado.
type JWTAuth struct {
	pub      ed25519.PublicKey
	issuer   string
	audience string
	clock    sys.Clock
	revoked  AccessDenylist
}

// NewJWTAuth cria o verificador EdDSA.
// sessionCheckTimeout limita a consulta ao banco na verificação de sessão.
const sessionCheckTimeout = 5 * time.Second

func NewJWTAuth(pub ed25519.PublicKey, issuer, audience string, clock sys.Clock, revoked AccessDenylist) *JWTAuth {
	if clock == nil {
		clock = sys.NewClock()
	}
	return &JWTAuth{pub: pub, issuer: issuer, audience: audience, clock: clock, revoked: revoked}
}

// Actor verifica o token do cabeçalho Authorization e devolve o ator.
func (a *JWTAuth) Actor(r *http.Request) (lessonplan.Actor, error) {
	raw := bearerToken(r)
	if raw == "" {
		return lessonplan.Actor{}, errUnauthenticated("credencial ausente")
	}

	claims, err := edjwt.Verify(a.pub, raw, edjwt.Expected{
		Issuer: a.issuer, Audience: a.audience, Now: a.clock.Now(),
	})
	if err != nil {
		return lessonplan.Actor{}, errUnauthenticated(err.Error())
	}

	if a.revoked != nil {
		var revoked bool
		var revErr error
		// Prazo curto: com o banco fora, a requisição falha em segundos em vez
		// de esperar o tempo de seleção de servidor do driver (~30 s).
		ctx, cancel := context.WithTimeout(r.Context(), sessionCheckTimeout)
		defer cancel()
		if full, ok := a.revoked.(userAccessDenylist); ok {
			revoked, revErr = full.IsRevokedFor(ctx, claims.JTI, claims.Sub, time.Unix(claims.Iat, 0))
		} else {
			revoked, revErr = a.revoked.IsRevoked(ctx, claims.JTI)
		}
		if revErr != nil {
			// Falha do banco não é sessão inválida: 503, e o usuário continua
			// logado (antes, 401 deslogava todo mundo numa instabilidade).
			return lessonplan.Actor{}, errUnavailable("não foi possível verificar a sessão agora; tente de novo em instantes")
		}
		if revoked {
			return lessonplan.Actor{}, errUnauthenticated("sessão encerrada")
		}
	}

	actor := lessonplan.Actor{
		UserID:     claims.Sub,
		Name:       claims.Name,
		Role:       lessonplan.Role(claims.Role),
		TenantID:   claims.Tenant,
		ClassIDs:   claims.Classes,
		OperatorID: claims.Act,
	}
	if err := actor.Validate(); err != nil {
		return lessonplan.Actor{}, errUnauthenticated("claims incompletas no token")
	}
	return actor, nil
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(h[len(prefix):])
}

// ------------------------------------------------------------------ modo dev --

// DevAuth lê o ator de cabeçalhos, para desenvolvimento local e testes de
// contrato. Nunca deve ser usado em produção — não há verificação alguma.
type DevAuth struct{}

// NewDevAuth cria o autenticador de desenvolvimento.
func NewDevAuth() *DevAuth { return &DevAuth{} }

// Cabeçalhos aceitos em AUTH_MODE=dev.
const (
	HeaderUser    = "X-Didax-User"
	HeaderName    = "X-Didax-Name"
	HeaderRole    = "X-Didax-Role"
	HeaderTenant  = "X-Didax-Tenant"
	HeaderClasses = "X-Didax-Classes"
)

// Actor monta o ator a partir dos cabeçalhos.
func (DevAuth) Actor(r *http.Request) (lessonplan.Actor, error) {
	role := r.Header.Get(HeaderRole)
	if role == "" {
		role = string(lessonplan.RoleProfessor)
	}
	actor := lessonplan.Actor{
		UserID:   r.Header.Get(HeaderUser),
		Name:     r.Header.Get(HeaderName),
		Role:     lessonplan.Role(role),
		TenantID: r.Header.Get(HeaderTenant),
		ClassIDs: splitList(r.Header.Get(HeaderClasses)),
	}
	if err := actor.Validate(); err != nil {
		return lessonplan.Actor{}, errUnauthenticated(
			"cabeçalhos de desenvolvimento incompletos: informe " +
				HeaderUser + ", " + HeaderTenant + " e " + HeaderRole)
	}
	return actor, nil
}

func splitList(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ------------------------------------------------------------- middleware ----

type actorCtxKey struct{}

// authenticate resolve o ator e o coloca no contexto, respondendo 401 quando não
// há credencial válida.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, err := s.resolveActor(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), actorCtxKey{}, actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// resolveActor autentica a requisição e completa o ator com as turmas do
// aluno e o recorte da coordenação. É o que authenticate faz antes de chamar
// a rota; as rotas públicas com credencial opcional (quiz ao vivo) o chamam
// direto.
func (s *Server) resolveActor(r *http.Request) (lessonplan.Actor, error) {
	actor, err := s.auth.Actor(r)
	if err != nil {
		return lessonplan.Actor{}, err
	}
	if actor.OperatorID != "" {
		if err := s.checkOperatorAs(r, actor); err != nil {
			return lessonplan.Actor{}, err
		}
	}
	// As turmas do aluno vêm da matrícula atual, não do token: o token
	// carregava as turmas do diretório estático, e plano e home divergiam
	// (plano aparecia na home e dava 404 ao abrir). Fonte única (A1).
	if lessonplan.IsStudent(actor) && s.classes != nil {
		enrolled, err := s.classes.EnrolledClassIDs(r.Context(), actor.TenantID, actor.UserID)
		if err != nil {
			return lessonplan.Actor{}, err
		}
		actor.ClassIDs = enrolled
	}
	// As turmas do professor vêm do vínculo na turma (SPEC-025 TU-07): a
	// escola monta a turma, e o token pode estar velho.
	if actor.Role == lessonplan.RoleProfessor && s.classes != nil {
		ids, err := s.classes.TeacherClassIDs(r.Context(), actor.TenantID, actor.UserID)
		if err != nil {
			return lessonplan.Actor{}, err
		}
		actor.ClassIDs = ids
	}
	// Recorte da coordenação (F1-01b, D3): as turmas atribuídas a ela e os
	// professores delas. Sem turma atribuída, a escola toda.
	if actor.Role == lessonplan.RoleCoordinator && s.classes != nil {
		scope, err := s.classes.CoordinatorScope(r.Context(), actor.TenantID, actor.UserID)
		if err != nil {
			return lessonplan.Actor{}, err
		}
		actor.Scope = scope
	}
	noteTenant(r.Context(), actor.TenantID)
	return actor, nil
}

// actorFrom recupera o ator do contexto. Só é chamado depois de authenticate.
func actorFrom(ctx context.Context) lessonplan.Actor {
	if a, ok := ctx.Value(actorCtxKey{}).(lessonplan.Actor); ok {
		return a
	}
	return lessonplan.Actor{}
}
