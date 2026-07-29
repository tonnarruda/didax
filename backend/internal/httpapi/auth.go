package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Authenticator extrai o ator autenticado da requisição.
type Authenticator interface {
	Actor(r *http.Request) (lessonplan.Actor, error)
}

// ---------------------------------------------------------------- JWT HS256 --

// JWTAuth verifica um JWT assinado em HS256.
//
// Verificação escrita à mão (plan.md D8): só precisamos de HS256 com segredo
// compartilhado, e aceitar apenas esse algoritmo elimina de saída a classe de
// falhas de confusão de algoritmo — inclusive o clássico `alg: none`.
type JWTAuth struct {
	secret []byte
	clock  sys.Clock
}

// NewJWTAuth cria o verificador.
func NewJWTAuth(secret string, clock sys.Clock) *JWTAuth {
	if clock == nil {
		clock = sys.NewClock()
	}
	return &JWTAuth{secret: []byte(secret), clock: clock}
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type jwtClaims struct {
	Sub     string   `json:"sub"`
	Name    string   `json:"name"`
	Role    string   `json:"role"`
	Tenant  string   `json:"tenant"`
	Classes []string `json:"classes"`
	Exp     int64    `json:"exp"`
	Nbf     int64    `json:"nbf"`
}

// Actor verifica o token do cabeçalho Authorization e devolve o ator.
func (a *JWTAuth) Actor(r *http.Request) (lessonplan.Actor, error) {
	raw := bearerToken(r)
	if raw == "" {
		return lessonplan.Actor{}, errUnauthenticated("credencial ausente")
	}

	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return lessonplan.Actor{}, errUnauthenticated("token malformado")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return lessonplan.Actor{}, errUnauthenticated("cabeçalho do token malformado")
	}
	var header jwtHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return lessonplan.Actor{}, errUnauthenticated("cabeçalho do token malformado")
	}
	// Só HS256. Qualquer outro valor — inclusive "none" — é recusado.
	if header.Alg != "HS256" {
		return lessonplan.Actor{}, errUnauthenticated("algoritmo não suportado")
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return lessonplan.Actor{}, errUnauthenticated("assinatura malformada")
	}
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return lessonplan.Actor{}, errUnauthenticated("assinatura inválida")
	}

	claimBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return lessonplan.Actor{}, errUnauthenticated("payload do token malformado")
	}
	var claims jwtClaims
	if err := json.Unmarshal(claimBytes, &claims); err != nil {
		return lessonplan.Actor{}, errUnauthenticated("payload do token malformado")
	}

	now := a.clock.Now()
	if claims.Exp > 0 && now.After(time.Unix(claims.Exp, 0)) {
		return lessonplan.Actor{}, errUnauthenticated("token expirado")
	}
	if claims.Nbf > 0 && now.Before(time.Unix(claims.Nbf, 0)) {
		return lessonplan.Actor{}, errUnauthenticated("token ainda não é válido")
	}

	actor := lessonplan.Actor{
		UserID:   claims.Sub,
		Name:     claims.Name,
		Role:     lessonplan.Role(claims.Role),
		TenantID: claims.Tenant,
		ClassIDs: claims.Classes,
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
		actor, err := s.auth.Actor(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), actorCtxKey{}, actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// actorFrom recupera o ator do contexto. Só é chamado depois de authenticate.
func actorFrom(ctx context.Context) lessonplan.Actor {
	if a, ok := ctx.Value(actorCtxKey{}).(lessonplan.Actor); ok {
		return a
	}
	return lessonplan.Actor{}
}
