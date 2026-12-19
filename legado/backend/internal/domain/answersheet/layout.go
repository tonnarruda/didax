package answersheet

import "github.com/tonnarruda/didax/backend/internal/pkg/omr"

// Geometria da folha, em mm, A4 em pé (SC-04). O gerador de PDF e o leitor
// usam os mesmos números. Mudar um número faz as folhas já impressas deixarem
// de ser lidas: para mudar o desenho, crie uma versão nova.

// Página e marcas de referência: iguais em todas as versões.
const (
	PageW, PageH = 210.0, 297.0
	MarkerSize   = 4.0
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
	// Grade é a Área do professor (nil na v2).
	Grade *GradeArea
}

// LayoutV2 (08/12/2026): QR no canto superior esquerdo, cabeçalho com escola,
// aluno, turma e ano, 3 colunas com moldura e letras no topo, até 30 questões
// por coluna. A v1 (QR à direita, 25 linhas) saiu: folha v1 impressa é recusada
// e baixar de novo gera a v2. É a folha de prova sem linha de nota.
const LayoutV2 = "v2"

// LayoutV3 (16/12/2026, PRD correcao-impressa-sem-ia P2): a v2 com colunas de
// até 22 questões e, abaixo delas, a Área do professor, com uma linha de nota
// por discursiva (duas por linha). Só é usada quando a folha tem linha de nota;
// a v2 continua sendo lida (RN-P2-08).
const LayoutV3 = "v3"

// DefaultLayout é a versão da folha sem linha de nota.
const DefaultLayout = LayoutV2

// V2 é a geometria da folha sem Área do professor.
var V2 = Layout{
	Name: LayoutV2, QRX: 22, QRY: 21, QRSize: 30,
	ColumnX: [3]float64{18, 76, 134}, ColumnW: 58,
	FirstRowY: 68.5, RowH: 6.6, RowsPerCol: 30,
	BubbleR: 2.2, BubbleStep: 7.5, BubbleOffset: 17,
	GridTop: 58,
}

// V3 é a v2 com colunas mais curtas e a Área do professor embaixo.
var V3 = Layout{
	Name: LayoutV3, QRX: 22, QRY: 21, QRSize: 30,
	ColumnX: [3]float64{18, 76, 134}, ColumnW: 58,
	FirstRowY: 68.5, RowH: 6.6, RowsPerCol: 22,
	BubbleR: 2.2, BubbleStep: 7.5, BubbleOffset: 17,
	GridTop: 58,
	Grade: &GradeArea{
		Top: 217, FirstRowY: 230, RowH: 6.6,
		BlockX: [2]float64{18, 105}, BlockW: 87,
		BubbleOffset: 11, BubbleStep: 6.2,
	},
}

// GradeArea é a Área do professor: caixa com título e as linhas de nota, duas
// por linha (bloco da esquerda e da direita). Cada linha tem as bolhas 0…N nas
// posições 0…N e a "+½" logo depois da última, com um respiro (HalfCenter).
type GradeArea struct {
	Top, FirstRowY, RowH float64
	BlockX               [2]float64
	BlockW               float64
	BubbleOffset         float64
	BubbleStep           float64
}

// halfGap é o respiro extra, em passos de bolha, antes da "+½".
const halfGap = 0.3

// Bottom é a base da caixa da Área do professor com as 5 linhas: o limite que
// o layout reserva (a caixa desenhada encolhe para as linhas usadas).
func (g GradeArea) Bottom() float64 { return g.BottomFor(MaxGradeRows) }

// BottomFor é a base da caixa com rows linhas de nota (duas por linha).
func (g GradeArea) BottomFor(rows int) float64 {
	lines := (rows + 1) / 2
	if lines < 1 {
		lines = 1
	}
	return g.FirstRowY + float64(lines-1)*g.RowH + g.RowH/2 + 1.5
}

// HalfCenter é o centro da bolha "+½" da n-ésima linha de nota: logo depois
// da última bolha inteira da questão.
func (g GradeArea) HalfCenter(n int, it Item) omr.Point {
	p := g.RowCenter(n, 0)
	p.X += (float64(it.Choices) + halfGap) * g.BubbleStep
	return p
}

// RowCenter devolve o centro da bolha slot (0…10, ou HalfSlot) da n-ésima
// linha de nota (0…).
func (g GradeArea) RowCenter(n, slot int) omr.Point {
	line, block := n/2, n%2
	return omr.Point{X: g.BlockX[block] + g.BubbleOffset + float64(slot)*g.BubbleStep, Y: g.FirstRowY + float64(line)*g.RowH}
}

// LayoutByName devolve a geometria da versão gravada na folha.
func LayoutByName(name string) (Layout, bool) {
	switch name {
	case LayoutV2:
		return V2, true
	case LayoutV3:
		return V3, true
	}
	return Layout{}, false
}

// LayoutFor escolhe a versão pelas questões: com linha de nota, v3.
func LayoutFor(items []Item) Layout {
	if len(GradeRows(items)) > 0 {
		return V3
	}
	return V2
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

// Template monta a geometria que o leitor usa para as questões da folha: as
// objetivas nas colunas e, na v3, cada linha de nota como duas questões do
// leitor: a nota inteira (opções 0…N) e a "+½" (HalfItemBase + índice, uma
// opção).
func (l Layout) Template(items []Item) omr.Template {
	tpl := omr.Template{
		Width: PageW, Height: PageH, Markers: MarkerCenters, MarkerSize: MarkerSize,
		QRCenter: omr.Point{X: l.QRX + l.QRSize/2, Y: l.QRY + l.QRSize/2}, QRSize: l.QRSize,
	}
	for n, it := range ObjectiveItems(items) {
		slot := l.SlotFor(n)
		for opt := 0; opt < it.Choices; opt++ {
			tpl.Bubbles = append(tpl.Bubbles, omr.Bubble{Item: it.ItemIndex, Option: opt, Center: slot.BubbleCenter(opt), R: l.BubbleR})
		}
	}
	if l.Grade == nil {
		return tpl
	}
	for n, it := range GradeRows(items) {
		for opt := 0; opt < it.Choices; opt++ {
			tpl.Bubbles = append(tpl.Bubbles, omr.Bubble{Item: it.ItemIndex, Option: opt, Center: l.Grade.RowCenter(n, opt), R: l.BubbleR})
		}
		tpl.Bubbles = append(tpl.Bubbles, omr.Bubble{Item: HalfItemBase + it.ItemIndex, Option: 0, Center: l.Grade.HalfCenter(n, it), R: l.BubbleR})
	}
	return tpl
}

// Template é a geometria da versão que as questões pedem (LayoutFor).
func Template(items []Item) omr.Template { return LayoutFor(items).Template(items) }
