// Package pdfimages transforma cada página de um PDF numa imagem para o
// leitor (SPEC-021 SC-11). A página é renderizada pelo PDFium (render.go), o
// que cobre PDF de scanner e PDF vetorial preenchido num editor; se a
// renderização falhar, vale a imagem que o scanner embutiu na página.
package pdfimages

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // DecodeConfig das imagens extraídas
	_ "image/png"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func init() {
	// Sem isso o pdfcpu grava um config.yml no diretório do usuário e, se não
	// conseguir, encerra o processo (os.Exit) na primeira chamada.
	model.ConfigPath = "disable"
}

// Page é a imagem de uma página. Err explica a página que não serve (sem
// imagem, formato que o leitor não decodifica); as demais seguem.
type Page struct {
	Number      int
	Data        []byte
	ContentType string // image/jpeg ou image/png
	Err         error
}

var (
	// ErrInvalidPDF: arquivo que não é PDF legível.
	ErrInvalidPDF = errors.New("PDF inválido ou corrompido")
	// ErrEncrypted: PDF protegido por senha.
	ErrEncrypted = errors.New("PDF protegido por senha: envie sem senha")
	// ErrNoImage: página que não deu para renderizar e sem imagem embutida.
	ErrNoImage = errors.New("página do PDF ilegível: envie o PDF do scanner ou fotos")
	// ErrImageFormat: a imagem da página está num formato que o leitor não lê.
	ErrImageFormat = errors.New("imagem da página em formato não suportado (use JPEG ou PNG no scanner)")
)

// Pages devolve a maior imagem de cada página, na ordem do arquivo. Mais
// páginas que maxPages é erro (o envio inteiro é recusado).
func Pages(data []byte, maxPages int) (pages []Page, err error) {
	defer func() {
		// pdfcpu entra em pânico com alguns arquivos malformados.
		if r := recover(); r != nil {
			pages, err = nil, ErrInvalidPDF
		}
	}()
	if !bytes.HasPrefix(bytes.TrimLeft(data, "\x00\t\r\n "), []byte("%PDF-")) {
		return nil, ErrInvalidPDF
	}
	conf := model.NewDefaultConfiguration()
	conf.Cmd = model.EXTRACTIMAGES
	ctx, rerr := api.ReadValidateAndOptimize(bytes.NewReader(data), conf)
	if rerr != nil {
		if ctx != nil && ctx.Encrypt != nil {
			return nil, ErrEncrypted
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidPDF, rerr)
	}
	if ctx.Encrypt != nil && ctx.E == nil {
		return nil, ErrEncrypted
	}
	if ctx.PageCount == 0 {
		return nil, ErrInvalidPDF
	}
	if maxPages > 0 && ctx.PageCount > maxPages {
		return nil, fmt.Errorf("PDF com %d páginas: o limite é %d por arquivo", ctx.PageCount, maxPages)
	}
	rendered, rerr2 := renderPages(data)
	pages = make([]Page, 0, ctx.PageCount)
	for n := 1; n <= ctx.PageCount; n++ {
		if rerr2 == nil && n <= len(rendered) && rendered[n-1].Err == nil {
			pages = append(pages, rendered[n-1])
			continue
		}
		pages = append(pages, pageImage(ctx, n))
	}
	return pages, nil
}

func pageImage(ctx *model.Context, n int) (p Page) {
	p.Number = n
	defer func() {
		if r := recover(); r != nil {
			p = Page{Number: n, Err: ErrImageFormat}
		}
	}()
	imgs, err := pdfcpu.ExtractPageImages(ctx, n, false)
	if err != nil {
		p.Err = fmt.Errorf("%w: %v", ErrImageFormat, err)
		return p
	}
	var (
		best     []byte
		bestType string
		bestArea = -1
		skipped  bool
	)
	for _, im := range imgs {
		if im.Thumb || im.IsImgMask {
			continue
		}
		if im.FileType != "jpg" && im.FileType != "png" {
			skipped = true
			continue
		}
		data, err := io.ReadAll(im.Reader)
		if err != nil || len(data) == 0 {
			skipped = true
			continue
		}
		// O pdfcpu não preenche Width/Height aqui: mede pelo cabeçalho.
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			skipped = true
			continue
		}
		if a := cfg.Width * cfg.Height; a > bestArea {
			best, bestType, bestArea = data, im.FileType, a
		}
	}
	if best == nil {
		if skipped {
			p.Err = ErrImageFormat
		} else {
			p.Err = ErrNoImage
		}
		return p
	}
	data := best
	p.Data = data
	p.ContentType = "image/png"
	if bestType == "jpg" {
		p.ContentType = "image/jpeg"
	}
	return p
}
