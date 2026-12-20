package sys

import "github.com/google/uuid"

// NewID gera um identificador UUID v4 no formato canônico.
func NewID() string {
	return uuid.NewString()
}

// ValidID diz se o valor é um UUID.
func ValidID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}
