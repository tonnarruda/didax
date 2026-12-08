package pdfimages

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/enums"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
)

// RenderDPI rasteriza a página A4 com ~2.050 px no lado maior, a resolução
// com que o leitor trabalha (omr reduz para 2.000).
const RenderDPI = 175

// O PDFium (do Chrome, licença BSD/Apache) roda em WebAssembly: Go puro, sem
// cgo. Uma instância só, criada no primeiro uso (memória do Render free), e
// sem acesso ao disco: o PDF entra em memória.
var (
	poolOnce sync.Once
	pool     pdfium.Pool
	poolErr  error
	renderMu sync.Mutex
)

func instance() (pdfium.Pdfium, error) {
	poolOnce.Do(func() {
		pool, poolErr = webassembly.Init(webassembly.Config{
			MinIdle: 0, MaxIdle: 1, MaxTotal: 1,
			FSConfig: wazero.NewFSConfig(),
		})
	})
	if poolErr != nil {
		return nil, poolErr
	}
	return pool.GetInstance(2 * time.Minute)
}

// renderPages rasteriza as páginas do PDF em JPEG cinza, com anotações e
// campos de formulário: é assim que aparecem as bolhas pintadas num editor de
// PDF. Página que falhar volta com Err e as demais seguem.
func renderPages(data []byte) ([]Page, error) {
	renderMu.Lock()
	defer renderMu.Unlock()
	inst, err := instance()
	if err != nil {
		return nil, fmt.Errorf("renderizador de PDF indisponível: %w", err)
	}
	defer inst.Close()
	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPDF, err)
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document}) //nolint:errcheck
	count, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPDF, err)
	}
	pages := make([]Page, 0, count.PageCount)
	for i := 0; i < count.PageCount; i++ {
		pages = append(pages, renderPage(inst, doc.Document, i))
	}
	return pages, nil
}

func renderPage(inst pdfium.Pdfium, doc references.FPDF_DOCUMENT, i int) Page {
	p := Page{Number: i + 1}
	res, err := inst.RenderPageInDPI(&requests.RenderPageInDPI{
		Page:        requests.Page{ByIndex: &requests.PageByIndex{Document: doc, Index: i}},
		DPI:         RenderDPI,
		RenderFlags: enums.FPDF_RENDER_FLAG_ANNOT | enums.FPDF_RENDER_FLAG_GRAYSCALE,
		RenderForm:  true,
		Document:    &doc,
	})
	if err != nil {
		p.Err = fmt.Errorf("falha ao ler a página do PDF: %v", err)
		return p
	}
	defer res.Cleanup()
	img := res.Result.Image
	// Fundo transparente vira branco (papel).
	b := img.Bounds()
	gray := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				gray.SetGray(x, y, color.Gray{Y: 255})
				continue
			}
			gray.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, gray, &jpeg.Options{Quality: 90}); err != nil {
		p.Err = fmt.Errorf("falha ao converter a página do PDF: %v", err)
		return p
	}
	p.Data, p.ContentType = buf.Bytes(), "image/jpeg"
	return p
}
