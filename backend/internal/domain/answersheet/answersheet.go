// Package answersheet contém a folha de respostas com QR Code (SPEC-021):
// quais questões a folha imprimiu, o token do QR e a geometria do layout.
package answersheet

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// QRPrefix é a versão do conteúdo do QR: "DX1.<token>".
const QRPrefix = "DX1."

// Limites da folha (SC-04): as questões que cabem no layout padrão (v2,
// 3 colunas de 30) e as alternativas por questão.
const (
	MaxItems   = 90
	MaxChoices = 5
)

// Item é uma questão impressa na folha: o índice na prova, o tipo e quantas
// bolhas ela tem.
type Item struct {
	ItemIndex int
	Type      question.Type
	Choices   int
}

// Sheet é a folha de um aluno numa avaliação (SC-02).
type Sheet struct {
	ID, TenantID, OwnerID  string
	AssessmentID, ClassID  string
	StudentID, StudentName string
	// Nonce entra no token; trocar o nonce invalida as folhas impressas.
	Nonce     string
	TokenHash string
	Layout    string
	Items     []Item
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ItemsFor devolve as questões objetivas da prova na ordem, como a folha as
// imprime. Discursivas ficam de fora (SC-04).
func ItemsFor(asm *assessment.Assessment) ([]Item, error) {
	var out []Item
	for i, it := range asm.Items {
		switch it.Type {
		case question.TypeMCQ:
			if len(it.Choices) > MaxChoices {
				return nil, lessonplan.Invalid(fmt.Sprintf("a questão %d tem %d alternativas; a folha de respostas aceita até %d", i+1, len(it.Choices), MaxChoices),
					lessonplan.FieldError{Field: fmt.Sprintf("items.%d.choices", i), Reason: "too_many_for_sheet"})
			}
			out = append(out, Item{ItemIndex: i, Type: it.Type, Choices: len(it.Choices)})
		case question.TypeTrueFalse:
			out = append(out, Item{ItemIndex: i, Type: it.Type, Choices: 2})
		}
	}
	if len(out) == 0 {
		return nil, lessonplan.Invalid("a prova não tem questões objetivas para a folha de respostas",
			lessonplan.FieldError{Field: "items", Reason: "no_objective_items"})
	}
	if len(out) > MaxItems {
		return nil, lessonplan.Invalid(fmt.Sprintf("a prova tem %d questões objetivas; a folha de respostas aceita até %d", len(out), MaxItems),
			lessonplan.FieldError{Field: "items", Reason: "too_many_for_sheet"})
	}
	return out, nil
}

// OpenItems devolve os números (1…) das discursivas, para o rodapé da folha.
func OpenItems(asm *assessment.Assessment) []int {
	var out []int
	for i, it := range asm.Items {
		if it.Type != question.TypeMCQ && it.Type != question.TypeTrueFalse {
			out = append(out, i+1)
		}
	}
	return out
}

// SameItems diz se a folha ainda corresponde à prova (SC-05).
func SameItems(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Token deriva o token do QR: HMAC-SHA256(chave, id|nonce), 128 bits em
// base64url. Imprevisível sem a chave e reprodutível para reimprimir (SC-03).
func Token(key []byte, sheetID, nonce string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("didax-sheet|" + sheetID + "|" + nonce))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:16])
}

// HashToken é o que o banco guarda do token.
func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// QRText é o conteúdo do QR impresso.
func QRText(token string) string { return QRPrefix + token }

// ParseQR extrai o token do QR lido. Versão desconhecida ou formato errado
// volta falso.
func ParseQR(text string) (string, bool) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, QRPrefix) {
		return "", false
	}
	tok := strings.TrimPrefix(text, QRPrefix)
	b, err := base64.RawURLEncoding.DecodeString(tok)
	if err != nil || len(b) != 16 {
		return "", false
	}
	return tok, true
}
