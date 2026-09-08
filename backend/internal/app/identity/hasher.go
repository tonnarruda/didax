package identity

import (
	"golang.org/x/crypto/bcrypt"
)

// MinCost é o custo bcrypt para testes.
const MinCost = bcrypt.MinCost

// Hasher deriva e compara senhas com bcrypt.
type Hasher struct {
	cost int
}

// NewHasher cria o hasher. cost <= 0 usa o padrão do bcrypt.
func NewHasher(cost int) *Hasher {
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}
	return &Hasher{cost: cost}
}

// Hash deriva o hash da senha.
func (h *Hasher) Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Match compara senha e hash sem vazar qual dos dois falhou.
func (h *Hasher) Match(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
