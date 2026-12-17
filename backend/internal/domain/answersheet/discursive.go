package answersheet

import (
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
)

// Página de respostas discursivas do caderno (PRD correcao-unificada, D3):
// as mesmas marcas de canto e o mesmo QR da folha v2, com o token da folha do
// aluno e o número da página ("DX1.<token>.D1"). Cada discursiva tem um quadro
// numerado; a página é alinhada pelas marcas e o quadro é recortado para a IA
// transcrever a letra do aluno.

// DiscPerPage é quantas discursivas cabem numa página (quadro grande o
// bastante para a letra de uma criança).
const DiscPerPage = 3

// Geometria da página de discursivas, em mm.
const (
	discBoxX     = 18.0
	discBoxW     = 174.0
	discFirstTop = 64.0  // topo do 1º quadro
	discBottom   = 272.0 // base do último quadro
	discGap      = 6.0   // espaço entre quadros
	discTitleH   = 9.0   // faixa do número e do enunciado dentro do quadro
)

// DiscBox é o quadro de uma discursiva na página.
type DiscBox struct {
	ItemIndex int
	// X, Y, W, H: o quadro inteiro, com a faixa do título.
	X, Y, W, H float64
}

// WriteArea é a parte do quadro onde o aluno escreve (sem a faixa do título):
// é o recorte enviado à IA.
func (b DiscBox) WriteArea() (x, y, w, h float64) {
	return b.X + 1, b.Y + discTitleH, b.W - 2, b.H - discTitleH - 1
}

// DiscursivePages divide as discursivas da prova em páginas de até
// DiscPerPage, na ordem da prova. Prova sem discursiva: nil.
func DiscursivePages(asm *assessment.Assessment) [][]int {
	var open []int
	for i, it := range asm.Items {
		if it.Type == question.TypeOpen {
			open = append(open, i)
		}
	}
	var pages [][]int
	for len(open) > 0 {
		n := min(DiscPerPage, len(open))
		pages = append(pages, open[:n])
		open = open[n:]
	}
	return pages
}

// DiscBoxes devolve os quadros de uma página com as discursivas dadas: a
// altura disponível dividida em partes iguais (até DiscPerPage).
func DiscBoxes(items []int) []DiscBox {
	slots := DiscPerPage
	h := (discBottom - discFirstTop - float64(slots-1)*discGap) / float64(slots)
	out := make([]DiscBox, 0, len(items))
	for i, idx := range items {
		out = append(out, DiscBox{ItemIndex: idx, X: discBoxX, Y: discFirstTop + float64(i)*(h+discGap), W: discBoxW, H: h})
	}
	return out
}

// DiscTemplate é a geometria que o leitor usa para alinhar a página: as
// marcas e o QR da v2, sem bolhas.
func DiscTemplate() omr.Template {
	return omr.Template{
		Width: PageW, Height: PageH, Markers: MarkerCenters, MarkerSize: MarkerSize,
		QRCenter: omr.Point{X: V2.QRX + V2.QRSize/2, Y: V2.QRY + V2.QRSize/2}, QRSize: V2.QRSize,
	}
}

// PageQRText é o conteúdo do QR da página de discursivas n (1…).
func PageQRText(token string, page int) string {
	return QRPrefix + token + ".D" + strconv.Itoa(page)
}

// ParsePageQR lê o QR de qualquer página do caderno: page 0 é a folha de
// bolhas; 1… é a página de discursivas.
func ParsePageQR(text string) (token string, page int, ok bool) {
	text = strings.TrimSpace(text)
	if i := strings.LastIndex(text, ".D"); i > len(QRPrefix) {
		n, err := strconv.Atoi(text[i+2:])
		if err != nil || n < 1 {
			return "", 0, false
		}
		tok, ok := ParseQR(text[:i])
		return tok, n, ok
	}
	tok, ok := ParseQR(text)
	return tok, 0, ok
}
