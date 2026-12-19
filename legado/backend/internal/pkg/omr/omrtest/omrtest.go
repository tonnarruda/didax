// Package omrtest gera folhas de resposta sintéticas preenchidas e
// "fotografadas" (perspectiva, rotação, mesa escura, ruído, luz desigual,
// desfoque), para testar o omr sem fotos reais.
package omrtest

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"math/rand"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
)

// Mark é como o aluno preencheu uma bolha.
type Mark int

const (
	None    Mark = iota
	Full         // caneta, cheia
	Pencil       // lápis fraco, cheia
	X            // X leve por cima
	Erased       // rasura: marca apagada que deixou sombra
	Partial      // meio-termo: faixa no meio da bolha
)

// Key identifica uma bolha: questão e alternativa.
type Key struct{ Item, Option int }

// Paper e Ink são os tons do papel e da tinta impressa.
const (
	Paper = 245
	Ink   = 25
)

// Render desenha a folha plana a pxPerMM, com o QR, as marcas de canto, as
// bolhas e uns traços de "texto" no cabeçalho.
func Render(tpl omr.Template, qrText string, marks map[Key]Mark, pxPerMM float64) *image.Gray {
	W := int(tpl.Width * pxPerMM)
	H := int(tpl.Height * pxPerMM)
	img := image.NewGray(image.Rect(0, 0, W, H))
	for i := range img.Pix {
		img.Pix[i] = Paper
	}
	rect := func(x0, y0, x1, y1 float64, v uint8) {
		for y := int(y0 * pxPerMM); y < int(y1*pxPerMM); y++ {
			for x := int(x0 * pxPerMM); x < int(x1*pxPerMM); x++ {
				if x >= 0 && y >= 0 && x < W && y < H {
					img.Pix[y*img.Stride+x] = v
				}
			}
		}
	}
	for _, m := range tpl.Markers {
		s := tpl.MarkerSize / 2
		rect(m.X-s, m.Y-s, m.X+s, m.Y+s, Ink)
	}
	if qrText != "" {
		side := int(tpl.QRSize * pxPerMM)
		hints := map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: 0, gozxing.EncodeHintType_ERROR_CORRECTION: "M"}
		bm, err := qrcode.NewQRCodeWriter().Encode(qrText, gozxing.BarcodeFormat_QR_CODE, side, side, hints)
		if err == nil {
			ox := int((tpl.QRCenter.X - tpl.QRSize/2) * pxPerMM)
			oy := int((tpl.QRCenter.Y - tpl.QRSize/2) * pxPerMM)
			for y := 0; y < bm.GetHeight(); y++ {
				for x := 0; x < bm.GetWidth(); x++ {
					if bm.Get(x, y) {
						img.Pix[(oy+y)*img.Stride+ox+x] = Ink
					}
				}
			}
		}
	}
	// "Texto" do cabeçalho: traços curtos escuros, ao lado do QR. Com o QR à
	// direita (v1) ocupa x 22–150; com o QR à esquerda (v2), começa depois dele.
	r := rand.New(rand.NewSource(7))
	textX0, textX1 := 22.0, 150.0
	if qrRight := tpl.QRCenter.X + tpl.QRSize/2; tpl.QRCenter.X < tpl.Width/2 {
		textX0, textX1 = qrRight+6, 188
	}
	for line := 0; line < 5; line++ {
		y := 22 + float64(line)*6
		x := textX0
		for x < textX1 {
			wd := 1 + r.Float64()*3
			rect(x, y, x+wd, y+2.2, 40)
			x += wd + 0.6 + r.Float64()*1.2
		}
	}
	for _, b := range tpl.Bubbles {
		drawBubble(img, b, marks[Key{b.Item, b.Option}], pxPerMM)
	}
	return img
}

func drawBubble(img *image.Gray, b omr.Bubble, m Mark, ppm float64) {
	cx, cy, R := b.Center.X*ppm, b.Center.Y*ppm, b.R*ppm
	set := func(x, y int, v uint8) {
		if x >= 0 && y >= 0 && x < img.Rect.Dx() && y < img.Rect.Dy() && img.Pix[y*img.Stride+x] > v {
			img.Pix[y*img.Stride+x] = v
		}
	}
	lw := 0.25 * ppm
	for y := int(cy - R - 2); y <= int(cy+R+2); y++ {
		for x := int(cx - R - 2); x <= int(cx+R+2); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if math.Abs(d-R) <= lw/2 {
				set(x, y, 90)
			}
			// Letra cinza-clara: um "A" estilizado (traços finos).
			lx, ly := (float64(x)-cx)/ppm, (float64(y)-cy)/ppm
			if math.Abs(ly) < 0.9 && math.Abs(math.Abs(lx)-(0.45-ly*0.4)) < 0.12 || (math.Abs(ly-0.2) < 0.1 && math.Abs(lx) < 0.4) {
				set(x, y, 195)
			}
			switch m {
			case Full:
				if d <= R*0.92 {
					set(x, y, 35)
				}
			case Pencil:
				if d <= R*0.9 {
					set(x, y, 110)
				}
			case Erased:
				if d <= R*0.9 {
					set(x, y, 185)
				}
			case Partial:
				if d <= R*0.9 && math.Abs(float64(y)-cy) < R*0.22 {
					set(x, y, 45)
				}
			case X:
				u, v := float64(x)-cx, float64(y)-cy
				if d <= R*0.95 && (math.Abs(u-v)/math.Sqrt2 < 0.18*ppm || math.Abs(u+v)/math.Sqrt2 < 0.18*ppm) {
					set(x, y, 70)
				}
			}
		}
	}
}

// Photo descreve a "foto" da folha.
type Photo struct {
	Seed int64
	// Rotate em graus: 0, 90, 180 ou 270.
	Rotate int
	// Perspective é o deslocamento máximo de cada canto, em fração do lado.
	Perspective float64
	// Tilt gira a folha alguns graus antes da perspectiva.
	Tilt float64
	// Fill é a fração da foto que a folha ocupa (0,6 a 0,95).
	Fill       float64
	Background uint8
	Noise      float64 // desvio do ruído gaussiano
	Gradient   float64 // escurecimento de um lado a outro (0 a 0,4)
	Blur       int     // raio do desfoque em caixa (aplicado 2x)
	// Long é o maior lado da foto em pixels.
	Long int
}

// Shoot fotografa a folha plana.
func Shoot(page *image.Gray, p Photo) *image.Gray {
	r := rand.New(rand.NewSource(p.Seed))
	if p.Long == 0 {
		p.Long = 2400
	}
	if p.Fill == 0 {
		p.Fill = 0.85
	}
	pw, ph := float64(page.Rect.Dx()), float64(page.Rect.Dy())
	// Foto em pé com a proporção 3:4.
	H := p.Long
	W := p.Long * 3 / 4
	scale := math.Min(float64(W)/pw, float64(H)/ph) * p.Fill
	cx, cy := float64(W)/2, float64(H)/2
	src := [4]omr.Point{{X: 0, Y: 0}, {X: pw, Y: 0}, {X: pw, Y: ph}, {X: 0, Y: ph}}
	tilt := p.Tilt * math.Pi / 180
	var dst [4]omr.Point
	for i, s := range src {
		x := (s.X - pw/2) * scale
		y := (s.Y - ph/2) * scale
		x, y = x*math.Cos(tilt)-y*math.Sin(tilt), x*math.Sin(tilt)+y*math.Cos(tilt)
		x += (r.Float64()*2 - 1) * p.Perspective * pw * scale
		y += (r.Float64()*2 - 1) * p.Perspective * ph * scale
		dst[i] = omr.Point{X: cx + x, Y: cy + y}
	}
	inv := solve(dst, src)
	out := image.NewGray(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			q := apply(inv, omr.Point{X: float64(x), Y: float64(y)})
			var v float64
			if q.X >= 0 && q.Y >= 0 && q.X < pw-1 && q.Y < ph-1 {
				v = bilinear(page, q)
			} else {
				v = float64(p.Background) + 10*math.Sin(float64(x)/37)*math.Cos(float64(y)/23)
			}
			v *= 1 - p.Gradient*float64(x+y)/float64(W+H)
			v += r.NormFloat64() * p.Noise
			out.Pix[y*out.Stride+x] = clamp(v)
		}
	}
	for i := 0; i < 2 && p.Blur > 0; i++ {
		out = boxBlur(out, p.Blur)
	}
	return rotate(out, p.Rotate)
}

// JPEG codifica em JPEG (qualidade 85, como um celular).
func JPEG(img image.Image) []byte {
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}

func clamp(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func bilinear(g *image.Gray, p omr.Point) float64 {
	x0, y0 := int(p.X), int(p.Y)
	fx, fy := p.X-float64(x0), p.Y-float64(y0)
	v := func(x, y int) float64 { return float64(g.Pix[y*g.Stride+x]) }
	return (v(x0, y0)*(1-fx)+v(x0+1, y0)*fx)*(1-fy) + (v(x0, y0+1)*(1-fx)+v(x0+1, y0+1)*fx)*fy
}

func boxBlur(g *image.Gray, r int) *image.Gray {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	tmp := image.NewGray(g.Rect)
	out := image.NewGray(g.Rect)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s, n := 0, 0
			for k := -r; k <= r; k++ {
				if xx := x + k; xx >= 0 && xx < w {
					s += int(g.Pix[y*g.Stride+xx])
					n++
				}
			}
			tmp.Pix[y*tmp.Stride+x] = uint8(s / n)
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s, n := 0, 0
			for k := -r; k <= r; k++ {
				if yy := y + k; yy >= 0 && yy < h {
					s += int(tmp.Pix[yy*tmp.Stride+x])
					n++
				}
			}
			out.Pix[y*out.Stride+x] = uint8(s / n)
		}
	}
	return out
}

func rotate(g *image.Gray, deg int) *image.Gray {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	switch ((deg % 360) + 360) % 360 {
	case 90:
		out := image.NewGray(image.Rect(0, 0, h, w))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Pix[x*out.Stride+(h-1-y)] = g.Pix[y*g.Stride+x]
			}
		}
		return out
	case 180:
		out := image.NewGray(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Pix[(h-1-y)*out.Stride+(w-1-x)] = g.Pix[y*g.Stride+x]
			}
		}
		return out
	case 270:
		out := image.NewGray(image.Rect(0, 0, h, w))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Pix[(w-1-x)*out.Stride+y] = g.Pix[y*g.Stride+x]
			}
		}
		return out
	}
	return g
}

// solve e apply: homografia simples para o gerador (independente da do omr,
// para o teste não validar o pacote com o próprio código).
func solve(src, dst [4]omr.Point) [9]float64 {
	var a [8][9]float64
	for i := 0; i < 4; i++ {
		x, y, u, v := src[i].X, src[i].Y, dst[i].X, dst[i].Y
		a[2*i] = [9]float64{x, y, 1, 0, 0, 0, -u * x, -u * y, u}
		a[2*i+1] = [9]float64{0, 0, 0, x, y, 1, -v * x, -v * y, v}
	}
	for c := 0; c < 8; c++ {
		p := c
		for r := c + 1; r < 8; r++ {
			if math.Abs(a[r][c]) > math.Abs(a[p][c]) {
				p = r
			}
		}
		a[c], a[p] = a[p], a[c]
		for r := c + 1; r < 8; r++ {
			f := a[r][c] / a[c][c]
			for k := c; k < 9; k++ {
				a[r][k] -= f * a[c][k]
			}
		}
	}
	var h [9]float64
	for i := 7; i >= 0; i-- {
		s := a[i][8]
		for k := i + 1; k < 8; k++ {
			s -= a[i][k] * h[k]
		}
		h[i] = s / a[i][i]
	}
	h[8] = 1
	return h
}

func apply(h [9]float64, p omr.Point) omr.Point {
	w := h[6]*p.X + h[7]*p.Y + h[8]
	return omr.Point{X: (h[0]*p.X + h[1]*p.Y + h[2]) / w, Y: (h[3]*p.X + h[4]*p.Y + h[5]) / w}
}

// Layout monta o template da folha do Didax (geometria de
// domain/answersheet) com n questões de opts alternativas cada.
func Layout(n, opts int) omr.Template {
	items := make([]answersheet.Item, n)
	for i := range items {
		items[i] = answersheet.Item{ItemIndex: i, Type: question.TypeMCQ, Choices: opts}
	}
	return answersheet.V2.Template(items)
}
