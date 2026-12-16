package pdfdoc

import "strings"

// Table é uma tabela simples (relatórios, F1-13): cabeçalho repetido a cada
// página, uma linha por registro, texto cortado com reticências se não
// couber. Cada célula entra em Drawn, na ordem, para os testes compararem com
// a tela.
type Table struct {
	Columns []TableColumn
	Rows    [][]string
	// Alert marca linhas em destaque (ex.: abaixo do corte), na cor de alerta.
	Alert []bool
	// Group marca linhas de cabeçalho de grupo (ex.: o dia no extrato): fundo
	// suave e texto em negrito, e nunca ficam sozinhas no pé da página.
	Group []bool
	Size  float64 // pontos; 0 = 9
	// Wrap quebra o texto das células em linhas, em vez de cortar com
	// reticências (relatório executivo, F4-05: a evidência e a sugestão são
	// frases, e cortadas perdiam o número que sustenta o alerta).
	Wrap bool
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

// maxHeaderLines limita o cabeçalho que quebra linha (comparativo, F4-04:
// "Em atenção · 3º bimestre" não cabe numa linha de coluna estreita, e
// cortado perdia o período).
const maxHeaderLines = 3

// headerLines quebra o rótulo de cada coluna em palavras, até
// maxHeaderLines linhas; o que ainda não couber é cortado na última.
func (d *Doc) headerLines(t Table, ws []float64) [][]string {
	d.setFont(SemiBold, t.size())
	pad := 1.5
	out := make([][]string, len(t.Columns))
	for i, c := range t.Columns {
		words := strings.Fields(c.Label)
		var lines []string
		cur := ""
		for _, wd := range words {
			try := wd
			if cur != "" {
				try = cur + " " + wd
			}
			if cur != "" && d.pdf.GetStringWidth(try) > ws[i]-2*pad && len(lines) < maxHeaderLines-1 {
				lines = append(lines, cur)
				cur = wd
				continue
			}
			cur = try
		}
		if cur != "" || len(lines) == 0 {
			lines = append(lines, cur)
		}
		out[i] = lines
	}
	return out
}

func (t Table) headerLineH() float64 { return LineHeight(t.size(), 1.25) }

// headerH é a altura do cabeçalho: uma linha de tabela, ou mais quando um
// rótulo quebra.
func (t Table) headerH(lines [][]string) float64 {
	n := 1
	for _, l := range lines {
		if len(l) > n {
			n = len(l)
		}
	}
	if n == 1 {
		return t.rowH()
	}
	return float64(n)*t.headerLineH() + (t.rowH() - t.headerLineH())
}

func (d *Doc) tableHeight(t Table, w float64) float64 {
	ws := t.widths(w)
	h := t.headerH(d.headerLines(t, ws))
	for _, row := range t.Rows {
		h += d.rowHeight(t, ws, row)
	}
	return h
}

// wrapLines quebra o texto em palavras para caber na largura da célula. Uma
// palavra sozinha maior que a célula fica numa linha (e é cortada no cell).
func (d *Doc) wrapLines(text string, w float64) []string {
	pad := 1.5
	var lines []string
	cur := ""
	for _, wd := range strings.Fields(text) {
		try := wd
		if cur != "" {
			try = cur + " " + wd
		}
		if cur != "" && d.pdf.GetStringWidth(try) > w-2*pad {
			lines = append(lines, cur)
			cur = wd
			continue
		}
		cur = try
	}
	if cur != "" || len(lines) == 0 {
		lines = append(lines, cur)
	}
	return lines
}

// rowHeight é a altura da linha: uma linha de texto, ou a célula que mais
// quebrou, quando a tabela quebra texto.
func (d *Doc) rowHeight(t Table, ws []float64, row []string) float64 {
	if !t.Wrap {
		return t.rowH()
	}
	d.setFont(Regular, t.size())
	n := 1
	for i := range t.Columns {
		if i < len(row) {
			if l := len(d.wrapLines(row[i], ws[i])); l > n {
				n = l
			}
		}
	}
	if n == 1 {
		return t.rowH()
	}
	return float64(n)*t.headerLineH() + (t.rowH() - t.headerLineH())
}

func (d *Doc) drawTable(t Table, w, offset float64) {
	ws := t.widths(w)
	rh := t.rowH()
	labels := d.headerLines(t, ws)
	hh := t.headerH(labels)
	header := func() {
		x := d.colX() + offset
		d.pdf.SetFillColor(Soft.R, Soft.G, Soft.B)
		d.pdf.Rect(x, d.y, w, hh, "F")
		d.setFont(SemiBold, t.size())
		d.pdf.SetTextColor(Muted.R, Muted.G, Muted.B)
		for i, c := range t.Columns {
			if len(labels[i]) == 1 && hh == rh {
				d.cell(x, d.y, ws[i], rh, labels[i][0], c.Right)
			} else {
				// Alinhado embaixo, como na tela: a última linha encosta nos números.
				lh := t.headerLineH()
				top := d.y + hh - (rh-lh)/2 - float64(len(labels[i]))*lh
				for j, line := range labels[i] {
					d.cell(x, top+float64(j)*lh, ws[i], lh, line, c.Right)
				}
			}
			x += ws[i]
		}
		d.y += hh
	}
	d.ensure(hh + rh)
	header()
	for r, row := range t.Rows {
		h := d.rowHeight(t, ws, row)
		group := r < len(t.Group) && t.Group[r]
		need := h
		if group && r+1 < len(t.Rows) {
			// O grupo desce para a página seguinte junto com a primeira linha dele.
			need += d.rowHeight(t, ws, t.Rows[r+1])
		}
		if d.y+need > d.bottom {
			d.next()
			header()
		}
		x := d.colX() + offset
		d.setFont(Regular, t.size())
		c := Ink
		if r < len(t.Alert) && t.Alert[r] {
			c = Alert
		}
		if group {
			d.pdf.SetFillColor(Soft.R, Soft.G, Soft.B)
			d.pdf.Rect(x, d.y, w, h, "F")
			d.setFont(SemiBold, t.size())
			c = Navy
		}
		d.pdf.SetTextColor(c.R, c.G, c.B)
		for i := range t.Columns {
			text := ""
			if i < len(row) {
				text = row[i]
			}
			if t.Wrap && h > rh {
				// Texto em cima, linha a linha.
				lh := t.headerLineH()
				top := d.y + (rh-lh)/2
				for j, line := range d.wrapLines(text, ws[i]) {
					d.cell(x, top+float64(j)*lh, ws[i], lh, line, t.Columns[i].Right)
				}
			} else {
				d.cell(x, d.y, ws[i], rh, text, t.Columns[i].Right)
			}
			x += ws[i]
		}
		d.pdf.SetDrawColor(Line.R, Line.G, Line.B)
		d.pdf.SetLineWidth(0.2)
		d.pdf.Line(d.colX()+offset, d.y+h, d.colX()+offset+w, d.y+h)
		d.y += h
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
