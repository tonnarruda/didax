package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

// Ordem dos filhos exigida pelo schema OOXML (ECMA-376, CT_PPr, CT_RPr,
// CT_TblPr, CT_TcPr, CT_SectPr), só com os elementos que este pacote usa.
// Fora dessa ordem o Word pode recusar o arquivo como corrompido, e nem o
// Quick Look nem o Google Docs reclamam.
var schemaOrder = map[string][]string{
	"pPr":    {"pStyle", "keepNext", "keepLines", "pageBreakBefore", "pBdr", "shd", "tabs", "spacing", "ind", "jc", "rPr", "sectPr"},
	"rPr":    {"rStyle", "rFonts", "b", "bCs", "i", "color", "sz", "szCs", "lang"},
	"tblPr":  {"tblStyle", "tblW", "jc", "tblBorders", "shd", "tblLayout", "tblCellMar", "tblLook"},
	"tcPr":   {"tcW", "gridSpan", "vMerge", "tcBorders", "shd"},
	"sectPr": {"headerReference", "footerReference", "type", "pgSz", "pgMar", "cols"},
}

func sample(t *testing.T) []byte {
	t.Helper()
	d := New("Título & <teste>")
	d.Box([]P{{Runs: []Run{{Text: "Escola", Bold: true}}}}, "F8FAFC", "CBD5E1")
	d.Para(P{Runs: []Run{{Text: "1.\tQuestão com \"aspas\" e acento: ação", Color: "101738", Size: 10.5}}, Hanging: 7, KeepNext: true, PageBreakBefore: true})
	d.Section(2, false)
	d.AnswerLines(3)
	d.Para(P{Runs: []Run{{Text: "linha 1\nlinha 2\u0007"}}, Indent: 9, Align: "center"})
	d.Section(1, true)
	b, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestOrdemDosElementosSegueOSchema(t *testing.T) {
	b := sample(t)
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		rc, _ := f.Open()
		raw, _ := io.ReadAll(rc)
		rc.Close()
		dec := xml.NewDecoder(bytes.NewReader(raw))
		type frame struct {
			name string
			last int
		}
		var stack []frame
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: XML inválido: %v", f.Name, err)
			}
			switch v := tok.(type) {
			case xml.StartElement:
				if n := len(stack); n > 0 {
					parent := &stack[n-1]
					if order, ok := schemaOrder[parent.name]; ok {
						pos := indexOf(order, v.Name.Local)
						if pos < 0 {
							t.Fatalf("%s: <%s> dentro de <%s> não está na lista do schema", f.Name, v.Name.Local, parent.name)
						}
						if pos < parent.last {
							t.Fatalf("%s: <%s> fora de ordem dentro de <%s>", f.Name, v.Name.Local, parent.name)
						}
						parent.last = pos
					}
				}
				stack = append(stack, frame{name: v.Name.Local})
			case xml.EndElement:
				stack = stack[:len(stack)-1]
			}
		}
	}
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

func TestTextoEscapadoETabReal(t *testing.T) {
	b := sample(t)
	zr, _ := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, _ := f.Open()
		raw, _ := io.ReadAll(rc)
		rc.Close()
		doc := string(raw)
		for _, want := range []string{"<w:tab/>", "ação", "<w:br/>", `<w:cols w:num="2"`, "<w:pageBreakBefore/>"} {
			if !strings.Contains(doc, want) {
				t.Fatalf("document.xml sem %q", want)
			}
		}
		if strings.Contains(doc, "\u0007") {
			t.Fatal("caractere de controle chegou ao XML")
		}
	}
}

// Quadro com largura fixa da coluna, e linhas de resposta que cabem nela.
func TestLarguraDaColuna(t *testing.T) {
	d := New("x")
	d.Box([]P{{Runs: []Run{{Text: "a"}}}}, "FFFFFF", "000000")
	full := len(strings.Repeat("_", int(float64(d.colWidth())/20/5.56)-2))
	d.Section(2, false)
	half := int(float64(d.colWidth())/20/5.56) - 2
	d.AnswerLines(2)
	b, _ := d.Bytes()
	zr, _ := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, _ := f.Open()
		raw, _ := io.ReadAll(rc)
		rc.Close()
		doc := string(raw)
		if strings.Contains(doc, `w:type="pct"`) || !strings.Contains(doc, `<w:tblW w:w="9866" w:type="dxa"/>`) {
			t.Fatal("quadro sem largura fixa de 9866")
		}
		if got := strings.Count(doc, ">"+strings.Repeat("_", half)+"<"); got != 2 {
			t.Fatalf("linhas de resposta da coluna dupla = %d, quero 2 com %d sublinhados (página inteira teria %d)", got, half, full)
		}
	}
}
