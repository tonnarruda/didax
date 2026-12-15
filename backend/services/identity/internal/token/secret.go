package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// --- tokens opacos (BR-32) -----------------------------------------------------------

// opaqueBytes é o tamanho dos tokens de sessão e de convite: 256 bits.
const opaqueBytes = 32

// opaqueLength é o tamanho do token em base64url sem padding.
var opaqueLength = b64.EncodedLen(opaqueBytes)

// NewOpaque gera um token aleatório e o hash que vai para o banco. O token em si
// só existe na resposta ao cliente.
func NewOpaque() (raw, hash string, err error) {
	b := make([]byte, opaqueBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = b64.EncodeToString(b)
	return raw, HashOpaque(raw), nil
}

// HashOpaque devolve o SHA-256 em hexadecimal do token.
func HashOpaque(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ValidOpaque diz se raw tem o formato de um token emitido aqui. Recusa lixo
// antes de consultar o banco.
func ValidOpaque(raw string) bool {
	if len(raw) != opaqueLength {
		return false
	}
	_, err := b64.DecodeString(raw)
	return err == nil
}

// --- senhas (FR-09, FR-12) ------------------------------------------------------------

// Hasher deriva e compara senhas com bcrypt.
type Hasher struct {
	cost int

	dummyOnce sync.Once
	dummy     []byte
}

// NewHasher cria o hasher com o custo configurado (BCRYPT_COST).
func NewHasher(cost int) *Hasher { return &Hasher{cost: cost} }

// Hash devolve o hash bcrypt da senha. A política (FR-09) é do domínio.
func (h *Hasher) Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Matches diz se a senha confere com o hash. Hash vazio (usuário sem senha) nunca
// confere, mas a comparação fictícia roda do mesmo jeito (FR-12).
func (h *Hasher) Matches(hash, password string) bool {
	if hash == "" {
		h.CompareDummy(password)
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// CompareDummy gasta o mesmo tempo de uma comparação real, contra um hash que
// nunca confere. Usado quando o login não existe, para o tempo de resposta não
// revelar se a conta existe (FR-12, AC-21).
func (h *Hasher) CompareDummy(password string) {
	h.dummyOnce.Do(func() {
		// Senha aleatória de 32 bytes: ninguém a conhece, então nunca confere.
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		h.dummy, _ = bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(b)[:32]), h.cost)
	})
	_ = bcrypt.CompareHashAndPassword(h.dummy, []byte(password))
}

// Cost devolve o custo de um hash (testes e migração de custo).
func Cost(hash string) (int, error) {
	c, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		return 0, errors.New("token: hash bcrypt inválido")
	}
	return c, nil
}
