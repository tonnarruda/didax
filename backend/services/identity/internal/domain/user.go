// Package domain contém as regras do identity-service (SPEC-002 §6): usuário,
// nome de usuário, senha, vínculo com escola, convite, sessão e bloqueio por
// tentativas. Não conhece banco nem HTTP.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites de FR-07..FR-09.
const (
	MaxEmailLength    = 254
	MinNameLength     = 2
	MaxNameLength     = 120
	MinPasswordLength = 8
	MaxPasswordBytes  = 72 // limite do bcrypt
)

// User é um usuário de id_users.
type User struct {
	ID                string
	Name              string
	Email             string
	Username          string
	PasswordHash      string // vazio até a pessoa definir a senha (convite)
	IsPlatformAdmin   bool
	IsActive          bool
	FailedLogins      int
	LockedUntil       time.Time
	PasswordChangedAt time.Time
	LastLoginAt       time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// HasPassword diz se a pessoa já definiu a senha.
func (u User) HasPassword() bool { return u.PasswordHash != "" }

// NormalizeEmail valida e normaliza o e-mail (FR-07): sem espaços nas pontas,
// minúsculo, um único @ com algo dos dois lados e ponto no domínio.
func NormalizeEmail(raw string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case e == "":
		return "", errs.NewInvalid("email", errs.ReasonRequired)
	case len(e) > MaxEmailLength:
		return "", errs.NewInvalid("email", errs.ReasonTooLong)
	}
	local, domain, ok := strings.Cut(e, "@")
	if !ok || local == "" || domain == "" || strings.Contains(domain, "@") ||
		!strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") ||
		strings.ContainsAny(e, " \t\r\n") {
		return "", errs.NewInvalid("email", errs.ReasonInvalid)
	}
	return e, nil
}

// NormalizeName valida e normaliza o nome (FR-08): sem espaços nas pontas e
// espaços internos reduzidos a um.
func NormalizeName(raw string) (string, error) {
	n := strings.Join(strings.Fields(raw), " ")
	switch count := utf8.RuneCountInString(n); {
	case count == 0:
		return "", errs.NewInvalid("name", errs.ReasonRequired)
	case count < MinNameLength:
		return "", errs.NewInvalid("name", "too_short")
	case count > MaxNameLength:
		return "", errs.NewInvalid("name", errs.ReasonTooLong)
	}
	return n, nil
}

// ValidatePassword aplica a política de senha (FR-09): 8 a 72 bytes, não pode
// ser só espaço nem igual ao e-mail ou ao nome de usuário. field é o nome do
// campo no erro ("password" ou "newPassword").
func ValidatePassword(field, password, email, username string) error {
	switch {
	case password == "":
		return errs.NewInvalid(field, errs.ReasonRequired)
	case utf8.RuneCountInString(password) < MinPasswordLength:
		return errs.NewInvalid(field, "too_short")
	case len(password) > MaxPasswordBytes:
		return errs.NewInvalid(field, errs.ReasonTooLong)
	case strings.TrimSpace(password) == "":
		return errs.NewInvalid(field, errs.ReasonInvalid)
	}
	p := strings.ToLower(password)
	if (email != "" && p == strings.ToLower(email)) || (username != "" && p == strings.ToLower(username)) {
		return errs.NewInvalid(field, "same_as_login")
	}
	return nil
}

// LoginKind diz se o login informado é um e-mail ou um nome de usuário (FR-11):
// com @ é e-mail; sem @, nome de usuário. Os dois espaços nunca colidem porque o
// nome de usuário não tem @ (FR-29).
type LoginKind int

// Tipos de login.
const (
	LoginByUsername LoginKind = iota
	LoginByEmail
)

// ParseLogin normaliza o login (sem espaços nas pontas, minúsculo) e diz o tipo.
// Login vazio devolve ok falso.
func ParseLogin(raw string) (login string, kind LoginKind, ok bool) {
	login = strings.ToLower(strings.TrimSpace(raw))
	if login == "" {
		return "", LoginByUsername, false
	}
	if strings.Contains(login, "@") {
		return login, LoginByEmail, true
	}
	return login, LoginByUsername, true
}

// MaskEmail mascara o e-mail para log (BR-34): "tonarruda@educbank.com.br" →
// "t***@educbank.com.br". Texto sem @ vira "***".
func MaskEmail(email string) string {
	local, domain, ok := strings.Cut(strings.TrimSpace(email), "@")
	if !ok || local == "" || domain == "" {
		return "***"
	}
	r, _ := utf8.DecodeRuneInString(local)
	return string(r) + "***@" + domain
}
