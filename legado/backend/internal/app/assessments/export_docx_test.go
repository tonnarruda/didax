package assessments

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"
)

// docxParts abre o .docx, confere que cada parte é XML bem formado e devolve
// o document.xml e o texto corrido (conteúdo dos <w:t>).
func docxParts(t *testing.T, b []byte) (string, string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("docx não é zip: %v", err)
	}
	var document string
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
		rc, _ := f.Open()
		raw, _ := io.ReadAll(rc)
		rc.Close()
		dec := xml.NewDecoder(bytes.NewReader(raw))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s: XML inválido: %v", f.Name, err)
			}
		}
		if f.Name == "word/document.xml" {
			document = string(raw)
		}
	}
	for _, want := range []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/styles.xml", "word/footer1.xml", "word/_rels/document.xml.rels"} {
		if !names[want] {
			t.Fatalf("docx sem a parte %s", want)
		}
	}
	var text strings.Builder
	dec := xml.NewDecoder(strings.NewReader(document))
	inT := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch v := tok.(type) {
		case xml.StartElement:
			inT = v.Name.Local == "t"
			if v.Name.Local == "p" {
				text.WriteString("\n")
			}
		case xml.EndElement:
			inT = false
		case xml.CharData:
			if inT {
				text.Write(v)
			}
		}
	}
	return document, text.String()
}

func TestDOCXDaProvaComOpcoes(t *testing.T) {
	value := samplePDFAssessment(1)
	value.Items[0].Prompt = "Quanto é 1/2 + 1/4? <b>&</b>\u0007" // escape e caractere de controle
	b, err := buildAssessmentDOCX(value, ExportOptions{Format: ExportDOCX, IncludeHeader: true, Layout: LayoutOneColumn, IncludePoints: true, IncludeSource: true}).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	document, text := docxParts(t, b)
	for _, want := range []string{"Prova de Frações", "Matemática · 5º ano", "Aluno(a):", "Quanto é 1/2 + 1/4? <b>&</b>", "A)", "3/4", "(2 pontos)", "EF05MA03", "Verdadeiro", "Descreva"} {
		if !strings.Contains(text, want) {
			t.Fatalf("DOCX sem %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "Gabarito") || strings.Contains(document, `w:num="2"`) {
		t.Fatal("DOCX com gabarito ou duas colunas sem pedir")
	}
	if !strings.Contains(document, "<w:keepNext/>") || !strings.Contains(document, "<w:tbl>") {
		t.Fatal("questão sem keepNext ou cabeçalho sem quadro")
	}
}

func TestDOCXDaProvaDuasColunasEGabarito(t *testing.T) {
	value := samplePDFAssessment(2)
	b, err := buildAssessmentDOCX(value, ExportOptions{Format: ExportDOCX, Layout: LayoutTwoColumn, IncludeAnswerKey: true}).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	document, text := docxParts(t, b)
	for _, unwanted := range []string{"Aluno(a):", "pontos)", "EF05MA03"} {
		if strings.Contains(text, unwanted) {
			t.Fatalf("DOCX mostrou %q sem a opção", unwanted)
		}
	}
	// Seções: título em 1 coluna, questões em 2 (contínua), gabarito em 1 numa página nova.
	i1 := strings.Index(document, `<w:cols w:num="1"`)
	i2 := strings.Index(document, `<w:type w:val="continuous"/><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1020" w:right="1020" w:bottom="1020" w:left="1020" w:header="567" w:footer="567" w:gutter="0"/><w:cols w:num="2"`)
	i3 := strings.LastIndex(document, `<w:type w:val="nextPage"/>`)
	if i1 < 0 || i2 < i1 || i3 < i2 {
		t.Fatalf("seções fora de ordem: 1col=%d 2col=%d gabarito=%d", i1, i2, i3)
	}
	if !strings.Contains(text, "Gabarito") {
		t.Fatalf("sem gabarito:\n%s", text)
	}
	key := text[strings.Index(text, "Gabarito"):]
	if !strings.Contains(key, "1.3/4") || !strings.Contains(key, "5.Verdadeiro") || !strings.Contains(key, "6.Resposta pessoal") {
		t.Fatalf("gabarito incompleto:\n%s", text)
	}
	if dir := os.Getenv("PDF_SAMPLES"); dir != "" {
		_ = os.WriteFile(dir+"/prova-2col.docx", b, 0o644)
		one, _ := buildAssessmentDOCX(samplePDFAssessment(2), ExportOptions{Format: ExportDOCX, Layout: LayoutOneColumn, IncludeHeader: true, IncludePoints: true, IncludeSource: true, IncludeAnswerKey: true}).Bytes()
		_ = os.WriteFile(dir+"/prova-1col.docx", one, 0o644)
	}
}
