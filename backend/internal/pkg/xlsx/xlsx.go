// Package xlsx escreve planilhas simples do Excel (texto, número, data e
// porcentagem), só com a biblioteca padrão. Texto nunca vira fórmula.
package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Percent é uma fração (0..1) mostrada como porcentagem.
type Percent float64

// Date é um dia, no fuso do próprio valor.
type Date time.Time

// Sheet é uma aba. A primeira linha é o cabeçalho. Células: string, int,
// float64, Percent, Date ou nil (vazia).
type Sheet struct {
	Name string
	Rows [][]any
}

const (
	styleHeader  = 1
	styleDate    = 2
	stylePercent = 3
	styleDecimal = 4
	maxWidth     = 48
)

const header = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

const styles = header + `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
	`<numFmts count="1"><numFmt numFmtId="164" formatCode="0.0"/></numFmts>` +
	`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
	`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
	`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
	`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
	`<cellXfs count="5"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
	`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
	`<xf numFmtId="14" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
	`<xf numFmtId="9" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
	`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs>` +
	`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`

// Write grava a pasta de trabalho.
func Write(w io.Writer, sheets []Sheet) error {
	z := zip.NewWriter(w)
	add := func(name, content string) error {
		f, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, content)
		return err
	}
	var types, book, rels strings.Builder
	for i, s := range sheets {
		n := i + 1
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		fmt.Fprintf(&book, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, escape(s.Name), n, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, n, n)
	}
	const ns = `http://schemas.openxmlformats.org/`
	files := [][2]string{
		{"[Content_Types].xml", header + `<Types xmlns="` + ns + `package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + types.String() + `</Types>`},
		{"_rels/.rels", header + `<Relationships xmlns="` + ns + `package/2006/relationships"><Relationship Id="rId1" Type="` + ns + `officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", header + `<workbook xmlns="` + ns + `spreadsheetml/2006/main" xmlns:r="` + ns + `officeDocument/2006/relationships"><sheets>` + book.String() + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", header + `<Relationships xmlns="` + ns + `package/2006/relationships">` + rels.String() +
			fmt.Sprintf(`<Relationship Id="rId%d" Type="`, len(sheets)+1) + ns + `officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"xl/styles.xml", styles},
	}
	for i, s := range sheets {
		files = append(files, [2]string{fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), sheetXML(s)})
	}
	for _, f := range files {
		if err := add(f[0], f[1]); err != nil {
			return err
		}
	}
	return z.Close()
}

func sheetXML(s Sheet) string {
	var b strings.Builder
	b.WriteString(header + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)
	if len(s.Rows) > 0 && len(s.Rows[0]) > 0 {
		b.WriteString("<cols>")
		for c := range s.Rows[0] {
			width := 10
			for _, r := range s.Rows {
				if c < len(r) {
					if t, ok := r[c].(string); ok {
						width = max(width, min(utf8.RuneCountInString(t)+2, maxWidth))
					}
				}
			}
			fmt.Fprintf(&b, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, c+1, c+1, width)
		}
		b.WriteString("</cols>")
	}
	b.WriteString("<sheetData>")
	for i, r := range s.Rows {
		fmt.Fprintf(&b, `<row r="%d">`, i+1)
		for c, v := range r {
			writeCell(&b, column(c)+strconv.Itoa(i+1), v, i == 0)
		}
		b.WriteString("</row>")
	}
	b.WriteString("</sheetData></worksheet>")
	return b.String()
}

func writeCell(b *strings.Builder, ref string, v any, head bool) {
	num := func(style int, n float64) {
		fmt.Fprintf(b, `<c r="%s" s="%d"><v>%s</v></c>`, ref, style, strconv.FormatFloat(n, 'f', -1, 64))
	}
	switch x := v.(type) {
	case nil:
	case int:
		num(0, float64(x))
	case float64:
		num(styleDecimal, x)
	case Percent:
		num(stylePercent, float64(x))
	case Date:
		y, m, d := time.Time(x).Date()
		day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC))
		num(styleDate, day.Hours()/24)
	default:
		style := 0
		if head {
			style = styleHeader
		}
		fmt.Fprintf(b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, escape(fmt.Sprint(x)))
	}
}

// column é a letra da coluna: 0 → A, 26 → AA.
func column(i int) string {
	out := ""
	for i++; i > 0; i = (i - 1) / 26 {
		out = string(rune('A'+(i-1)%26)) + out
	}
	return out
}

func escape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s)) // troca também o caractere que o XML não aceita
	return b.String()
}
