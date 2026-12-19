// Package identity descreve usuários da escola e a equipe Didax.
package identity

import (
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
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

// User é uma pessoa da escola.
type User struct {
	ID           string
	TenantID     string
	Email        string
	Name         string
	Role         Role
	PasswordHash string
	Status       Status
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

// Active diz se o operador pode entrar.
func (o Operator) Active() bool {
	return o.Status == StatusActive
}
