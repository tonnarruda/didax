// Package docx monta documentos .docx (Office Open XML) no servidor, sem
// biblioteca externa: parágrafos, um quadro de uma célula, linhas de resposta,
// seções com colunas e rodapé com número da página. Abre sem aviso no Word, no
// Google Docs e no Pages, e o professor consegue editar.
package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

// Font é a fonte do documento. A Manrope do app não vem instalada no Word dos
// professores; Arial existe em todo lugar e mantém o documento previsível.
const Font = "Arial"

// Run é um trecho de texto com formatação. Quebras de linha viram <w:br/>.
type Run struct {
	Text  string
	Bold  bool
	Size  float64 // pontos; 0 = 11
	Color string  // hex sem #; vazio = texto padrão
}

// P é um parágrafo.
type P struct {
	Runs            []Run
	Before, After   float64 // espaço em pontos
	Indent          float64 // recuo à esquerda em mm
	Hanging         float64 // recuo deslocado (primeira linha volta) em mm
	Align           string  // "left" (padrão), "center", "right"
	KeepNext        bool    // não separa do próximo parágrafo
	PageBreakBefore bool
}

// Doc é um documento em construção.
type Doc struct {
	title  string
	body   strings.Builder
	cols   int  // colunas da seção atual
	nextPg bool // a seção atual começa em página nova
}

// New cria um documento A4.
func New(title string) *Doc { return &Doc{title: title, cols: 1} }

// Para acrescenta um parágrafo.
func (d *Doc) Para(p P) { d.body.WriteString(paraXML(p)) }

// Box acrescenta um quadro (tabela de uma célula) com fundo e borda.
func (d *Doc) Box(paras []P, fill, border string) {
	b := &d.body
	w := d.colWidth()
	fmt.Fprintf(b, `<w:tbl><w:tblPr><w:tblW w:w="%d" w:type="dxa"/>`, w)
	fmt.Fprintf(b, `<w:tblBorders>%s</w:tblBorders><w:tblLayout w:type="fixed"/>`, borders(border, "top", "left", "bottom", "right"))
	b.WriteString(`<w:tblCellMar><w:top w:w="120" w:type="dxa"/><w:left w:w="200" w:type="dxa"/><w:bottom w:w="120" w:type="dxa"/><w:right w:w="200" w:type="dxa"/></w:tblCellMar>`)
	fmt.Fprintf(b, `<w:tblLook w:val="0000"/></w:tblPr><w:tblGrid><w:gridCol w:w="%d"/></w:tblGrid><w:tr><w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, w, w)
	fmt.Fprintf(b, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/></w:tcPr>`, fill)
	for _, p := range paras {
		b.WriteString(paraXML(p))
	}
	b.WriteString(`</w:tc></w:tr></w:tbl>`)
	// Parágrafo vazio depois da tabela: o Word junta tabelas vizinhas.
	d.Para(P{After: 6})
}

// AnswerLines acrescenta n linhas pautadas para resposta, feitas de
// sublinhados cinza do tamanho da coluna. Não usa borda de parágrafo nem
// tabela vazia: leitores mais simples (o do macOS/iOS, por exemplo) ignoram a
// borda em parágrafo vazio e encolhem a célula vazia, e as linhas sumiam.
func (d *Doc) AnswerLines(n int) {
	// Sublinhado na Arial 10 pt tem 5,56 pt; uma folga evita quebrar a linha.
	count := int(float64(d.colWidth())/20/5.56) - 2
	line := strings.Repeat("_", count)
	for i := 0; i < n; i++ {
		d.Para(P{Runs: []Run{{Text: line, Size: 10, Color: "94A3B8"}}, Before: 8, KeepNext: i < n-1})
	}
}

// Section fecha a seção atual e começa outra com n colunas, na mesma página
// (continuous) ou numa página nova.
func (d *Doc) Section(cols int, newPage bool) {
	d.body.WriteString(`<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/>` + d.sectPr() + `</w:pPr></w:p>`)
	if cols < 1 {
		cols = 1
	}
	d.cols, d.nextPg = cols, newPage
}

const (
	pageW, pageH = 11906, 16838 // A4 em twips
	margin       = 1020         // 18 mm
	colGap       = 454          // 8 mm entre colunas
)

// colWidth é a largura útil da coluna atual em twips. Tabelas usam largura
// fixa: o leitor do iOS e do macOS ignora largura em porcentagem e encolhe a
// tabela até o conteúdo.
func (d *Doc) colWidth() int {
	usable := pageW - 2*margin
	return (usable - (d.cols-1)*colGap) / d.cols
}

func (d *Doc) sectPr() string {
	kind := "continuous"
	if d.nextPg {
		kind = "nextPage"
	}
	return fmt.Sprintf(`<w:sectPr><w:footerReference w:type="default" r:id="rIdFooter"/><w:type w:val="%s"/>`+
		`<w:pgSz w:w="%d" w:h="%d"/><w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="567" w:footer="567" w:gutter="0"/>`+
		`<w:cols w:num="%d" w:space="%d"/></w:sectPr>`, kind, pageW, pageH, margin, margin, margin, margin, d.cols, colGap)
}

func mm(v float64) int { return int(v * 56.6929) } // mm → twips

func borders(color string, sides ...string) string {
	var b strings.Builder
	for _, s := range sides {
		fmt.Fprintf(&b, `<w:%s w:val="single" w:sz="6" w:space="0" w:color="%s"/>`, s, color)
	}
	return b.String()
}

func paraXML(p P) string {
	var b strings.Builder
	b.WriteString("<w:p><w:pPr>")
	if p.KeepNext {
		b.WriteString(`<w:keepNext/>`)
	}
	b.WriteString(`<w:keepLines/>`)
	if p.PageBreakBefore {
		b.WriteString(`<w:pageBreakBefore/>`)
	}
	if p.Hanging > 0 {
		// Parada de tab explícita no recuo: o número ("1.\t") alinha o texto
		// mesmo nos programas que não criam a parada implícita do recuo.
		fmt.Fprintf(&b, `<w:tabs><w:tab w:val="left" w:pos="%d"/></w:tabs>`, mm(p.Indent+p.Hanging))
	}
	fmt.Fprintf(&b, `<w:spacing w:before="%d" w:after="%d"/>`, int(p.Before*20), int(p.After*20))
	if p.Indent > 0 || p.Hanging > 0 {
		fmt.Fprintf(&b, `<w:ind w:left="%d" w:hanging="%d"/>`, mm(p.Indent+p.Hanging), mm(p.Hanging))
	}
	if p.Align != "" && p.Align != "left" {
		fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, p.Align)
	}
	b.WriteString("</w:pPr>")
	for _, r := range p.Runs {
		b.WriteString(runXML(r))
	}
	b.WriteString("</w:p>")
	return b.String()
}

func runXML(r Run) string {
	var b strings.Builder
	b.WriteString("<w:r><w:rPr>")
	fmt.Fprintf(&b, `<w:rFonts w:ascii="%s" w:hAnsi="%s" w:cs="%s"/>`, Font, Font, Font)
	if r.Bold {
		b.WriteString("<w:b/>")
	}
	if r.Color != "" {
		fmt.Fprintf(&b, `<w:color w:val="%s"/>`, r.Color)
	}
	size := r.Size
	if size <= 0 {
		size = 11
	}
	fmt.Fprintf(&b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, int(size*2), int(size*2))
	b.WriteString("</w:rPr>")
	for i, line := range strings.Split(normalize(r.Text), "\n") {
		if i > 0 {
			b.WriteString("<w:br/>")
		}
		for j, part := range strings.Split(line, "\t") {
			if j > 0 {
				b.WriteString("<w:tab/>")
			}
			if part != "" {
				b.WriteString(`<w:t xml:space="preserve">` + escape(part) + `</w:t>`)
			}
		}
	}
	b.WriteString("</w:r>")
	return b.String()
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.ReplaceAll(s, `\n`, "\n")
}

// escape escapa o texto para XML e descarta caracteres que o XML 1.0 não
// aceita (controle), que derrubariam o arquivo inteiro no Word.
func escape(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0xFFFE || r == 0xFFFF {
			return -1
		}
		return r
	}, s)
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// Bytes fecha o documento e devolve o .docx.
func (d *Doc) Bytes() ([]byte, error) {
	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>` +
		d.body.String() + d.sectPr() + `</w:body></w:document>`
	files := []struct{ name, body string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRels},
		{"docProps/core.xml", fmt.Sprintf(coreXML, escape(d.title), time.Now().UTC().Format(time.RFC3339))},
		{"word/document.xml", document},
		{"word/styles.xml", fmt.Sprintf(stylesXML, Font, Font, Font, Font)},
		{"word/footer1.xml", fmt.Sprintf(footerXML, escape(d.title))},
		{"word/_rels/document.xml.rels", documentRels},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, fmt.Errorf("docx: %w", err)
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			return nil, fmt.Errorf("docx: %w", err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("docx: %w", err)
	}
	return buf.Bytes(), nil
}

// ContentType é o tipo MIME do .docx.
const ContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

const contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
<Override PartName="/word/footer1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"/>
<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>
</Types>`

const rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>
</Relationships>`

const documentRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rIdStyles" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
<Relationship Id="rIdFooter" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" Target="footer1.xml"/>
</Relationships>`

const coreXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
<dc:title>%s</dc:title><dc:creator>Didax</dc:creator>
<dcterms:created xsi:type="dcterms:W3CDTF">%s</dcterms:created>
</cp:coreProperties>`

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="%s" w:hAnsi="%s" w:eastAsia="%s" w:cs="%s"/><w:color w:val="111111"/><w:sz w:val="22"/><w:szCs w:val="22"/><w:lang w:val="pt-BR"/></w:rPr></w:rPrDefault>
<w:pPrDefault><w:pPr><w:spacing w:after="0" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>
<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>
</w:styles>`

const footerXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<w:p><w:pPr><w:tabs><w:tab w:val="right" w:pos="9866"/></w:tabs></w:pPr>
<w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>
<w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:tab/><w:t xml:space="preserve">Página </w:t></w:r>
<w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:instrText xml:space="preserve"> PAGE </w:instrText></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:t>1</w:t></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:fldChar w:fldCharType="end"/></w:r>
<w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:t xml:space="preserve"> de </w:t></w:r>
<w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:instrText xml:space="preserve"> NUMPAGES </w:instrText></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:t>1</w:t></w:r><w:r><w:rPr><w:color w:val="64748B"/><w:sz w:val="16"/></w:rPr><w:fldChar w:fldCharType="end"/></w:r>
</w:p></w:ftr>`
