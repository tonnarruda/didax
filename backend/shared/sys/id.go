package sys

import (
	"fmt"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// IDGen gera identificadores no formato hexadecimal de ObjectID (24 caracteres).
// O formato é o mesmo do _id gravado no Mongo, então um ID gerado aqui sempre
// passa por bson.ObjectIDFromHex.
type IDGen interface {
	NewID() string
}

// ObjectIDGen gera ObjectIDs reais.
type ObjectIDGen struct{}

// NewID devolve um ObjectID novo em hexadecimal.
func (ObjectIDGen) NewID() string {
	return bson.NewObjectID().Hex()
}

// SequenceIDGen é o gerador de teste: devolve 000…001, 000…002, … em ordem,
// todos ObjectIDs válidos. Seguro para uso concorrente.
type SequenceIDGen struct {
	mu   sync.Mutex
	next uint64
}

// NewSequenceIDGen cria um gerador que começa em 1.
func NewSequenceIDGen() *SequenceIDGen {
	return &SequenceIDGen{next: 1}
}

// NewID devolve o próximo ID da sequência.
func (g *SequenceIDGen) NewID() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	id := fmt.Sprintf("%024x", g.next)
	g.next++
	return id
}

// IsObjectIDHex diz se s é um ObjectID em hexadecimal válido. Usado para
// rejeitar com 422 um ID mal formado antes de consultar o banco.
func IsObjectIDHex(s string) bool {
	_, err := bson.ObjectIDFromHex(s)
	return err == nil
}
