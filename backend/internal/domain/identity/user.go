// Package identity descreve o diretório de usuários da escola — a fonte do
// papel, tenant e turmas. O browser não escolhe esses valores.
package identity

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status é o estado de acesso do usuário (US-03).
type Status string

const (
	// StatusPending é o usuário importado que ainda não definiu a senha.
	StatusPending Status = "pending"
	// StatusActive é o usuário que pode entrar.
	StatusActive Status = "active"
	// StatusDisabled é o usuário bloqueado pelo operador.
	StatusDisabled Status = "disabled"
)

// Effective trata o status vazio (registros anteriores à SPEC-015) como ativo.
func (s Status) Effective() Status {
	if s == "" {
		return StatusActive
	}
	return s
}

// Valid indica se o status é conhecido. Vazio é aceito (legado).
func (s Status) Valid() bool {
	switch s.Effective() {
	case StatusPending, StatusActive, StatusDisabled:
		return true
	}
	return false
}

// User é um registro do diretório da escola.
type User struct {
	ID           string
	Email        string
	Username     string
	PasswordHash string
	Name         string
	Role         lessonplan.Role
	TenantID     string
	ClassIDs     []string
	Status       Status
	CreatedAt    time.Time
	// LastLoginAt é o último login ou renovação de sessão (BO-15).
	LastLoginAt *time.Time
	// Reach é o que o coordenador vê (D7 da SPEC-025): a escola inteira ou
	// só as turmas que coordena. Só vale para o papel coordenador.
	Reach Reach
}

// Reach é o alcance de visão do coordenador. É uma escolha explícita: ter ou
// não turmas atribuídas não muda o que ele vê (D7 da SPEC-025).
type Reach string

const (
	// ReachSchool vê a escola inteira. É o padrão (valor vazio incluído).
	ReachSchool Reach = "school"
	// ReachClasses vê só as turmas que coordena e os professores delas.
	ReachClasses Reach = "classes"
)

// Effective trata o vazio (registro anterior ao campo) como escola inteira.
func (r Reach) Effective() Reach {
	if r == ReachClasses {
		return ReachClasses
	}
	return ReachSchool
}

// Valid diz se o valor é um alcance conhecido.
func (r Reach) Valid() bool {
	return r == ReachSchool || r == ReachClasses
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,63}$`)

// Validate verifica se o registro está completo (US-01, US-02).
func (u User) Validate() error {
	if strings.TrimSpace(u.ID) == "" {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "id", Reason: "required"})
	}
	email := NormalizeEmail(u.Email)
	username := NormalizeUsername(u.Username)
	if email == "" && username == "" {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "email", Reason: "required"})
	}
	if email != "" && !strings.Contains(email, "@") {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "email", Reason: "invalid"})
	}
	if username != "" && !ValidUsername(username) {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "username", Reason: "invalid"})
	}
	if strings.TrimSpace(u.Name) == "" {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if strings.TrimSpace(u.TenantID) == "" {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "tenant", Reason: "required"})
	}
	if !u.Role.Valid() {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "role", Reason: "invalid"})
	}
	if !u.Status.Valid() {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	return nil
}

// CanLogin indica se o usuário pode entrar e renovar sessão (US-04).
func (u User) CanLogin() bool {
	return u.Status.Effective() == StatusActive
}

// Login devolve o identificador de acesso: e-mail quando houver, senão o usuário.
func (u User) Login() string {
	if e := NormalizeEmail(u.Email); e != "" {
		return e
	}
	return NormalizeUsername(u.Username)
}

// Actor projeta o usuário no ator de autorização.
func (u User) Actor() lessonplan.Actor {
	return lessonplan.Actor{
		UserID:   u.ID,
		Name:     u.Name,
		Role:     u.Role,
		TenantID: u.TenantID,
		ClassIDs: append([]string(nil), u.ClassIDs...),
	}
}

// Public devolve uma cópia sem o hash da senha.
func (u User) Public() User {
	u.PasswordHash = ""
	return u
}

// NormalizeEmail normaliza e-mail para busca e unicidade.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeUsername normaliza o usuário para busca e unicidade.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// ValidUsername confere o formato do usuário: sem "@", 3–64 caracteres (US-02).
func ValidUsername(username string) bool {
	return usernamePattern.MatchString(username)
}

// IsEmailLogin indica se o identificador de login é um e-mail (LG-02).
func IsEmailLogin(login string) bool {
	return strings.Contains(login, "@")
}

// Limites da política de senha (US-07).
const (
	MinPasswordRunes = 8
	MaxPasswordBytes = 72
)

// ValidatePassword aplica a política de senha (US-07).
func ValidatePassword(password string) error {
	if strings.TrimSpace(password) == "" {
		return lessonplan.Invalid("senha é obrigatória", lessonplan.FieldError{Field: "password", Reason: "required"})
	}
	if utf8.RuneCountInString(password) < MinPasswordRunes {
		return lessonplan.Invalid("a senha precisa ter pelo menos 8 caracteres",
			lessonplan.FieldError{Field: "password", Reason: "too_short"})
	}
	if len(password) > MaxPasswordBytes {
		return lessonplan.Invalid("senha muito longa",
			lessonplan.FieldError{Field: "password", Reason: "too_long"})
	}
	return nil
}
