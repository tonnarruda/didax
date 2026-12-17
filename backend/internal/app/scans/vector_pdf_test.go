package scans

import (
	"bytes"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfimages"
)

// A folha baixada do Didax, preenchida num editor de PDF (bolhas pintadas
// como desenho vetorial, sem imprimir nem escanear), é lida: o PDF não tem
// imagem e passa pelo PDFium (produção, 08/12/2026: "Prova Respondida.pdf"
// ficava "Aluno não identificado").
func TestVectorFilledSheetIsRead(t *testing.T) {
	key := bytes.Repeat([]byte{5}, 32)
	sh := &answersheet.Sheet{ID: "sht_1", Nonce: "n1", Layout: answersheet.LayoutV2, StudentName: "Ana Prado", Items: []answersheet.Item{
		{ItemIndex: 0, Type: question.TypeMCQ, Choices: 4},
		{ItemIndex: 1, Type: question.TypeTrueFalse, Choices: 2},
		{ItemIndex: 2, Type: question.TypeMCQ, Choices: 5},
	}}
	for i := 3; i < 40; i++ {
		sh.Items = append(sh.Items, answersheet.Item{ItemIndex: i, Type: question.TypeMCQ, Choices: 5})
	}
	want := map[int]int{0: 2, 1: 1, 2: 4, 31: 0, 39: 3} // questão → alternativa pintada
	qr, err := qrMatrix(answersheet.QRText(answersheet.Token(key, sh.ID, sh.Nonce)))
	if err != nil {
		t.Fatal(err)
	}
	d := pdfdoc.New(pdfdoc.Options{Title: "folha", NoFooter: true})
	pdf := d.PDF()
	pdf.SetAutoPageBreak(false, 0)
	l := answersheet.V2
	info := sheetInfo{school: "Escola", asm: &assessment.Assessment{Title: "Prova", Subject: "História", Grade: "9º ano"}, class: &classroom.Class{Name: "9º A"}}
	drawSheet(pdf, l, info, sh, qr)
	pdf.SetFillColor(20, 20, 120) // caneta azul
	for n, it := range sh.Items {
		if opt, ok := want[it.ItemIndex]; ok {
			c := l.SlotFor(n).BubbleCenter(opt)
			pdf.Circle(c.X, c.Y, l.BubbleR*0.9, "F")
		}
	}
	data, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pages, err := pdfimages.Pages(data, 5)
	if err != nil || len(pages) != 1 || pages[0].Err != nil {
		t.Fatalf("%v %+v", err, pages)
	}
	im, err := omr.Decode(pages[0].Data)
	if err != nil {
		t.Fatal(err)
	}
	text, center, err := im.FindQR()
	if err != nil {
		t.Fatalf("QR: %v", err)
	}
	if tok, ok := answersheet.ParseQR(text); !ok || tok != answersheet.Token(key, sh.ID, sh.Nonce) {
		t.Fatalf("QR %q não identifica a folha", text)
	}
	res, err := omr.Read(im, l.Template(sh.Items), center)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res.Items {
		if opt, ok := want[r.Item]; ok {
			if r.State != omr.StateRecognized || r.Choice != opt {
				t.Fatalf("questão %d: %s %d, quer %d (%v)", r.Item+1, r.State, r.Choice, opt, r.Fills)
			}
		} else if r.State != omr.StateBlank {
			t.Fatalf("questão %d em branco lida como %s (%v)", r.Item+1, r.State, r.Fills)
		}
	}
}

// PRD correcao-impressa-sem-ia P2: a folha v3 gerada pelo Didax, com a Área do
// professor e notas pintadas no PDF, é lida de volta: os números impressos em
// cinza dentro das bolhas não contam como marca, e cada linha devolve o
// inteiro e a "+½" certos.
func TestVectorGradeRowsAreRead(t *testing.T) {
	key := bytes.Repeat([]byte{5}, 32)
	sh := &answersheet.Sheet{ID: "sht_2", Nonce: "n2", Layout: answersheet.LayoutV3, StudentName: "Bruno Dias"}
	for i := 0; i < 66; i++ {
		sh.Items = append(sh.Items, answersheet.Item{ItemIndex: i, Type: question.TypeMCQ, Choices: 5})
	}
	maxes := []float64{10, 2.5, 1, 3, 0.5, 7, 4.5, 6, 8, 9.5}
	for i, m := range maxes {
		sh.Items = append(sh.Items, answersheet.Item{ItemIndex: 66 + i, Type: question.TypeOpen, Choices: int(m) + 1, Points: m})
	}
	// Nota pintada por linha: inteiro (-1 = nenhum) e "+½".
	type grade struct {
		whole int
		half  bool
	}
	want := map[int]grade{66: {10, false}, 67: {2, true}, 68: {0, false}, 69: {3, false}, 70: {0, true}, 71: {-1, false}, 72: {4, true}, 75: {9, true}}
	qr, err := qrMatrix(answersheet.QRText(answersheet.Token(key, sh.ID, sh.Nonce)))
	if err != nil {
		t.Fatal(err)
	}
	d := pdfdoc.New(pdfdoc.Options{Title: "folha", NoFooter: true})
	pdf := d.PDF()
	pdf.SetAutoPageBreak(false, 0)
	l := answersheet.V3
	info := sheetInfo{school: "Escola", asm: &assessment.Assessment{Title: "Prova", Subject: "História", Grade: "9º ano"}, class: &classroom.Class{Name: "9º A"}}
	drawSheet(pdf, l, info, sh, qr)
	pdf.SetFillColor(20, 20, 120)
	for n, it := range answersheet.GradeRows(sh.Items) {
		g, ok := want[it.ItemIndex]
		if !ok {
			continue
		}
		if g.whole >= 0 {
			c := l.Grade.RowCenter(n, g.whole)
			pdf.Circle(c.X, c.Y, l.BubbleR*0.9, "F")
		}
		if g.half {
			c := l.Grade.HalfCenter(n, it)
			pdf.Circle(c.X, c.Y, l.BubbleR*0.9, "F")
		}
	}
	data, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pages, err := pdfimages.Pages(data, 5)
	if err != nil || len(pages) != 1 || pages[0].Err != nil {
		t.Fatalf("%v %+v", err, pages)
	}
	im, err := omr.Decode(pages[0].Data)
	if err != nil {
		t.Fatal(err)
	}
	_, center, err := im.FindQR()
	if err != nil {
		t.Fatalf("QR: %v", err)
	}
	res, err := omr.Read(im, l.Template(sh.Items), center)
	if err != nil {
		t.Fatal(err)
	}
	answers := sheetAnswers(sh.Items, res.Items)
	for _, a := range answers {
		if !a.GradeRow() {
			if a.State != "blank" {
				t.Fatalf("objetiva %d lida como %s (%v)", a.ItemIndex+1, a.State, a.Fills)
			}
			continue
		}
		g, ok := want[a.ItemIndex]
		switch {
		case !ok || g.whole < 0 && !g.half:
			if a.State != "blank" {
				t.Fatalf("linha %d em branco lida como %s (%v)", a.ItemIndex+1, a.State, a.Fills)
			}
		case g.whole < 0:
			if a.State != "ambiguous" {
				t.Fatalf("linha %d só com +½: %s", a.ItemIndex+1, a.State)
			}
		default:
			pts := float64(g.whole)
			if g.half {
				pts += 0.5
			}
			if a.State != "recognized" || a.Points != pts {
				t.Fatalf("linha %d: %s %.1f, quer %.1f (%v)", a.ItemIndex+1, a.State, a.Points, pts, a.Fills)
			}
		}
	}
}
