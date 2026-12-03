package pdfdoc

// Table é uma tabela simples (relatórios, F1-13): cabeçalho repetido a cada
// página, uma linha por registro, texto cortado com reticências se não
// couber. Cada célula entra em Drawn, na ordem, para os testes compararem com
// a tela.
type Table struct {
	Columns []TableColumn
	Rows    [][]string
	// Alert marca linhas em destaque (ex.: abaixo do corte), na cor de alerta.
	Alert []bool
	Size  float64 // pontos; 0 = 9
}

// TableColumn é uma coluna: Weight é a parte da largura (0 = 1); Right
// alinha à direita (números).
type TableColumn struct {
	Label  string
	Weight float64
	Right  bool
}

// Alert é a cor dos números em destaque.
var Alert = Hex("#b01818")

func (Table) isItem() {}

func (t Table) size() float64 {
	if t.Size <= 0 {
		return 9
	}
	return t.Size
}

func (t Table) rowH() float64 { return LineHeight(t.size(), 1.9) }

func (t Table) widths(w float64) []float64 {
	var total float64
	for _, c := range t.Columns {
		total += weight(c)
	}
	out := make([]float64, len(t.Columns))
	for i, c := range t.Columns {
		out[i] = w * weight(c) / total
	}
	return out
}

func weight(c TableColumn) float64 {
	if c.Weight <= 0 {
		return 1
	}
	return c.Weight
}

func (t Table) height() float64 { return float64(len(t.Rows)+1) * t.rowH() }

func (d *Doc) drawTable(t Table, w, offset float64) {
	ws := t.widths(w)
	rh := t.rowH()
	header := func() {
		x := d.colX() + offset
		d.pdf.SetFillColor(Soft.R, Soft.G, Soft.B)
		d.pdf.Rect(x, d.y, w, rh, "F")
		d.setFont(SemiBold, t.size())
		d.pdf.SetTextColor(Muted.R, Muted.G, Muted.B)
		for i, c := range t.Columns {
			d.cell(x, d.y, ws[i], rh, c.Label, c.Right)
			x += ws[i]
		}
		d.y += rh
	}
	d.ensure(2 * rh)
	header()
	for r, row := range t.Rows {
		if d.y+rh > d.bottom {
			d.next()
			header()
		}
		x := d.colX() + offset
		d.setFont(Regular, t.size())
		c := Ink
		if r < len(t.Alert) && t.Alert[r] {
			c = Alert
		}
		d.pdf.SetTextColor(c.R, c.G, c.B)
		for i := range t.Columns {
			text := ""
			if i < len(row) {
				text = row[i]
			}
			d.cell(x, d.y, ws[i], rh, text, t.Columns[i].Right)
			x += ws[i]
		}
		d.pdf.SetDrawColor(Line.R, Line.G, Line.B)
		d.pdf.SetLineWidth(0.2)
		d.pdf.Line(d.colX()+offset, d.y+rh, d.colX()+offset+w, d.y+rh)
		d.y += rh
	}
}

// cell escreve o texto cortado para caber, com 1,5 mm de respiro.
func (d *Doc) cell(x, y, w, h float64, text string, right bool) {
	pad := 1.5
	fit := text
	for fit != "" && d.pdf.GetStringWidth(fit) > w-2*pad {
		r := []rune(fit)
		fit = string(r[:len(r)-1])
		if fit == "" {
			break
		}
		if d.pdf.GetStringWidth(fit+"…") <= w-2*pad {
			fit += "…"
			break
		}
	}
	align := "L"
	if right {
		align = "R"
	}
	d.pdf.SetXY(x+pad, y)
	d.pdf.CellFormat(w-2*pad, h, fit, "", 0, align, false, 0, "")
	d.drawn = append(d.drawn, fit)
}
