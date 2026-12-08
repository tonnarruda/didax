package answersheet

import "github.com/tonnarruda/didax/backend/internal/pkg/omr"

// Geometria do layout v1, em mm, A4 em pé (SC-04). O gerador de PDF e o
// leitor usam os mesmos números: mudar algo aqui exige um layout novo, senão
// as folhas já impressas deixam de ser lidas.
const (
	PageW, PageH = 210.0, 297.0
	MarkerSize   = 8.0
	QRSize       = 30.0
	QRX, QRY     = 162.0, 22.0
	GridTop      = 62.0
	RowH         = 8.0
	RowsPerCol   = 25
	BubbleR      = 2.5
	BubbleStep   = 7.0
	// BubbleOffset é a distância do início da coluna até o centro da 1ª bolha;
	// o número da questão fica antes.
	BubbleOffset = 12.0
)

// ColumnX é o início de cada coluna de questões.
var ColumnX = [3]float64{22, 81, 140}

// MarkerCenters são os centros das marcas: superior esquerdo, superior
// direito, inferior direito, inferior esquerdo.
var MarkerCenters = [4]omr.Point{{X: 14, Y: 14}, {X: 196, Y: 14}, {X: 196, Y: 283}, {X: 14, Y: 283}}

// Slot é a posição de uma questão na folha.
type Slot struct {
	Col, Row int
	// X é o início da coluna e Y o centro da linha.
	X, Y float64
}

// SlotFor devolve a posição da n-ésima questão impressa (0…).
func SlotFor(n int) Slot {
	col, row := n/RowsPerCol, n%RowsPerCol
	return Slot{Col: col, Row: row, X: ColumnX[col], Y: GridTop + float64(row)*RowH + RowH/2}
}

// BubbleCenter é o centro da bolha da alternativa opt.
func (s Slot) BubbleCenter(opt int) omr.Point {
	return omr.Point{X: s.X + BubbleOffset + float64(opt)*BubbleStep, Y: s.Y}
}

// Template monta a geometria que o leitor usa para as questões da folha.
func Template(items []Item) omr.Template {
	tpl := omr.Template{
		Width: PageW, Height: PageH, Markers: MarkerCenters, MarkerSize: MarkerSize,
		QRCenter: omr.Point{X: QRX + QRSize/2, Y: QRY + QRSize/2}, QRSize: QRSize,
	}
	for n, it := range items {
		slot := SlotFor(n)
		for opt := 0; opt < it.Choices; opt++ {
			tpl.Bubbles = append(tpl.Bubbles, omr.Bubble{Item: it.ItemIndex, Option: opt, Center: slot.BubbleCenter(opt), R: BubbleR})
		}
	}
	return tpl
}
