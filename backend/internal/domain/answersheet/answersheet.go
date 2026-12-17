// Package answersheet contém a folha de respostas com QR Code (SPEC-021):
// quais questões a folha imprimiu, o token do QR e a geometria do layout.
package answersheet

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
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
//
// Discursiva com linha de nota (Área do professor, layout v3): Type open,
// Choices = bolhas inteiras (0 até a parte inteira da nota máxima) e Points =
// nota máxima. A bolha "+½" é sempre impressa ao lado. Objetiva: Points 0.
type Item struct {
	ItemIndex int
	Type      question.Type
	Choices   int
	Points    float64
}

// GradeRow diz se a questão é uma linha de nota do professor.
func (it Item) GradeRow() bool { return it.Type == question.TypeOpen }

// MaxGradeRows é quantas discursivas ganham linha de nota na folha (PRD
// correcao-impressa-sem-ia, pendência 2: 10, duas por linha).
const MaxGradeRows = 10

// MaxGradePoints é a maior nota que a linha comporta (bolhas 0 a 10).
const MaxGradePoints = 10.0

// HalfItemBase separa, no template do leitor, a bolha "+½" de uma linha de
// nota: ela é lida como a questão HalfItemBase + índice, com uma opção só.
const HalfItemBase = 100000

// GradeRowEligible diz se a discursiva cabe numa linha de nota: nota máxima
// positiva, até 10 e múltipla de 0,5 (RN-P2-04). Fora disso a questão fica só
// no rodapé e a nota é dada na revisão ou na tela de correção.
func GradeRowEligible(points float64) bool {
	if points <= 0 || points > MaxGradePoints {
		return false
	}
	twice := points * 2
	return math.Abs(twice-math.Round(twice)) < 1e-9
}

// ObjectiveItems devolve só as questões de bolha do aluno.
func ObjectiveItems(items []Item) []Item {
	var out []Item
	for _, it := range items {
		if !it.GradeRow() {
			out = append(out, it)
		}
	}
	return out
}

// GradeRows devolve só as linhas de nota do professor.
func GradeRows(items []Item) []Item {
	var out []Item
	for _, it := range items {
		if it.GradeRow() {
			out = append(out, it)
		}
	}
	return out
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
	// Items são as bolhas na ordem impressa: com a prova embaralhada
	// (assessment.ShuffleItems), a ordem do aluno, cada linha com o índice
	// original da questão (ItemIndex).
	Items []Item
	// DiscItems são as discursivas na ordem impressa nas páginas de
	// respostas discursivas (índices originais). nil em folha anterior ao
	// embaralhamento (17/12/2026): vale a ordem original (StoredDiscItems).
	DiscItems []int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ItemsFor devolve as bolhas da folha: só as objetivas (PRD
// correcao-unificada, D2 e D3). A discursiva vai para a página de respostas
// discursivas do caderno, lida pela IA; a Área do professor da P2 não é mais
// gerada (DEPRECATED). Prova só discursiva tem folha sem bolha: ela guarda o
// token do QR das páginas de discursivas. Prova sem questão nenhuma dá erro.
func ItemsFor(asm *assessment.Assessment) ([]Item, error) {
	return ItemsForStudent(asm, "")
}

// StudentOrder é a ordem das questões impressa no caderno do aluno: a de
// assessment.ItemOrder (identidade sem embaralhamento ou sem aluno). É o
// ponto único para quem imprime a prova na ordem do aluno.
func StudentOrder(asm *assessment.Assessment, studentID string) []int {
	return asm.ItemOrder(studentID)
}

// ItemsForStudent é ItemsFor na ordem do aluno (prova embaralhada,
// 17/12/2026): as linhas seguem a ordem dele e cada uma guarda o índice
// original da questão, que é o que a correção usa.
func ItemsForStudent(asm *assessment.Assessment, studentID string) ([]Item, error) {
	objective, err := objectiveItemsFor(asm, StudentOrder(asm, studentID))
	if err != nil {
		return nil, err
	}
	if len(objective) == 0 && len(DiscursivePages(asm)) == 0 {
		return nil, lessonplan.Invalid("a prova não tem questões para a folha de respostas",
			lessonplan.FieldError{Field: "items", Reason: "no_objective_items"})
	}
	if objective == nil {
		objective = []Item{}
	}
	return objective, nil
}

// legacyItemsV3 é o que a folha v3 (com Área do professor, P2) imprimia: as
// objetivas e as linhas de nota. Só serve para ler a folha v3 já impressa.
func legacyItemsV3(asm *assessment.Assessment) ([]Item, error) {
	objective, err := objectiveItemsFor(asm, nil)
	if err != nil {
		return nil, err
	}
	var rows []Item
	for i, it := range asm.Items {
		if it.Type == question.TypeOpen && GradeRowEligible(it.Points) && len(rows) < MaxGradeRows {
			rows = append(rows, Item{ItemIndex: i, Type: question.TypeOpen, Choices: int(math.Floor(it.Points)) + 1, Points: it.Points})
		}
	}
	return append(objective, rows...), nil
}

// ObjectiveOnlyItems devolve as questões da folha sem a Área do professor:
// é o que uma folha v2 já gerada imprimiu (RN-P2-08).
func ObjectiveOnlyItems(asm *assessment.Assessment) ([]Item, error) {
	items, err := objectiveItemsFor(asm, nil)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, lessonplan.Invalid("a prova não tem questões objetivas para a folha de respostas",
			lessonplan.FieldError{Field: "items", Reason: "no_objective_items"})
	}
	return items, nil
}

// ExpectedItems é o que a folha de uma versão deveria ter impresso para a
// prova como ela está agora: a v2 só as objetivas, a v3 também as linhas de
// nota. Comparado com o que a folha gravou, diz se a prova mudou (SC-05).
// studentID é o aluno da folha: com a prova embaralhada, a ordem dele. A v3
// é anterior ao embaralhamento e fica na ordem original.
func ExpectedItems(asm *assessment.Assessment, layout, studentID string) ([]Item, error) {
	if layout == LayoutV3 {
		return legacyItemsV3(asm)
	}
	return ItemsForStudent(asm, studentID)
}

// objectiveItemsFor monta as bolhas na ordem dada (índices originais); nil
// é a ordem da prova.
func objectiveItemsFor(asm *assessment.Assessment, order []int) ([]Item, error) {
	if order == nil {
		order = asm.ItemOrder("")
	}
	var out []Item
	for _, i := range order {
		it := asm.Items[i]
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
	if len(out) > MaxItems {
		return nil, lessonplan.Invalid(fmt.Sprintf("a prova tem %d questões objetivas; a folha de respostas aceita até %d", len(out), MaxItems),
			lessonplan.FieldError{Field: "items", Reason: "too_many_for_sheet"})
	}
	return out, nil
}

// OpenItems devolve os números (1…) das discursivas, para o rodapé da folha.
func OpenItems(asm *assessment.Assessment) []int {
	return OpenItemsForStudent(asm, "")
}

// OpenItemsForStudent devolve os números que o aluno vê (1…, na ordem dele)
// das discursivas, em ordem crescente, para o rodapé da folha.
func OpenItemsForStudent(asm *assessment.Assessment, studentID string) []int {
	var out []int
	for pos, i := range StudentOrder(asm, studentID) {
		if it := asm.Items[i]; it.Type != question.TypeMCQ && it.Type != question.TypeTrueFalse {
			out = append(out, pos+1)
		}
	}
	return out
}

// FooterOpenItems devolve os números das discursivas sem linha de nota na
// folha: são as que o rodapé lista (respondidas no caderno, nota à parte).
func FooterOpenItems(asm *assessment.Assessment, items []Item) []int {
	onSheet := map[int]bool{}
	for _, it := range GradeRows(items) {
		onSheet[it.ItemIndex] = true
	}
	var out []int
	for _, n := range OpenItems(asm) {
		if !onSheet[n-1] {
			out = append(out, n)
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
