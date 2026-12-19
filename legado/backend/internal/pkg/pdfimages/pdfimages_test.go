package pdfimages_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/go-pdf/fpdf"

	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr/omrtest"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfimages"
)

func jpegOf(w, h int, shade uint8) []byte {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = shade
	}
	img.Set(1, 1, color.Gray{Y: 0})
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	return buf.Bytes()
}

func scannerPDF(t *testing.T) []byte {
	t.Helper()
	p := fpdf.New("P", "mm", "A4", "")
	opt := fpdf.ImageOptions{ImageType: "JPG"}
	p.AddPage()
	p.RegisterImageOptionsReader("pag1", opt, bytes.NewReader(jpegOf(300, 420, 200)))
	p.ImageOptions("pag1", 0, 0, 210, 297, false, opt, 0, "")
	p.AddPage()
	p.RegisterImageOptionsReader("logo", opt, bytes.NewReader(jpegOf(40, 40, 100)))
	p.RegisterImageOptionsReader("pag2", opt, bytes.NewReader(jpegOf(600, 840, 220)))
	p.ImageOptions("logo", 5, 5, 20, 20, false, opt, 0, "")
	p.ImageOptions("pag2", 0, 30, 210, 267, false, opt, 0, "")
	p.AddPage()
	p.SetFont("Helvetica", "", 12)
	p.Text(20, 20, "Pagina so com texto")
	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Toda página é renderizada (PDFium) em A4 a RenderDPI: a do scanner e a
// vetorial (texto), que antes ficava sem imagem.
func TestPages(t *testing.T) {
	pages, err := pdfimages.Pages(scannerPDF(t), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 3 {
		t.Fatalf("%d páginas", len(pages))
	}
	dpi := float64(pdfimages.RenderDPI)
	wantW := int(210 / 25.4 * dpi)
	for i, p := range pages {
		if p.Err != nil || p.Number != i+1 || p.ContentType != "image/jpeg" {
			t.Fatalf("página %d: %+v", i+1, p)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(p.Data))
		if err != nil || cfg.Width < wantW-2 || cfg.Width > wantW+2 {
			t.Fatalf("página %d: largura %d, quer ~%d (%v)", i+1, cfg.Width, wantW, err)
		}
	}
}

func TestTooManyPages(t *testing.T) {
	if _, err := pdfimages.Pages(scannerPDF(t), 2); err == nil {
		t.Fatal("3 páginas com limite 2 deveria recusar")
	}
}

func TestInvalid(t *testing.T) {
	good := scannerPDF(t)
	for name, data := range map[string][]byte{
		"não é pdf": []byte("GIF89a..."),
		"truncado":  good[:len(good)/3],
		"lixo":      append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{0xAB}, 500)...),
		"vazio":     nil,
	} {
		if _, err := pdfimages.Pages(data, 10); !errors.Is(err, pdfimages.ErrInvalidPDF) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestScannedSheetReadsThroughOMR(t *testing.T) {
	tpl := omrtest.Layout(10, 4)
	marks := map[omrtest.Key]omrtest.Mark{{Item: 0, Option: 2}: omrtest.Full}
	page := omrtest.Render(tpl, "DX1.teste", marks, 8)
	scan := omrtest.JPEG(omrtest.Shoot(page, omrtest.Photo{Seed: 1, Background: 230, Noise: 3, Fill: 0.97}))
	p := fpdf.New("P", "mm", "A4", "")
	opt := fpdf.ImageOptions{ImageType: "JPG"}
	p.AddPage()
	p.RegisterImageOptionsReader("scan", opt, bytes.NewReader(scan))
	p.ImageOptions("scan", 0, 0, 210, 297, false, opt, 0, "")
	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		t.Fatal(err)
	}
	pages, err := pdfimages.Pages(buf.Bytes(), 5)
	if err != nil || len(pages) != 1 || pages[0].Err != nil {
		t.Fatalf("%v %+v", err, pages)
	}
	im, err := omr.Decode(pages[0].Data)
	if err != nil {
		t.Fatal(err)
	}
	text, c, err := im.FindQR()
	if err != nil || text != "DX1.teste" {
		t.Fatalf("QR %q %v", text, err)
	}
	res, err := omr.Read(im, tpl, c)
	if err != nil {
		t.Fatal(err)
	}
	if it := res.Items[0]; it.State != omr.StateRecognized || it.Choice != 2 {
		t.Fatalf("questão 0: %+v", it)
	}
}
