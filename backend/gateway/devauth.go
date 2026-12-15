package gateway

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/tonnarruda/didax/backend/config"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Cabeçalhos do DevHeaderAuthenticator (BR-09).
const (
	DevUserHeader          = "X-Dev-User-Id"
	DevPlatformAdminHeader = "X-Dev-Platform-Admin"
	DevRoleHeader          = "X-Dev-Role"
	DevSchoolHeader        = "X-Dev-School-Id"
)

var validDevUserID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// DevHeaderAuthenticator confia nos cabeçalhos X-Dev-* sem verificar nada.
// Só para ENV local ou test (BR-10); a SPEC-002 o substitui pelo token do identity.
type DevHeaderAuthenticator struct{}

// NewDevHeaderAuthenticator recusa ambientes fora de local/test. É a segunda
// barreira da BR-10: a primeira é config.Load.
func NewDevHeaderAuthenticator(env string) (*DevHeaderAuthenticator, error) {
	if !config.DevAuthAllowed(env) {
		return nil, fmt.Errorf("gateway: autenticação por cabeçalhos X-Dev-* proibida com ENV=%q (SPEC-001 BR-10)", env)
	}
	return &DevHeaderAuthenticator{}, nil
}

// Authenticate implementa Authenticator.
//
//   - X-Dev-User-Id: obrigatório, até 64 caracteres [A-Za-z0-9._-];
//   - X-Dev-Platform-Admin: "true", "false" ou ausente;
//   - X-Dev-Role e X-Dev-School-Id: juntos ou nenhum; papel conhecido e escola em ObjectID.
//
// Qualquer cabeçalho mal formado é 401: credencial inválida, não dado de negócio.
func (DevHeaderAuthenticator) Authenticate(r *http.Request) (reqctx.RequestContext, error) {
	user := r.Header.Get(DevUserHeader)
	if user == "" {
		return reqctx.RequestContext{}, errs.NewUnauthenticated("")
	}
	if !validDevUserID.MatchString(user) {
		return reqctx.RequestContext{}, errs.NewUnauthenticated(DevUserHeader + " mal formado")
	}

	rc := reqctx.RequestContext{UserID: user}

	switch r.Header.Get(DevPlatformAdminHeader) {
	case "", "false":
	case "true":
		rc.IsPlatformAdmin = true
	default:
		return reqctx.RequestContext{}, errs.NewUnauthenticated(DevPlatformAdminHeader + " deve ser true ou false")
	}

	role := reqctx.Role(r.Header.Get(DevRoleHeader))
	school := r.Header.Get(DevSchoolHeader)
	switch {
	case role == "" && school == "":
	case role == "" || school == "":
		return reqctx.RequestContext{}, errs.NewUnauthenticated(DevRoleHeader + " e " + DevSchoolHeader + " vão juntos")
	case !role.Valid():
		return reqctx.RequestContext{}, errs.NewUnauthenticated(DevRoleHeader + " desconhecido")
	case !sys.IsObjectIDHex(school):
		return reqctx.RequestContext{}, errs.NewUnauthenticated(DevSchoolHeader + " mal formado")
	default:
		rc.Role, rc.ActiveSchoolID = role, school
	}
	return rc, nil
}
