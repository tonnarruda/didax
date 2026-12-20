// Package identity descreve usuários da escola e a equipe Didax.
package identity

import (
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Role é o papel dentro da escola.
type Role string

const (
	RoleProfessor   Role = "professor"
	RoleCoordinator Role = "coordenador"
	RoleDirector    Role = "diretor"
	RoleAdmin       Role = "administrador"
	RoleStudent     Role = "aluno"
	RoleGuardian    Role = "responsavel"
)

// Status é a situação da conta.
type Status string

const (
	StatusPending  Status = "pending"
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

// Limites da senha nova.
const (
	MinPasswordRunes = 8
	MaxPasswordBytes = 72
)

// InviteTTLDefault é a validade padrão de um convite.
const InviteTTLDefault = 14 * 24 * time.Hour

// User é uma pessoa da escola.
type User struct {
	ID           string
	TenantID     string
	Email        string
	Username     string
	Name         string
	Role         Role
	PasswordHash string
	Status       Status
}

// Invite é o convite de uso único para definir a senha. Só o hash do token é guardado.
type Invite struct {
	TokenHash string
	UserID    string
	TenantID  string
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
}

// Operator é alguém da equipe Didax no admin de suporte.
type Operator struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
	Status       Status
}

// Valid diz se o papel é conhecido.
func (r Role) Valid() bool {
	switch r {
	case RoleProfessor, RoleCoordinator, RoleDirector, RoleAdmin, RoleStudent, RoleGuardian:
		return true
	default:
		return false
	}
}

// HashPassword gera o hash da senha.
func HashPassword(password string) (string, error) {
	sum, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(sum), nil
}

// CheckPassword confere a senha com o hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// BelongsTo diz se o usuário ativo é da escola.
func (u User) BelongsTo(tenantID string) bool {
	return u.Status == StatusActive && u.TenantID == tenantID && tenantID != ""
}

// Login devolve o identificador de acesso: e-mail quando houver, senão o usuário.
func (u User) Login() string {
	if email := NormalizeEmail(u.Email); email != "" {
		return email
	}
	return NormalizeUsername(u.Username)
}

// Usable indica se o convite ainda pode ser usado em now.
func (i Invite) Usable(now time.Time) bool {
	return i.UsedAt == nil && i.RevokedAt == nil && i.ExpiresAt.After(now)
}

// ValidatePassword aplica a política de senha nova.
func ValidatePassword(password string) error {
	if strings.TrimSpace(password) == "" {
		return errPassword("senha é obrigatória")
	}
	if utf8.RuneCountInString(password) < MinPasswordRunes {
		return errPassword("a senha precisa ter pelo menos 8 caracteres")
	}
	if len(password) > MaxPasswordBytes {
		return errPassword("senha muito longa")
	}
	return nil
}

// NormalizeEmail normaliza e-mail para busca e unicidade.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeUsername normaliza o usuário para busca e unicidade.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// IsEmailLogin indica se o identificador de login é um e-mail.
func IsEmailLogin(login string) bool {
	return strings.Contains(login, "@")
}

type passwordError string

func (e passwordError) Error() string { return string(e) }

func errPassword(message string) error { return passwordError(message) }

// Active diz se o operador pode entrar.
func (o Operator) Active() bool {
	return o.Status == StatusActive
}
