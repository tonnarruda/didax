package answersheet

import "github.com/tonnarruda/didax/backend/internal/pkg/omr"

// Geometria da folha, em mm, A4 em pé (SC-04). O gerador de PDF e o leitor
// usam os mesmos números. Mudar um número faz as folhas já impressas deixarem
// de ser lidas: para mudar o desenho, crie uma versão nova.

// Página e marcas de referência: iguais em todas as versões.
const (
	PageW, PageH = 210.0, 297.0
	MarkerSize   = 8.0
)

// MarkerCenters são os centros das marcas: superior esquerdo, superior
// direito, inferior direito, inferior esquerdo.
var MarkerCenters = [4]omr.Point{{X: 14, Y: 14}, {X: 196, Y: 14}, {X: 196, Y: 283}, {X: 14, Y: 283}}

// Layout é uma versão do desenho da folha.
type Layout struct {
	Name string
	// QR: canto superior esquerdo e lado.
	QRX, QRY, QRSize float64
	// Colunas de questões: início de cada uma e largura.
	ColumnX [3]float64
	ColumnW float64
	// FirstRowY é o centro da 1ª linha; RowH a altura de cada linha.
	FirstRowY, RowH float64
	RowsPerCol      int
	// Bolhas: raio, distância entre centros e distância do início da coluna
	// ao centro da 1ª bolha (o número da questão fica antes).
	BubbleR, BubbleStep, BubbleOffset float64
	// GridTop é o topo da moldura das colunas.
	GridTop float64
}

// LayoutV2 é a única versão (08/12/2026): QR no canto superior esquerdo,
// cabeçalho com escola, aluno, turma e ano, 3 colunas com moldura e letras no
// topo, até 30 questões por coluna. A v1 (QR à direita, 25 linhas) saiu: folha
// v1 impressa é recusada e baixar de novo gera a v2.
const LayoutV2 = "v2"

// DefaultLayout é a versão usada nas folhas.
const DefaultLayout = LayoutV2

// V2 é a geometria da folha.
var V2 = Layout{
	Name: LayoutV2, QRX: 22, QRY: 21, QRSize: 30,
	ColumnX: [3]float64{18, 76, 134}, ColumnW: 58,
	FirstRowY: 68.5, RowH: 6.6, RowsPerCol: 30,
	BubbleR: 2.2, BubbleStep: 7.5, BubbleOffset: 17,
	GridTop: 58,
}

// LayoutByName devolve a geometria da versão gravada na folha. Só a v2 existe.
func LayoutByName(name string) (Layout, bool) {
	if name == LayoutV2 {
		return V2, true
	}
	return Layout{}, false
}

// MaxItems é quantas questões cabem na folha.
func (l Layout) MaxItems() int { return 3 * l.RowsPerCol }

// LabelY é o centro da linha das letras no topo das colunas.
func (l Layout) LabelY() float64 { return l.GridTop + 4 }

// GridBottom é a base da moldura das colunas: sempre a altura das 30 linhas,
// até o rodapé, mesmo que a coluna tenha menos questões (modelo pedido).
func (l Layout) GridBottom() float64 {
	return l.FirstRowY + float64(l.RowsPerCol-1)*l.RowH + l.RowH/2 + 1.5
}

// Slot é a posição de uma questão na folha.
type Slot struct {
	Col, Row int
	// X é o início da coluna e Y o centro da linha.
	X, Y         float64
	offset, step float64
}

// SlotFor devolve a posição da n-ésima questão impressa (0…): a coluna 1
// enche até 30, depois a 2 e a 3. Só aparecem as colunas usadas.
func (l Layout) SlotFor(n int) Slot {
	col, row := n/l.RowsPerCol, n%l.RowsPerCol
	return Slot{Col: col, Row: row, X: l.ColumnX[col], Y: l.FirstRowY + float64(row)*l.RowH,
		offset: l.BubbleOffset, step: l.BubbleStep}
}

// BubbleCenter é o centro da bolha da alternativa opt.
func (s Slot) BubbleCenter(opt int) omr.Point {
	return omr.Point{X: s.X + s.offset + float64(opt)*s.step, Y: s.Y}
}

// Template monta a geometria que o leitor usa para as questões da folha.
func (l Layout) Template(items []Item) omr.Template {
	tpl := omr.Template{
		Width: PageW, Height: PageH, Markers: MarkerCenters, MarkerSize: MarkerSize,
		QRCenter: omr.Point{X: l.QRX + l.QRSize/2, Y: l.QRY + l.QRSize/2}, QRSize: l.QRSize,
	}
	for n, it := range items {
		slot := l.SlotFor(n)
		for opt := 0; opt < it.Choices; opt++ {
			tpl.Bubbles = append(tpl.Bubbles, omr.Bubble{Item: it.ItemIndex, Option: opt, Center: slot.BubbleCenter(opt), R: l.BubbleR})
		}
	}
	return tpl
}

// Template é a geometria do layout padrão.
func Template(items []Item) omr.Template { return V2.Template(items) }
