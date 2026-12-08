package omr

import (
	"image"
	"math"
	"sort"
)

// blob é uma região escura conexa da imagem binarizada.
type blob struct {
	area                   int
	minX, minY, maxX, maxY int
	sumX, sumY, sumGray    float64
	label                  int32
}

func (b blob) center() Point { return Point{b.sumX / float64(b.area), b.sumY / float64(b.area)} }
func (b blob) meanGray() float64 {
	return b.sumGray / float64(b.area)
}
func (b blob) bw() int { return b.maxX - b.minX + 1 }
func (b blob) bh() int { return b.maxY - b.minY + 1 }

// darkMask binariza por limiar adaptativo: escuro é o pixel 25% abaixo da
// média da vizinhança (janela de 1/8 do maior lado). A janela é maior que a
// marca de canto, então o miolo dela fica escuro mesmo com luz desigual.
func darkMask(g *image.Gray) []bool {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	integral := make([]int64, (w+1)*(h+1))
	for y := 0; y < h; y++ {
		var row int64
		for x := 0; x < w; x++ {
			row += int64(g.Pix[y*g.Stride+x])
			integral[(y+1)*(w+1)+x+1] = integral[y*(w+1)+x+1] + row
		}
	}
	r := maxInt(w, h) / 16
	if r < 8 {
		r = 8
	}
	mask := make([]bool, w*h)
	for y := 0; y < h; y++ {
		y0, y1 := y-r, y+r+1
		if y0 < 0 {
			y0 = 0
		}
		if y1 > h {
			y1 = h
		}
		for x := 0; x < w; x++ {
			x0, x1 := x-r, x+r+1
			if x0 < 0 {
				x0 = 0
			}
			if x1 > w {
				x1 = w
			}
			sum := integral[y1*(w+1)+x1] - integral[y0*(w+1)+x1] - integral[y1*(w+1)+x0] + integral[y0*(w+1)+x0]
			n := int64((x1 - x0) * (y1 - y0))
			v := int64(g.Pix[y*g.Stride+x])
			mask[y*w+x] = v*100*n < sum*75
		}
	}
	return mask
}

// components rotula as regiões escuras (vizinhança 4) e devolve os rótulos e
// as estatísticas de cada região.
func components(g *image.Gray, mask []bool) ([]int32, []blob) {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	labels := make([]int32, w*h)
	var blobs []blob
	stack := make([]int32, 0, 1024)
	for start := range mask {
		if !mask[start] || labels[start] != 0 {
			continue
		}
		id := int32(len(blobs) + 1)
		b := blob{minX: w, minY: h, maxX: -1, maxY: -1, label: id}
		labels[start] = id
		stack = append(stack[:0], int32(start))
		for len(stack) > 0 {
			p := int(stack[len(stack)-1])
			stack = stack[:len(stack)-1]
			x, y := p%w, p/w
			b.area++
			b.sumX += float64(x)
			b.sumY += float64(y)
			b.sumGray += float64(g.Pix[y*g.Stride+x])
			if x < b.minX {
				b.minX = x
			}
			if x > b.maxX {
				b.maxX = x
			}
			if y < b.minY {
				b.minY = y
			}
			if y > b.maxY {
				b.maxY = y
			}
			if x > 0 && mask[p-1] && labels[p-1] == 0 {
				labels[p-1] = id
				stack = append(stack, int32(p-1))
			}
			if x < w-1 && mask[p+1] && labels[p+1] == 0 {
				labels[p+1] = id
				stack = append(stack, int32(p+1))
			}
			if y > 0 && mask[p-w] && labels[p-w] == 0 {
				labels[p-w] = id
				stack = append(stack, int32(p-w))
			}
			if y < h-1 && mask[p+w] && labels[p+w] == 0 {
				labels[p+w] = id
				stack = append(stack, int32(p+w))
			}
		}
		blobs = append(blobs, b)
	}
	return labels, blobs
}

// markerCandidates filtra as regiões que podem ser marcas de canto: quadrado
// sólido (caixa quase quadrada, bem preenchida e com o miolo todo escuro, o
// que descarta o anel do padrão de busca do QR), de tamanho plausível.
func markerCandidates(g *image.Gray, labels []int32, blobs []blob) []blob {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	longest := float64(maxInt(w, h))
	// Marca de 4 mm numa foto em que a folha ocupa só ~60% do quadro fica com
	// ~0,5% do lado maior.
	minSide := longest * 0.004
	maxSide := longest * 0.08
	var out []blob
	for _, b := range blobs {
		bw, bh := float64(b.bw()), float64(b.bh())
		side := math.Sqrt(float64(b.area))
		if side < minSide || side > maxSide {
			continue
		}
		if bw/bh < 0.5 || bw/bh > 2 {
			continue
		}
		if float64(b.area)/(bw*bh) < 0.55 {
			continue
		}
		// Miolo: metade central da caixa.
		x0, x1 := b.minX+b.bw()/4, b.maxX-b.bw()/4
		y0, y1 := b.minY+b.bh()/4, b.maxY-b.bh()/4
		in, tot := 0, 0
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				tot++
				if labels[y*w+x] == b.label {
					in++
				}
			}
		}
		if tot == 0 || float64(in)/float64(tot) < 0.85 {
			continue
		}
		// Quadrado, não bolha: área ÷ (maior distância do centro)² vale 2 num
		// quadrado (girado ou não) e π num círculo. Com marca de 4 mm, a bolha
		// pintada (4,4 mm) tem quase a mesma área da marca. Medido em fotos
		// sintéticas (08/12/2026): marcas 1,97–2,22 nítidas e até 2,82 com
		// desfoque forte (cantos arredondados); bolhas pintadas a partir de 2,89.
		ctr := b.center()
		maxD2 := 0.0
		for y := b.minY; y <= b.maxY; y++ {
			for x := b.minX; x <= b.maxX; x++ {
				if labels[y*w+x] != b.label {
					continue
				}
				dx, dy := float64(x)-ctr.X, float64(y)-ctr.Y
				if d := dx*dx + dy*dy; d > maxD2 {
					maxD2 = d
				}
			}
		}
		// Abaixo de 1,7 é traço alongado (linha, letra), não quadrado.
		if r := float64(b.area) / maxD2; maxD2 == 0 || r < 1.7 || r > 2.85 {
			continue
		}
		_ = h
		out = append(out, b)
	}
	// Marca de canto é tinta preta. Mancha cinza (a mesa aparecendo na borda
	// da foto) passa nos testes de forma, mas não na escuridão: fica de fora
	// tudo o que estiver mais perto do papel que da região mais escura.
	if len(out) > 0 {
		darkest := math.Inf(1)
		for _, b := range out {
			darkest = math.Min(darkest, b.meanGray())
		}
		limit := darkest + 0.35*(255-darkest)
		kept := out[:0]
		for _, b := range out {
			if b.meanGray() <= limit {
				kept = append(kept, b)
			}
		}
		out = kept
	}
	// As marcas ficam nos cantos: tudo o que é impresso (QR, bolhas) está
	// dentro do retângulo delas. Fica o que é mais extremo em cada uma das 4
	// diagonais, não o maior: com marca de 4 mm, as bolhas pintadas têm o
	// mesmo tamanho e forma parecida e lotavam a lista.
	if len(out) > 24 {
		keep := map[int32]bool{}
		for _, d := range [4][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
			sort.SliceStable(out, func(i, j int) bool {
				a, b := out[i].center(), out[j].center()
				return d[0]*a.X+d[1]*a.Y > d[0]*b.X+d[1]*b.Y
			})
			for k := 0; k < 6 && k < len(out); k++ {
				keep[out[k].label] = true
			}
		}
		kept := out[:0]
		for _, b := range out {
			if keep[b.label] {
				kept = append(kept, b)
			}
		}
		out = kept
	}
	sort.Slice(out, func(i, j int) bool { return out[i].area > out[j].area })
	return out
}

// quad é uma combinação de 4 candidatos em ordem horária (na imagem, com y
// para baixo).
type quad struct {
	pts   [4]Point
	blobs [4]blob
	area  float64
}

// markerQuads devolve as combinações plausíveis, da maior para a menor área.
func markerQuads(cands []blob, tpl Template) []quad {
	tw := dist(tpl.Markers[0], tpl.Markers[1])
	th := dist(tpl.Markers[1], tpl.Markers[2])
	wantRatio := math.Min(tw, th) / math.Max(tw, th)
	markerRatio := tpl.MarkerSize / math.Min(tw, th)
	n := len(cands)
	var out []quad
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					set := [4]blob{cands[a], cands[b], cands[c], cands[d]}
					q, ok := makeQuad(set)
					if !ok {
						continue
					}
					minA, maxA := math.Inf(1), 0.0
					for _, bl := range set {
						minA = math.Min(minA, float64(bl.area))
						maxA = math.Max(maxA, float64(bl.area))
					}
					if maxA/minA > 3 {
						continue
					}
					s0 := (dist(q.pts[0], q.pts[1]) + dist(q.pts[2], q.pts[3])) / 2
					s1 := (dist(q.pts[1], q.pts[2]) + dist(q.pts[3], q.pts[0])) / 2
					short, long := math.Min(s0, s1), math.Max(s0, s1)
					if short <= 0 {
						continue
					}
					if r := short / long; r < wantRatio*0.7 || r > math.Min(1, wantRatio*1.35) {
						continue
					}
					side := 0.0
					for _, bl := range set {
						side += math.Sqrt(float64(bl.area))
					}
					side /= 4
					if r := side / short; r < markerRatio*0.5 || r > markerRatio*2 {
						continue
					}
					out = append(out, q)
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].area > out[j].area })
	return out
}

// makeQuad ordena 4 regiões pelo ângulo em volta do centroide e confere que
// formam um quadrilátero convexo.
func makeQuad(set [4]blob) (quad, bool) {
	var c Point
	for _, b := range set {
		p := b.center()
		c.X += p.X / 4
		c.Y += p.Y / 4
	}
	idx := []int{0, 1, 2, 3}
	ang := func(i int) float64 {
		p := set[i].center()
		return math.Atan2(p.Y-c.Y, p.X-c.X)
	}
	sort.Slice(idx, func(i, j int) bool { return ang(idx[i]) < ang(idx[j]) })
	var q quad
	for i, k := range idx {
		q.blobs[i] = set[k]
		q.pts[i] = set[k].center()
	}
	sign := 0.0
	for i := 0; i < 4; i++ {
		p0, p1, p2 := q.pts[i], q.pts[(i+1)%4], q.pts[(i+2)%4]
		cr := (p1.X-p0.X)*(p2.Y-p1.Y) - (p1.Y-p0.Y)*(p2.X-p1.X)
		if cr == 0 {
			return q, false
		}
		if sign == 0 {
			sign = cr
		} else if sign*cr < 0 {
			return q, false
		}
	}
	for i := 0; i < 4; i++ {
		p0, p1 := q.pts[i], q.pts[(i+1)%4]
		q.area += p0.X*p1.Y - p1.X*p0.Y
	}
	q.area = math.Abs(q.area) / 2
	return q, true
}

func dist(a, b Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
