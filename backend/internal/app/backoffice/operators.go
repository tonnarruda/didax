package backoffice

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
)

// Constantes do token de operador (SPEC-016 BO-02). A audiência própria faz o
// token do backoffice ser recusado pela API do app, e vice-versa.
const (
	OperatorAudience = "didax-backoffice"
	OperatorRole     = "operador"
	OperatorTenant   = "didax"
	// OperatorTokenTTL é a validade de cada token e, por isso, o tempo de
	// inatividade: a tela renova enquanto o operador usa (BO-02).
	OperatorTokenTTL = 30 * time.Minute
	// OperatorSessionMax é o teto da sessão a partir do login, com ou sem uso.
	OperatorSessionMax = 12 * time.Hour
)

// OperatorAuth emite e verifica o token do operador.
type OperatorAuth struct {
	Signer *appidentity.Signer
	Public ed25519.PublicKey
	Hasher *appidentity.Hasher
}

// OperatorRef identifica quem age, para a auditoria.
type OperatorRef struct {
	ID    string
	Email string
	Name  string
	// Role é o perfil de acesso, lido do cadastro a cada requisição: trocar o
	// perfil vale na hora, sem esperar o token vencer.
	Role operator.Role
}

// Can indica se o operador tem a permissão (DIDAX-BACKOFFICE-001 §3.7).
func (r OperatorRef) Can(p operator.Permission) bool { return r.Role.Can(p) }

type originCtxKey struct{}

// WithOrigin anexa a origem da requisição (IP) para a auditoria (§3.7).
func WithOrigin(ctx context.Context, origin string) context.Context {
	return context.WithValue(ctx, originCtxKey{}, origin)
}

func originFrom(ctx context.Context) string {
	o, _ := ctx.Value(originCtxKey{}).(string)
	return o
}

type operatorCtxKey struct{}

// WithOperator anexa o operador ao contexto: as ações auditadas o registram.
func WithOperator(ctx context.Context, ref OperatorRef) context.Context {
	return context.WithValue(ctx, operatorCtxKey{}, ref)
}

// OperatorFrom devolve o operador do contexto; sem operador, a ação é da CLI.
func OperatorFrom(ctx context.Context) OperatorRef {
	if ref, ok := ctx.Value(operatorCtxKey{}).(OperatorRef); ok {
		return ref
	}
	return OperatorRef{ID: "cli", Email: "cli"}
}

// OperatorSession é o resultado do login do operador.
type OperatorSession struct {
	Token     string
	ExpiresAt time.Time
	Operator  OperatorRef
}

func errOperatorUnauthorized() error {
	return lessonplan.Forbidden("credencial de operador inválida")
}

// IsOperatorUnauthorized indica falha de autenticação do operador.
func IsOperatorUnauthorized(err error) bool {
	return err != nil && lessonplan.CodeOf(err) == lessonplan.CodeForbidden && strings.Contains(err.Error(), "credencial de operador")
}

// CreateOperator cria uma conta de operador com senha aleatória, devolvida uma
// única vez (BO-01). Só a CLI chama.
func (s *Service) CreateOperator(ctx context.Context, email, name string) (*operator.Operator, string, error) {
	return s.CreateOperatorWithRole(ctx, email, name, operator.RoleSuperAdmin)
}

// CreateOperatorWithRole cria o operador com o perfil dado; a senha aleatória
// volta uma única vez.
func (s *Service) CreateOperatorWithRole(ctx context.Context, email, name string, role operator.Role) (*operator.Operator, string, error) {
	if !role.Valid() {
		return nil, "", lessonplan.Invalid("perfil de operador inválido", lessonplan.FieldError{Field: "role", Reason: "invalid"})
	}
	if s.operators == nil || s.auth == nil || s.auth.Hasher == nil {
		return nil, "", lessonplan.Internal("backoffice não configurado", nil)
	}
	var b [18]byte
	if _, err := rand.Read(b[:]); err != nil {
		return nil, "", lessonplan.Internal("falha ao gerar senha", err)
	}
	password := base64.RawURLEncoding.EncodeToString(b[:])
	hash, err := s.auth.Hasher.Hash(password)
	if err != nil {
		return nil, "", lessonplan.Internal("falha ao derivar senha", err)
	}
	o := &operator.Operator{
		ID: s.ids.NewID("opr"), Email: operator.NormalizeEmail(email), Name: strings.TrimSpace(name),
		PasswordHash: hash, Status: operator.StatusActive, Role: role, CreatedAt: s.clock.Now(),
	}
	if err := o.Validate(); err != nil {
		return nil, "", err
	}
	if err := s.operators.InsertOperator(ctx, o); err != nil {
		return nil, "", err
	}
	pub := *o
	pub.PasswordHash = ""
	return &pub, password, nil
}

// SetOperatorStatus desativa ou reativa um operador (CLI).
func (s *Service) SetOperatorStatus(ctx context.Context, email string, status operator.Status) (*operator.Operator, error) {
	o, err := s.operators.FindOperatorByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	o.Status = status
	if err := o.Validate(); err != nil {
		return nil, err
	}
	if err := s.operators.UpdateOperator(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

// OperatorLogin autentica o operador (BO-02). Falha sempre com a mesma resposta.
func (s *Service) OperatorLogin(ctx context.Context, email, password string) (*OperatorSession, error) {
	if s.operators == nil || s.auth == nil || s.auth.Signer == nil {
		return nil, lessonplan.Internal("backoffice não configurado", nil)
	}
	o, err := s.operators.FindOperatorByEmail(ctx, email)
	if err != nil || !o.Active() || !s.auth.Hasher.Match(o.PasswordHash, password) {
		return nil, errOperatorUnauthorized()
	}
	now := s.clock.Now()
	token, _, exp, err := s.auth.Signer.IssueUntil(o.ID, o.Name, OperatorRole, OperatorTenant, now, now.Add(OperatorSessionMax))
	if err != nil {
		return nil, err
	}
	o.LastLoginAt = &now
	_ = s.operators.UpdateOperator(ctx, o)
	ref := OperatorRef{ID: o.ID, Email: o.Email, Name: o.Name, Role: o.EffectiveRole()}
	if err := s.record(WithOperator(ctx, ref), operator.ActionLogin, "", o.Email, ""); err != nil {
		return nil, err
	}
	return &OperatorSession{Token: token, ExpiresAt: exp, Operator: ref}, nil
}

// VerifyOperator valida o token a cada requisição e confere se a conta segue
// ativa (BO-03): desativar o operador corta o acesso na hora.
func (s *Service) VerifyOperator(ctx context.Context, token string) (OperatorRef, string, error) {
	ref, claims, err := s.verifyOperator(ctx, token)
	return ref, claims.JTI, err
}

// RefreshOperator troca um token válido por outro com mais OperatorTokenTTL,
// sem passar de OperatorSessionMax desde o login (BO-02). A tela chama enquanto
// o operador usa; parado, o token vence e a sessão cai.
func (s *Service) RefreshOperator(ctx context.Context, token string) (*OperatorSession, error) {
	ref, claims, err := s.verifyOperator(ctx, token)
	if err != nil {
		return nil, err
	}
	// Token de antes da renovação não tem auth_time: vale a emissão.
	authTime := time.Unix(claims.AuthTime, 0)
	if claims.AuthTime == 0 {
		authTime = time.Unix(claims.Iat, 0)
	}
	notAfter := authTime.Add(OperatorSessionMax)
	if !s.clock.Now().Before(notAfter) {
		return nil, errOperatorUnauthorized()
	}
	next, _, exp, err := s.auth.Signer.IssueUntil(ref.ID, ref.Name, OperatorRole, OperatorTenant, authTime, notAfter)
	if err != nil {
		return nil, err
	}
	return &OperatorSession{Token: next, ExpiresAt: exp, Operator: ref}, nil
}

func (s *Service) verifyOperator(ctx context.Context, token string) (OperatorRef, edjwt.Claims, error) {
	if s.auth == nil || len(s.auth.Public) == 0 {
		return OperatorRef{}, edjwt.Claims{}, errOperatorUnauthorized()
	}
	claims, err := edjwt.Verify(s.auth.Public, token, edjwt.Expected{
		Issuer: s.auth.Signer.Issuer(), Audience: OperatorAudience, Now: s.clock.Now(),
	})
	if err != nil || claims.Role != OperatorRole {
		return OperatorRef{}, edjwt.Claims{}, errOperatorUnauthorized()
	}
	if claims.AuthTime > 0 && !s.clock.Now().Before(time.Unix(claims.AuthTime, 0).Add(OperatorSessionMax)) {
		return OperatorRef{}, edjwt.Claims{}, errOperatorUnauthorized()
	}
	if s.sessions != nil {
		revoked, err := s.sessions.AccessRevoked(ctx, claims.JTI)
		if err != nil {
			// Falha do banco não é credencial inválida (F0-07).
			return OperatorRef{}, edjwt.Claims{}, lessonplan.Internal("não foi possível verificar a sessão do operador", err)
		}
		if revoked {
			return OperatorRef{}, edjwt.Claims{}, errOperatorUnauthorized()
		}
	}
	o, err := s.operators.FindOperatorByID(ctx, claims.Sub)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return OperatorRef{}, edjwt.Claims{}, errOperatorUnauthorized()
	}
	if err != nil {
		return OperatorRef{}, edjwt.Claims{}, lessonplan.Internal("não foi possível verificar o operador", err)
	}
	if !o.Active() {
		return OperatorRef{}, edjwt.Claims{}, errOperatorUnauthorized()
	}
	return OperatorRef{ID: o.ID, Email: o.Email, Name: o.Name, Role: o.EffectiveRole()}, claims, nil
}

// OperatorLogout revoga o token (denylist até a expiração).
func (s *Service) OperatorLogout(ctx context.Context, jti string) error {
	if s.sessions == nil || jti == "" {
		return nil
	}
	return s.sessions.RevokeAccess(ctx, jti, s.clock.Now().Add(OperatorTokenTTL))
}

// record grava a ação no log de auditoria (BO-06). Sem log configurado, não grava.
func (s *Service) record(ctx context.Context, action, schoolID, target, detail string) error {
	return s.recordResult(ctx, action, schoolID, target, detail, operator.ResultSuccess)
}

// RecordSkillLink audita a revisão dos pré-requisitos entre habilidades
// (Radar 2.2), que valem para todas as escolas.
func (s *Service) RecordSkillLink(ctx context.Context, id, detail string) error {
	return s.record(ctx, operator.ActionSkillLink, "", id, detail)
}

func (s *Service) recordResult(ctx context.Context, action, schoolID, target, detail, result string) error {
	if s.audit == nil {
		return nil
	}
	op := OperatorFrom(ctx)
	if err := s.audit.AppendAudit(ctx, operator.AuditEntry{
		ID: s.ids.NewID("aud"), At: s.clock.Now(), OperatorID: op.ID, OperatorEmail: op.Email,
		Action: action, SchoolID: schoolID, Target: target, Detail: detail,
		Origin: originFrom(ctx), Result: result,
	}); err != nil {
		return fmt.Errorf("ação feita, mas a auditoria falhou: %w", err)
	}
	return nil
}
