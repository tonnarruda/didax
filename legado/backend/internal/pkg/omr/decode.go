package omr

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// MaxSide é o maior lado, em pixels, da imagem processada. Foto de 12 MP
// decodificada ocupa ~48 MB; reduzida a 2.000 px em tons de cinza, ~3 MB.
const MaxSide = 2000

// Image é a foto ou página em tons de cinza, já reduzida.
type Image struct {
	Gray *image.Gray
	// qr é a região do QR achado por FindQR: as peças dele (os quadradinhos
	// dos padrões de busca) não podem passar por marca de canto.
	qr *qrRegion
}

type qrRegion struct {
	center Point
	radius float64
}

// Bounds devolve largura e altura em pixels.
func (im *Image) Bounds() (int, int) {
	b := im.Gray.Bounds()
	return b.Dx(), b.Dy()
}

// Decode lê JPEG ou PNG, converte para tons de cinza e reduz para no máximo
// MaxSide no lado maior. HEIC e outros formatos: ErrUnsupportedImage.
func Decode(data []byte) (*Image, error) {
	var (
		img image.Image
		err error
	)
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		img, err = jpeg.Decode(bytes.NewReader(data))
	case len(data) >= 8 && bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")):
		img, err = png.Decode(bytes.NewReader(data))
	default:
		return nil, ErrUnsupportedImage
	}
	if err != nil {
		return nil, ErrUnsupportedImage
	}
	return FromImage(img), nil
}

// FromImage converte uma imagem já decodificada (tons de cinza e redução).
func FromImage(img image.Image) *Image {
	return &Image{Gray: downscale(toGray(img), MaxSide)}
}

func toGray(img image.Image) *image.Gray {
	b := img.Bounds()
	out := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	switch src := img.(type) {
	case *image.Gray:
		for y := 0; y < b.Dy(); y++ {
			copy(out.Pix[y*out.Stride:y*out.Stride+b.Dx()], src.Pix[(y+b.Min.Y-src.Rect.Min.Y)*src.Stride+(b.Min.X-src.Rect.Min.X):])
		}
	case *image.YCbCr:
		// O Y do JPEG já é a luminância.
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				out.Pix[y*out.Stride+x] = src.Y[src.YOffset(x+b.Min.X, y+b.Min.Y)]
			}
		}
	default:
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				out.Pix[y*out.Stride+x] = color.GrayModel.Convert(img.At(x+b.Min.X, y+b.Min.Y)).(color.Gray).Y
			}
		}
	}
	return out
}

// downscale reduz por média de área até o maior lado caber em maxSide.
func downscale(g *image.Gray, maxSide int) *image.Gray {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	longest := w
	if h > longest {
		longest = h
	}
	if longest <= maxSide {
		return g
	}
	f := float64(longest) / float64(maxSide)
	nw := int(math.Round(float64(w) / f))
	nh := int(math.Round(float64(h) / f))
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	out := image.NewGray(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		y0 := int(float64(y) * f)
		y1 := int(float64(y+1) * f)
		if y1 > h {
			y1 = h
		}
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < nw; x++ {
			x0 := int(float64(x) * f)
			x1 := int(float64(x+1) * f)
			if x1 > w {
				x1 = w
			}
			if x1 <= x0 {
				x1 = x0 + 1
			}
			sum, n := 0, 0
			for yy := y0; yy < y1; yy++ {
				row := g.Pix[yy*g.Stride:]
				for xx := x0; xx < x1; xx++ {
					sum += int(row[xx])
					n++
				}
			}
			out.Pix[y*out.Stride+x] = uint8(sum / n)
		}
	}
	return out
}

// FindQR acha o QR e devolve o texto e o centro em pixels da imagem. Tenta a
// imagem inteira e, se falhar, versões menores (o binarizador do ZXing vai
// melhor quando o módulo do QR tem poucos pixels).
func (im *Image) FindQR() (string, Point, error) {
	g := im.Gray
	scale := 1.0
	for attempt := 0; attempt < 3; attempt++ {
		if text, c, r, ok := decodeQR(g); ok {
			center := Point{c.X * scale, c.Y * scale}
			im.qr = &qrRegion{center: center, radius: r * scale}
			return text, center, nil
		}
		w, h := g.Rect.Dx(), g.Rect.Dy()
		longest := w
		if h > longest {
			longest = h
		}
		next := longest * 2 / 3
		if next < 400 {
			break
		}
		g = downscale(g, next)
		scale = float64(longest) / float64(maxInt(g.Rect.Dx(), g.Rect.Dy())) * scale
	}
	return "", Point{}, ErrNoQR
}

// decodeQR devolve o texto, o centro e o raio que cobre o QR inteiro.
func decodeQR(g *image.Gray) (string, Point, float64, bool) {
	bmp, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(gozxing.NewLuminanceSourceFromImage(g)))
	if err != nil {
		return "", Point{}, 0, false
	}
	hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
	res, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
	if err != nil || res == nil || res.GetText() == "" {
		return "", Point{}, 0, false
	}
	pts := res.GetResultPoints()
	if len(pts) < 3 {
		return "", Point{}, 0, false
	}
	// Pontos: inferior esquerdo, superior esquerdo, superior direito (centros
	// dos padrões de busca). O centro do QR é o meio da diagonal. O centro do
	// padrão fica a ~0,51 do lado do centro do QR e o canto a ~0,71: 1,45 vez
	// essa distância cobre o QR com folga.
	c := Point{(pts[0].GetX() + pts[2].GetX()) / 2, (pts[0].GetY() + pts[2].GetY()) / 2}
	r := 1.45 * dist(c, Point{pts[1].GetX(), pts[1].GetY()})
	return res.GetText(), c, r, true
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
