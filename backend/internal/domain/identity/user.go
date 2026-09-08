// Package identity descreve o diretório de usuários da escola — a fonte do
// papel, tenant e turmas. O browser não escolhe esses valores.
package identity

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// User é um registro do diretório da escola.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	Role         lessonplan.Role
	TenantID     string
	ClassIDs     []string
	CreatedAt    time.Time
}

// Validate verifica se o registro está completo.
func (u User) Validate() error {
	if strings.TrimSpace(u.ID) == "" {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "id", Reason: "required"})
	}
	if NormalizeEmail(u.Email) == "" {
		return lessonplan.Invalid("usuário inválido", lessonplan.FieldError{Field: "email", Reason: "required"})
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
	return nil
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
