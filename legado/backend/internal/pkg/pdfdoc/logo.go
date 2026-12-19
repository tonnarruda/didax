package pdfdoc

import (
	"bytes"
	_ "embed"

	"github.com/go-pdf/fpdf"
)

// Wordmark do Didax, o mesmo PNG do app (frontend/public/didax-logo.png):
// 320×96, fundo transparente.
//
//go:embed didax-logo.png
var logoPNG []byte

// LogoPNG devolve o wordmark do Didax, para documentos fora do PDF (HTML
// exportado) usarem o mesmo arquivo.
func LogoPNG() []byte { return logoPNG }

const (
	logoName   = "didax-logo"
	logoAspect = 320.0 / 96.0
)

// Logo desenha o wordmark do Didax na margem esquerda, na posição atual, com
// a altura h em mm e a largura pela proporção do arquivo (nunca esticado). O
// cursor desce h mais after.
func (d *Doc) Logo(h, after float64) {
	p := d.pdf
	if p.GetImageInfo(logoName) == nil {
		p.RegisterImageOptionsReader(logoName, fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(logoPNG))
	}
	p.ImageOptions(logoName, d.colX(), d.y, h*logoAspect, h, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	d.y += h + after
}
