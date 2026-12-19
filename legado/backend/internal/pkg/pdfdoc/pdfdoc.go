// Package pdfdoc monta PDFs de documentos do Didax (prova, plano de aula,
// material) no servidor, para o professor baixar o arquivo direto em vez de
// passar pela impressão do navegador.
//
// O texto sai como texto (selecionável e pesquisável) na fonte Manrope, a
// mesma do app, embutida no binário. A paginação é feita aqui: blocos marcados
// com Keep não se partem entre páginas, e o conteúdo pode correr em colunas.
package pdfdoc

import (
	"bytes"
	"embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
)

// Manrope (SIL Open Font License, fonts/OFL.txt), instâncias estáticas
// Regular, SemiBold e Bold geradas da fonte variável do Google Fonts.
//
//go:embed fonts/*.ttf
var fontFS embed.FS

const family = "manrope"

// FontFamily é a família de fonte dos PDFs, para desenho livre com PDF().
const FontFamily = family

// Style é o peso da fonte.
type Style int

const (
	Regular Style = iota
	SemiBold
	Bold
)

func (s Style) fpdf() (string, string) {
	switch s {
	case SemiBold:
		return family + "-sb", ""
	case Bold:
		return family, "B"
	}
	return family, ""
}

// Color é uma cor RGB.
type Color struct{ R, G, B int }

// Hex lê uma cor no formato #rrggbb. Cor inválida vira preto.
func Hex(s string) Color {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return Color{}
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Color{}
	}
	return Color{int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff)}
}

// Cores da identidade do Didax nos documentos exportados.
var (
	Ink    = Hex("#2e3552")
	Navy   = Hex("#101738")
	Violet = Hex("#7560dd")
	Muted  = Hex("#59617d")
	Line   = Hex("#d9d6e8")
	Soft   = Hex("#f7f6fc")
)

// Item é um elemento de um bloco: Para, Lines, Rule ou Space.
type Item interface{ isItem() }

// Para é um parágrafo com quebra automática. Quebras de linha no texto são
// respeitadas. Hang é um prefixo (número, marcador, letra) desenhado à
// esquerda, com o texto alinhado depois dele.
type Para struct {
	Text        string
	Size        float64 // em pontos; 0 = 11
	Style       Style
	Color       *Color // nil = Ink
	Indent      float64
	Hang        string
	HangW       float64 // largura do prefixo; 0 = 6 mm
	HangColor   *Color
	Before      float64
	Align       string // "L" (padrão), "C" ou "R"
	LineSpacing float64
}

// Lines são linhas pautadas para resposta.
type Lines struct {
	Count  int
	Gap    float64 // distância entre linhas; 0 = 7 mm
	Before float64
}

// Rule é uma linha horizontal em toda a largura.
type Rule struct {
	Color     Color
	Thickness float64
	Before    float64
	After     float64
}

// Space é um espaço vertical em mm.
type Space float64

func (Para) isItem()  {}
func (Lines) isItem() {}
func (Rule) isItem()  {}
func (Space) isItem() {}

// Block agrupa itens. Keep evita que o bloco se parta entre páginas (ou
// colunas) quando ele cabe inteiro numa página. Fill e Border desenham um
// fundo; Bar desenha uma barra à esquerda, que acompanha o bloco mesmo quando
// ele se parte.
type Block struct {
	Items  []Item
	Keep   bool
	Fill   *Color
	Border *Color
	Bar    *Color
	Pad    float64
	After  float64
}

// Options configura o documento.
type Options struct {
	Landscape bool
	Margin    float64 // mm; 0 = 18
	Title     string  // metadado do arquivo e texto do rodapé
	NoFooter  bool
}

// Doc é um documento em construção.
type Doc struct {
	pdf            *fpdf.Fpdf
	margin         float64
	pageW, pageH   float64
	cols, col      int
	gap            float64
	colTop, bottom float64
	y              float64
	drawn          []string
}

// New cria um documento A4 com a primeira página.
func New(opts Options) *Doc {
	orientation := "P"
	if opts.Landscape {
		orientation = "L"
	}
	p := fpdf.New(orientation, "mm", "A4", "")
	for _, f := range []struct{ file, fam, style string }{
		{"fonts/Manrope-Regular.ttf", family, ""},
		{"fonts/Manrope-Bold.ttf", family, "B"},
		{"fonts/Manrope-SemiBold.ttf", family + "-sb", ""},
	} {
		b, err := fontFS.ReadFile(f.file)
		if err != nil {
			p.SetError(fmt.Errorf("pdfdoc: fonte %s: %w", f.file, err))
			continue
		}
		p.AddUTF8FontFromBytes(f.fam, f.style, b)
	}
	margin := opts.Margin
	if margin <= 0 {
		margin = 18
	}
	p.SetMargins(margin, margin, margin)
	p.SetAutoPageBreak(false, margin)
	p.SetTitle(opts.Title, true)
	p.SetCreator("Didax", true)
	p.AliasNbPages("{nb}")
	w, h := p.GetPageSize()
	d := &Doc{pdf: p, margin: margin, pageW: w, pageH: h, cols: 1, gap: 8}
	d.bottom = h - margin
	if !opts.NoFooter {
		d.bottom = h - margin - 4
		title := opts.Title
		p.SetFooterFunc(func() {
			p.SetFont(family, "", 8)
			p.SetTextColor(Muted.R, Muted.G, Muted.B)
			p.SetXY(margin, h-margin+2)
			label := fmt.Sprintf("Página %d de {nb}", p.PageNo())
			if title != "" {
				p.CellFormat(w-2*margin-30, 4, title, "", 0, "L", false, 0, "")
			}
			p.SetXY(w-margin-30, h-margin+2)
			p.CellFormat(30, 4, label, "", 0, "R", false, 0, "")
		})
	}
	d.newPage()
	return d
}

// PDF expõe o fpdf para desenho livre (slides).
func (d *Doc) PDF() *fpdf.Fpdf { return d.pdf }

// PageSize devolve largura e altura da página em mm.
func (d *Doc) PageSize() (float64, float64) { return d.pageW, d.pageH }

// Margin devolve a margem em mm.
func (d *Doc) Margin() float64 { return d.margin }

// Y devolve a posição vertical do cursor.
func (d *Doc) Y() float64 { return d.y }

func (d *Doc) newPage() {
	d.pdf.AddPage()
	d.col = 0
	d.colTop = d.margin
	d.y = d.margin
}

// NewPage começa uma página nova (mantém o número de colunas).
func (d *Doc) NewPage() { d.newPage() }

// Columns passa a escrever em n colunas a partir da posição atual.
func (d *Doc) Columns(n int, gap float64) {
	if n < 1 {
		n = 1
	}
	d.cols, d.gap, d.col, d.colTop = n, gap, 0, d.y
}

func (d *Doc) colWidth() float64 {
	usable := d.pageW - 2*d.margin
	return (usable - float64(d.cols-1)*d.gap) / float64(d.cols)
}

func (d *Doc) colX() float64 {
	return d.margin + float64(d.col)*(d.colWidth()+d.gap)
}

func (d *Doc) next() {
	if d.col < d.cols-1 {
		d.col++
		d.y = d.colTop
		return
	}
	d.newPage()
}

// Add escreve o bloco no fluxo, quebrando página ou coluna quando precisa.
func (d *Doc) Add(b Block) {
	w := d.colWidth()
	h := d.Measure(b, w)
	usable := d.bottom - d.margin
	if b.Keep && h <= usable && d.y+h > d.bottom {
		d.next()
	}
	if (b.Fill != nil || b.Border != nil) && d.y+h <= d.bottom {
		d.box(d.colX(), d.y, w, h, b.Fill, b.Border)
	}
	inner, offset := d.inner(b, w)
	d.y += b.Pad
	for _, it := range b.Items {
		d.flowItem(it, inner, offset, b.Bar)
	}
	d.y += b.Pad + b.After
}

func (d *Doc) inner(b Block, w float64) (float64, float64) {
	offset := b.Pad
	if b.Bar != nil {
		offset += 4
	}
	return w - offset - b.Pad, offset
}

func (d *Doc) box(x, y, w, h float64, fill, border *Color) {
	style := ""
	if fill != nil {
		d.pdf.SetFillColor(fill.R, fill.G, fill.B)
		style += "F"
	}
	if border != nil {
		d.pdf.SetDrawColor(border.R, border.G, border.B)
		d.pdf.SetLineWidth(0.3)
		style += "D"
	}
	d.pdf.RoundedRect(x, y, w, h, 2, "1234", style)
}

// ensure garante altura h livre antes de desenhar uma linha.
func (d *Doc) ensure(h float64) {
	if d.y+h > d.bottom {
		d.next()
	}
}

func (d *Doc) bar(c *Color, y, h float64) {
	if c == nil {
		return
	}
	d.pdf.SetFillColor(c.R, c.G, c.B)
	d.pdf.Rect(d.colX(), y, 1, h, "F")
}

func (d *Doc) flowItem(it Item, w, offset float64, bar *Color) {
	switch v := it.(type) {
	case Space:
		d.y += float64(v)
	case Rule:
		d.y += v.Before
		d.ensure(v.Thickness + 0.1)
		d.drawRule(d.colX()+offset, d.y, w, v)
		d.y += v.Thickness + v.After
	case Lines:
		d.y += v.Before
		gap := v.Gap
		if gap <= 0 {
			gap = 7
		}
		d.pdf.SetDrawColor(148, 163, 184)
		d.pdf.SetLineWidth(0.25)
		for i := 0; i < v.Count; i++ {
			d.ensure(gap)
			d.bar(bar, d.y, gap)
			d.y += gap
			d.pdf.Line(d.colX()+offset, d.y, d.colX()+offset+w, d.y)
		}
	case Table:
		d.drawTable(v, w, offset)
	case Para:
		lines, lh := d.split(v, w)
		d.y += v.Before
		for i, line := range lines {
			d.ensure(lh)
			d.bar(bar, d.y, lh)
			d.drawLine(v, line, i == 0, d.colX()+offset, d.y, w, lh)
			d.y += lh
		}
	}
}

func (d *Doc) drawRule(x, y, w float64, r Rule) {
	d.pdf.SetDrawColor(r.Color.R, r.Color.G, r.Color.B)
	d.pdf.SetLineWidth(r.Thickness)
	d.pdf.Line(x, y, x+w, y)
}

func (p Para) size() float64 {
	if p.Size <= 0 {
		return 11
	}
	return p.Size
}

func (p Para) hangW() float64 {
	if p.Hang == "" {
		return 0
	}
	if p.HangW <= 0 {
		return 6
	}
	return p.HangW
}

func (d *Doc) setFont(s Style, size float64) {
	fam, st := s.fpdf()
	d.pdf.SetFont(fam, st, size)
}

// LineHeight é a altura de linha, em mm, de um texto de size pontos.
func LineHeight(size, spacing float64) float64 {
	if spacing <= 0 {
		spacing = 1.45
	}
	return size * 25.4 / 72 * spacing
}

// split quebra o parágrafo em linhas que cabem na largura w.
func (d *Doc) split(p Para, w float64) ([]string, float64) {
	d.setFont(p.Style, p.size())
	textW := w - p.Indent - p.hangW()
	if textW < 5 {
		textW = 5
	}
	var lines []string
	for _, raw := range strings.Split(Normalize(p.Text), "\n") {
		raw = strings.TrimRight(raw, " \t")
		if raw == "" {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, d.pdf.SplitText(raw, textW)...)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines, LineHeight(p.size(), p.LineSpacing)
}

func (d *Doc) drawLine(p Para, line string, first bool, x, y, w, lh float64) {
	x += p.Indent
	if p.Hang != "" && first {
		d.setFont(p.Style, p.size())
		c := Ink
		if p.HangColor != nil {
			c = *p.HangColor
		} else if p.Color != nil {
			c = *p.Color
		}
		d.pdf.SetTextColor(c.R, c.G, c.B)
		d.pdf.SetXY(x, y)
		d.pdf.CellFormat(p.hangW(), lh, p.Hang, "", 0, "L", false, 0, "")
	}
	x += p.hangW()
	d.setFont(p.Style, p.size())
	c := Ink
	if p.Color != nil {
		c = *p.Color
	}
	d.pdf.SetTextColor(c.R, c.G, c.B)
	d.pdf.SetXY(x, y)
	align := p.Align
	if align == "" {
		align = "L"
	}
	d.pdf.CellFormat(w-p.Indent-p.hangW(), lh, line, "", 0, align, false, 0, "")
	if p.Hang != "" && first {
		line = p.Hang + " " + line
	}
	d.drawn = append(d.drawn, line)
}

// Drawn devolve as linhas de texto desenhadas, na ordem (para testes: o texto
// no PDF vai codificado por glifo e não dá para procurar nos bytes).
func (d *Doc) Drawn() []string { return d.drawn }

// Pages devolve o número de páginas.
func (d *Doc) Pages() int { return d.pdf.PageCount() }

// Measure devolve a altura do bloco na largura w.
func (d *Doc) Measure(b Block, w float64) float64 {
	inner, _ := d.inner(b, w)
	return 2*b.Pad + d.MeasureItems(b.Items, inner)
}

// MeasureItems devolve a altura dos itens na largura w, sem quebra de página.
func (d *Doc) MeasureItems(items []Item, w float64) float64 {
	var h float64
	for _, it := range items {
		switch v := it.(type) {
		case Space:
			h += float64(v)
		case Rule:
			h += v.Before + v.Thickness + v.After
		case Lines:
			gap := v.Gap
			if gap <= 0 {
				gap = 7
			}
			h += v.Before + float64(v.Count)*gap
		case Para:
			lines, lh := d.split(v, w)
			h += v.Before + float64(len(lines))*lh
		case Table:
			h += d.tableHeight(v, w)
		}
	}
	return h
}

// DrawItems desenha os itens em posição livre, sem quebra de página (slides).
// Devolve a altura usada.
func (d *Doc) DrawItems(items []Item, x, y, w float64) float64 {
	start := y
	for _, it := range items {
		switch v := it.(type) {
		case Space:
			y += float64(v)
		case Rule:
			y += v.Before
			d.drawRule(x, y, w, v)
			y += v.Thickness + v.After
		case Lines:
			gap := v.Gap
			if gap <= 0 {
				gap = 7
			}
			y += v.Before
			d.pdf.SetDrawColor(148, 163, 184)
			d.pdf.SetLineWidth(0.25)
			for i := 0; i < v.Count; i++ {
				y += gap
				d.pdf.Line(x, y, x+w, y)
			}
		case Para:
			lines, lh := d.split(v, w)
			y += v.Before
			for i, line := range lines {
				d.drawLine(v, line, i == 0, x, y, w, lh)
				y += lh
			}
		}
	}
	return y - start
}

// Bytes fecha o documento e devolve o PDF.
func (d *Doc) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	if err := d.pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("pdfdoc: %w", err)
	}
	return buf.Bytes(), nil
}

// Normalize unifica quebras de linha e troca a sequência literal "\n" que
// modelos às vezes gravam por quebra real.
func Normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, "\t", "    ")
	return strings.TrimSpace(s)
}

// Ptr devolve um ponteiro para a cor (atalho para os campos opcionais).
func Ptr(c Color) *Color { return &c }
